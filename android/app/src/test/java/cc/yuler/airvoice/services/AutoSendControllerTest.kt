package cc.yuler.airvoice.services

import cc.yuler.airvoice.models.AppSettings
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.async
import kotlinx.coroutines.flow.MutableStateFlow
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
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.lang.reflect.Field
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.atomic.AtomicReference

@RunWith(RobolectricTestRunner::class)
class AutoSendControllerTest {
    private lateinit var connectionManager: ConnectionManager
    private lateinit var textFlow: MutableStateFlow<String>

    @Before
    fun setUp() {
        connectionManager = ConnectionManager(OkHttpClient())
        textFlow = MutableStateFlow("")
    }

    @After
    fun tearDown() {
        connectionManager.disconnect()
    }

    @Test
    fun testCountdownStateTransitions() = runBlocking {
        val controller = AutoSendController(textFlow, connectionManager) { _, _, _ -> }

        assertFalse(controller.countdownActive.value)
        assertEquals(0, controller.countdownToken.value)

        controller.textDidChange("hello")
        assertTrue(controller.countdownActive.value)
        assertEquals(1, controller.countdownToken.value)

        controller.textDidChange("hello world")
        assertTrue(controller.countdownActive.value)
        assertEquals(2, controller.countdownToken.value)

        controller.cleanup()
    }

    @Test
    fun testCountdownStopsWhileInFlight() = runBlocking {
        val controller = AutoSendController(textFlow, connectionManager) { _, _, _ -> }

        controller.textDidChange("hello")
        assertTrue(controller.countdownActive.value)

        setInFlight(controller, true)
        controller.textDidChange("hello world")

        assertFalse(controller.countdownActive.value)
        assertEquals(1, controller.countdownToken.value)

        controller.cleanup()
    }

    @Test
    fun testResetLastAckedWhenTextCleared() {
        val controller = AutoSendController(textFlow, connectionManager) { _, _, _ -> }
        setLastAckedText(controller, "hello")

        controller.textDidChange("")

        assertEquals("", getLastAckedText(controller))
        controller.cleanup()
    }

    @Test
    fun testAutoSendDisabledSkipsCountdownAndImmediateSend() {
        var currentSettings = AppSettings(autoSendEnabled = false, autoSendDelayMs = 800L)
        val controller = AutoSendController(
            textFlow = textFlow,
            connectionManager = connectionManager,
            settingsProvider = { currentSettings }
        ) { _, _, _ -> }

        textFlow.value = "hello"
        controller.textDidChange("hello")
        assertFalse(controller.countdownActive.value)
        assertEquals(0, controller.countdownToken.value)

        controller.triggerImmediateSend()
        assertFalse(controller.inFlight.value)

        currentSettings = currentSettings.copy(autoSendEnabled = true)
        controller.textDidChange("hello")
        assertTrue(controller.countdownActive.value)
        controller.cancelCountdown()
        assertFalse(controller.countdownActive.value)

        controller.cleanup()
    }

