package cc.yuler.airvoice.ui.viewmodel

import android.app.Application
import android.os.Looper
import androidx.datastore.preferences.core.edit
import androidx.test.core.app.ApplicationProvider
import cc.yuler.airvoice.models.AppLanguage
import cc.yuler.airvoice.models.AppSettings
import cc.yuler.airvoice.models.PairingPayload
import cc.yuler.airvoice.models.ThemeMode
import cc.yuler.airvoice.services.AesGcmTokenCipher
import cc.yuler.airvoice.services.ConnectionManager
import cc.yuler.airvoice.services.ConnectionStatus
import cc.yuler.airvoice.services.SendTrigger
import cc.yuler.airvoice.services.StorageManager
import cc.yuler.airvoice.services.dataStore
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.async
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import okhttp3.OkHttpClient
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import java.util.concurrent.atomic.AtomicInteger
import java.util.concurrent.atomic.AtomicReference
import javax.crypto.KeyGenerator

@RunWith(RobolectricTestRunner::class)
class AirvoiceViewModelTest {
    private lateinit var application: Application
    private lateinit var storageManager: StorageManager
    private lateinit var connectionManager: ConnectionManager
    private lateinit var viewModel: AirvoiceViewModel

    @Before
    fun setUp() {
        runBlocking {
            application = ApplicationProvider.getApplicationContext()
            application.dataStore.edit { it.clear() }
            val key = KeyGenerator.getInstance("AES").apply { init(256) }.generateKey()
            storageManager = StorageManager(application, AesGcmTokenCipher { key })
            connectionManager = ConnectionManager(OkHttpClient())
            viewModel = AirvoiceViewModel(application, storageManager, connectionManager)
        }
    }

    @After
    fun tearDown() {
        runBlocking {
            connectionManager.disconnect()
            viewModel.autoSendController.cleanup()
            application.dataStore.edit { it.clear() }
        }
    }