    @Test
    fun testClearInFlightCompletesWithCancelledInsteadOfFailed() = runBlocking {
        val server = MockWebServer()
        val opened = CompletableDeferred<Unit>()
        val receivedText = CompletableDeferred<String>()
        val serverWebSocket = AtomicReference<WebSocket?>(null)
        server.enqueue(
            MockResponse().withWebSocketUpgrade(object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) {
                    serverWebSocket.set(webSocket)
                    webSocket.send("""{"type":"hello","host":"test-pc","version":"0.1.0"}""")
                    opened.complete(Unit)
                }

                override fun onMessage(webSocket: WebSocket, text: String) {
                    if (text.contains(""""type":"text"""")) {
                        receivedText.complete(text)
                    }
                }

                override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
                    webSocket.close(1000, null)
                }
            })
        )
        server.start()
        var controller: AutoSendController? = null
        try {
            val wsUrl = server.url("/ws").toString().replaceFirst("http://", "ws://")
            connectionManager.connect(wsUrl, "valid-token")
            withTimeout(3000L) {
                opened.await()
                connectionManager.status.first { it is ConnectionStatus.Connected }
            }

            val results = CopyOnWriteArrayList<Triple<SendResult, String, SendTrigger>>()
            val autoSend = AutoSendController(textFlow, connectionManager) { result, text, trigger ->
                results.add(Triple(result, text, trigger))
            }
            controller = autoSend

            val sendDeferred = async {
                autoSend.attemptSend("cancel me", SendTrigger.AUTO)
            }

            // Wait until the frame is actually sent over the socket and in-flight.
            withTimeout(3000L) { receivedText.await() }
            assertTrue(autoSend.inFlight.value)

            autoSend.clearInFlight()
            assertFalse(autoSend.inFlight.value)

            val succeeded = sendDeferred.await()
            assertFalse(succeeded)
            assertEquals(1, results.size)
            assertEquals(SendResult.CANCELLED, results[0].first)
            assertEquals("cancel me", results[0].second)
            assertEquals(SendTrigger.AUTO, results[0].third)
        } finally {
            controller?.cleanup()
            connectionManager.disconnect()
            serverWebSocket.get()?.close(1000, null)
            server.shutdown()
        }
    }

    @Test
    fun testSendTimeoutTriggersLivenessProbeAndReconnectsZombieSocket() = runBlocking {
        val server = MockWebServer()
        val cm = ConnectionManager(OkHttpClient(), livenessProbeTimeoutMs = 200L)
        val reconnected = CompletableDeferred<Unit>()
        val firstWs = AtomicReference<WebSocket?>(null)
        val secondWs = AtomicReference<WebSocket?>(null)
        val results = CopyOnWriteArrayList<SendResult>()
        var controller: AutoSendController? = null

        server.enqueue(
            MockResponse().withWebSocketUpgrade(object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) {
                    firstWs.set(webSocket)
                }

                override fun onMessage(webSocket: WebSocket, text: String) {
                    if (text.contains("\"type\":\"hello\"")) {
                        webSocket.send("""{"type":"hello","host":"ZombieHost"}""")
                    }
                }
            })
        )
        server.enqueue(
            MockResponse().withWebSocketUpgrade(object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) {
                    secondWs.set(webSocket)
                }

                override fun onMessage(webSocket: WebSocket, text: String) {
                    if (text.contains("\"type\":\"hello\"")) {
                        webSocket.send("""{"type":"hello","host":"FreshHost"}""")
                        reconnected.complete(Unit)
                    }
                }
            })
        )
        server.start()

        try {
            val wsUrl = server.url("/ws").toString().replaceFirst("http://", "ws://")
            cm.connect(wsUrl, "token-send-timeout")
            withTimeout(3000L) {
                cm.status.first { (it as? ConnectionStatus.Connected)?.host == "ZombieHost" }
            }

            textFlow.value = "hello world"
            controller = AutoSendController(
                textFlow = textFlow,
                connectionManager = cm,
                settingsProvider = { AppSettings(sendTimeoutMs = 250L) },
                onSentAck = { result, _, _ -> results.add(result) }
            )

            val ok = controller.attemptSend("hello world", SendTrigger.MANUAL)
            assertFalse(ok)
            assertEquals(listOf(SendResult.FAILED), results)

            withTimeout(3000L) { reconnected.await() }
            withTimeout(3000L) {
                cm.status.first { (it as? ConnectionStatus.Connected)?.host == "FreshHost" }
            }
            assertEquals(2, server.requestCount)
        } finally {
            controller?.cleanup()
            cm.disconnect()
            firstWs.get()?.close(1000, null)
            secondWs.get()?.close(1000, null)
            runCatching { server.shutdown() }
        }
    }

    private fun setInFlight(controller: AutoSendController, value: Boolean) {
        val field: Field = AutoSendController::class.java.getDeclaredField("_inFlight")
        field.isAccessible = true
        @Suppress("UNCHECKED_CAST")
        val flow = field.get(controller) as MutableStateFlow<Boolean>
        flow.value = value
    }

    private fun setLastAckedText(controller: AutoSendController, value: String) {
        val field: Field = AutoSendController::class.java.getDeclaredField("lastAckedText")
        field.isAccessible = true
        field.set(controller, value)
    }

    private fun getLastAckedText(controller: AutoSendController): String {
        val field: Field = AutoSendController::class.java.getDeclaredField("lastAckedText")
        field.isAccessible = true
        return field.get(controller) as String
    }
}