    @Test
    fun testCancelAutoSendDoesNotRetryOrShowFailureToast() = runBlocking {
        val server = MockWebServer()
        val connected = CompletableDeferred<Unit>()
        val firstTextReceived = CompletableDeferred<Unit>()
        val textFrameCount = AtomicInteger(0)
        val serverWebSocket = AtomicReference<WebSocket?>(null)

        server.enqueue(
            MockResponse().withWebSocketUpgrade(object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) {
                    serverWebSocket.set(webSocket)
                    webSocket.send("""{"type":"hello","host":"test-pc","version":"0.1.0"}""")
                    connected.complete(Unit)
                }

                override fun onMessage(webSocket: WebSocket, text: String) {
                    if (text.contains(""""type":"text"""")) {
                        textFrameCount.incrementAndGet()
                        firstTextReceived.complete(Unit)
                    }
                }

                override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
                    webSocket.close(1000, null)
                }
            })
        )
        server.start()
        try {
            val wsUrl = server.url("/ws").toString().replaceFirst("http://", "ws://")
            connectionManager.connect(wsUrl, "tok-1")
            withTimeout(3000L) {
                connected.await()
                connectionManager.status.first { it is ConnectionStatus.Connected }
            }

            val sendJob = async {
                viewModel.autoSendController.attemptSend("auto send to cancel", SendTrigger.AUTO)
            }
            withTimeout(3000L) { firstTextReceived.await() }
            assertEquals(1, textFrameCount.get())

            viewModel.cancelSend()
            assertFalse(sendJob.await())
            assertEquals(viewModel.currentStrings().toastSendCancelled, viewModel.toastMessage.value)
            assertFalse(viewModel.isToastError.value)
            assertFalse(viewModel.sendTimedOut.value)

            // Wait past the 400ms auto-retry window to confirm NO automatic resend occurs.
            delay(700L)
            assertEquals(1, textFrameCount.get())
            assertEquals(viewModel.currentStrings().toastSendCancelled, viewModel.toastMessage.value)
            assertFalse(viewModel.isToastError.value)
            assertFalse(viewModel.sendTimedOut.value)
        } finally {
            connectionManager.disconnect()
            serverWebSocket.get()?.close(1000, null)
            server.shutdown()
        }
    }

    @Test
    fun testPairAndConnectRejectsCleartextRemoteAndUnconfirmedWss() = runBlocking {
        viewModel.pairAndConnect(PairingPayload(v = 1, ws = "ws://evil.example.com/ws", token = "tok"))
        assertTrue(viewModel.isToastError.value)
        assertNull(storageManager.connectionInfoFlow.first().wsUrl)
        assertEquals(ConnectionStatus.Disconnected, connectionManager.status.value)

        viewModel.pairAndConnect(
            PairingPayload(v = 1, ws = "wss://remote.example.com/ws", token = "tok"),
            allowRemote = false
        )
        assertTrue(viewModel.isToastError.value)
        assertNull(storageManager.connectionInfoFlow.first().wsUrl)
        assertEquals(ConnectionStatus.Disconnected, connectionManager.status.value)
    }

    @Test
    fun testSettingsMutationsAndLanguageSwitching() = runBlocking {
        viewModel.setThemeMode(ThemeMode.DARK)
        viewModel.setLanguage(AppLanguage.EN)
        viewModel.setAutoSendEnabled(false)
        viewModel.setAutoSendDelayMs(2500L)
        viewModel.setHapticFeedbackEnabled(false)
        viewModel.setKeepScreenAwake(false)
        viewModel.setShowInputTips(false)
        viewModel.setSendTimeoutMs(10000L)

        val current = viewModel.settings.value
        assertEquals(ThemeMode.DARK, current.themeMode)
        assertEquals(AppLanguage.EN, current.language)
        assertFalse(current.autoSendEnabled)
        assertEquals(2500L, current.autoSendDelayMs)
        assertFalse(current.hapticFeedbackEnabled)
        assertFalse(current.keepScreenAwake)
        assertFalse(current.showInputTips)
        assertEquals(10000L, current.sendTimeoutMs)
        assertEquals("Send cancelled", viewModel.currentStrings().toastSendCancelled)

        viewModel.setLanguage(AppLanguage.ZH)
        assertEquals("已取消发送", viewModel.currentStrings().toastSendCancelled)
        assertEquals("已连接: 电脑", viewModel.currentStrings().statusConnected(null))

        viewModel.awaitPendingPersistence()
        assertEquals(AppLanguage.ZH, storageManager.settingsFlow.first().language)
        assertEquals(ThemeMode.DARK, storageManager.settingsFlow.first().themeMode)

        viewModel.resetSettings()
        viewModel.awaitPendingPersistence()
        assertEquals(AppSettings(), viewModel.settings.value)
        assertEquals(AppSettings(), storageManager.settingsFlow.first())
    }

    @Test
    fun testOfficialRelayConnectsDirectlyAndCustomRelayPromptsConfirmation() = runBlocking {
        val relayKey = "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA"

        // Custom relay prompts confirmation and does not save until confirmed
        val customUri = "airvoice://pair?v=2&mode=relay&ws=wss%3A%2F%2Fcustom.example.com%2Fws&key=$relayKey"
        assertTrue(viewModel.handlePairingInput(customUri))
        assertEquals("custom.example.com", viewModel.pendingPairingConfirmation.value?.host)
        assertNull(viewModel.pairedHost.value)

        viewModel.confirmPendingPairing()
        assertNull(viewModel.pendingPairingConfirmation.value)
        assertEquals("wss://custom.example.com/ws", viewModel.pairedHost.value?.relay?.ws)
        viewModel.awaitPendingPersistence()
        assertEquals("wss://custom.example.com/ws", storageManager.pairedHostFlow.first()?.relay?.ws)

        // Official relay connects directly without confirmation dialog
        val officialUri = "airvoice://pair?v=2&mode=relay&ws=wss%3A%2F%2Frelay-airvoice.yuler.cc%2Fws&key=$relayKey"
        assertTrue(viewModel.handlePairingInput(officialUri))
        assertNull(viewModel.pendingPairingConfirmation.value)
        assertEquals("wss://relay-airvoice.yuler.cc/ws", viewModel.pairedHost.value?.relay?.ws)
    }

    @Test
    fun testToggleAutoSendCancelsCountdownAndDoesNotAutoTriggerOnReEnable() = runBlocking {
        assertTrue(viewModel.settings.value.autoSendEnabled)

        viewModel.updateInputText("draft text")
        assertTrue(viewModel.autoSendController.countdownActive.value)

        // Turning off cancels active countdown and persists
        viewModel.toggleAutoSend()
        assertFalse(viewModel.settings.value.autoSendEnabled)
        assertFalse(viewModel.autoSendController.countdownActive.value)
        viewModel.awaitPendingPersistence()
        assertFalse(storageManager.settingsFlow.first().autoSendEnabled)

        // Turning back on does not immediately start countdown for existing draft
        viewModel.toggleAutoSend()
        assertTrue(viewModel.settings.value.autoSendEnabled)
        assertFalse(viewModel.autoSendController.countdownActive.value)
        viewModel.awaitPendingPersistence()
        assertTrue(storageManager.settingsFlow.first().autoSendEnabled)
    }

    @Test
    fun testClearInputEmptiesTextAndCancelsCountdown() = runBlocking {
        viewModel.updateInputText("hello world")
        assertEquals("hello world", viewModel.inputText.value)
        assertTrue(viewModel.autoSendController.countdownActive.value)

        viewModel.clearInput()

        assertEquals("", viewModel.inputText.value)
        assertFalse(viewModel.autoSendController.countdownActive.value)
    }

    @Test
    fun testManualSendWithEnterSendsEnterAfterSuccessfulAck() = runBlocking {
        val server = MockWebServer()
        val connected = CompletableDeferred<Unit>()
        val textIdReceived = CompletableDeferred<String>()
        val enterKeyReceived = CompletableDeferred<String>()
        val keyFrameCount = AtomicInteger(0)
        val serverWebSocket = AtomicReference<WebSocket?>(null)

        server.enqueue(
            MockResponse().withWebSocketUpgrade(object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) {
                    serverWebSocket.set(webSocket)
                    webSocket.send("""{"type":"hello","host":"test-pc","version":"0.2.0","capabilities":["key"]}""")
                    connected.complete(Unit)
                }

                override fun onMessage(webSocket: WebSocket, text: String) {
                    if (text.contains(""""type":"text"""")) {
                        val idMatch = Regex(""""id":"([^"]+)"""").find(text)
                        textIdReceived.complete(idMatch?.groupValues?.get(1) ?: "")
                    } else if (text.contains(""""type":"key"""")) {
                        keyFrameCount.incrementAndGet()
                        enterKeyReceived.complete(text)
                    }
                }

                override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
                    webSocket.close(1000, null)
                }
            })
        )
        server.start()
        try {
            val wsUrl = server.url("/ws").toString().replaceFirst("http://", "ws://")
            connectionManager.connect(wsUrl, "tok-enter-1")
            withTimeout(3000L) {
                connected.await()
                connectionManager.status.first { it is ConnectionStatus.Connected }
                connectionManager.hostSupportsKey.first { it }
            }

            viewModel.setAutoSendEnabled(false)
            viewModel.updateInputText("hello enter")
            viewModel.manualSend(appendEnter = true)
            shadowOf(Looper.getMainLooper()).idle()

            val msgId = withTimeout(3000L) { textIdReceived.await() }
            assertTrue(msgId.isNotEmpty())
            assertEquals(0, keyFrameCount.get())

            serverWebSocket.get()?.send("""{"type":"ack","id":"$msgId","ok":true}""")
            val keyFrame = withTimeout(3000L) {
                while (!enterKeyReceived.isCompleted) {
                    shadowOf(Looper.getMainLooper()).idle()
                    delay(10L)
                }
                enterKeyReceived.await()
            }
            shadowOf(Looper.getMainLooper()).idle()
            assertTrue(keyFrame.contains(""""key":"enter""""))
            assertEquals(1, keyFrameCount.get())
            assertEquals("", viewModel.inputText.value)
            assertEquals(viewModel.currentStrings().toastSentWithEnter, viewModel.toastMessage.value)
        } finally {
            connectionManager.disconnect()
            serverWebSocket.get()?.close(1000, null)
            server.shutdown()
        }
    }

    @Test
    fun testManualSendWithEnterDoesNotSendEnterOnFailedAck() = runBlocking {
        val server = MockWebServer()
        val connected = CompletableDeferred<Unit>()
        val textIdReceived = CompletableDeferred<String>()
        val keyFrameCount = AtomicInteger(0)
        val serverWebSocket = AtomicReference<WebSocket?>(null)

        server.enqueue(
            MockResponse().withWebSocketUpgrade(object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) {
                    serverWebSocket.set(webSocket)
                    webSocket.send("""{"type":"hello","host":"test-pc","version":"0.2.0","capabilities":["key"]}""")
                    connected.complete(Unit)
                }

                override fun onMessage(webSocket: WebSocket, text: String) {
                    if (text.contains(""""type":"text"""")) {
                        val idMatch = Regex(""""id":"([^"]+)"""").find(text)
                        textIdReceived.complete(idMatch?.groupValues?.get(1) ?: "")
                    } else if (text.contains(""""type":"key"""")) {
                        keyFrameCount.incrementAndGet()
                    }
                }

                override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
                    webSocket.close(1000, null)
                }
            })
        )
        server.start()
        try {
            val wsUrl = server.url("/ws").toString().replaceFirst("http://", "ws://")
            connectionManager.connect(wsUrl, "tok-enter-2")
            withTimeout(3000L) {
                connected.await()
                connectionManager.status.first { it is ConnectionStatus.Connected }
                connectionManager.hostSupportsKey.first { it }
            }

            viewModel.setAutoSendEnabled(false)
            viewModel.updateInputText("will fail")
            viewModel.manualSend(appendEnter = true)
            shadowOf(Looper.getMainLooper()).idle()

            val msgId = withTimeout(3000L) { textIdReceived.await() }
            serverWebSocket.get()?.send("""{"type":"ack","id":"$msgId","ok":false,"message":"paste failed"}""")

            withTimeout(3000L) {
                while (!viewModel.isToastError.value) {
                    shadowOf(Looper.getMainLooper()).idle()
                    delay(10L)
                }
            }
            delay(150L)
            shadowOf(Looper.getMainLooper()).idle()
            assertEquals(0, keyFrameCount.get())
            assertEquals("will fail", viewModel.inputText.value)
            assertTrue(viewModel.isToastError.value)
        } finally {
            connectionManager.disconnect()
            serverWebSocket.get()?.close(1000, null)
            server.shutdown()
        }
    }

    @Test
    fun testManualSendWithEnterOnEmptyInputSendsEnterDirectly() = runBlocking {
        val server = MockWebServer()
        val connected = CompletableDeferred<Unit>()
        val enterKeyReceived = CompletableDeferred<String>()
        val textFrameCount = AtomicInteger(0)
        val serverWebSocket = AtomicReference<WebSocket?>(null)

        server.enqueue(
            MockResponse().withWebSocketUpgrade(object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) {
                    serverWebSocket.set(webSocket)
                    webSocket.send("""{"type":"hello","host":"test-pc","version":"0.2.0","capabilities":["key"]}""")
                    connected.complete(Unit)
                }

                override fun onMessage(webSocket: WebSocket, text: String) {
                    if (text.contains(""""type":"text"""")) {
                        textFrameCount.incrementAndGet()
                    } else if (text.contains(""""type":"key"""")) {
                        enterKeyReceived.complete(text)
                    }
                }

                override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
                    webSocket.close(1000, null)
                }
            })
        )
        server.start()
        try {
            val wsUrl = server.url("/ws").toString().replaceFirst("http://", "ws://")
            connectionManager.connect(wsUrl, "tok-enter-3")
            withTimeout(3000L) {
                connected.await()
                connectionManager.status.first { it is ConnectionStatus.Connected }
                connectionManager.hostSupportsKey.first { it }
            }

            viewModel.updateInputText("   ")
            viewModel.manualSend(appendEnter = true)

            val keyFrame = withTimeout(3000L) { enterKeyReceived.await() }
            assertTrue(keyFrame.contains(""""key":"enter""""))
            assertEquals(0, textFrameCount.get())
        } finally {
            connectionManager.disconnect()
            serverWebSocket.get()?.close(1000, null)
            server.shutdown()
        }
    }
}
