package cc.yuler.airvoice

import android.app.Application
import android.content.Context
import androidx.datastore.preferences.core.edit
import androidx.test.core.app.ApplicationProvider
import cc.yuler.airvoice.models.KeyCategory
import cc.yuler.airvoice.models.ProtocolMessage
import cc.yuler.airvoice.models.ShortcutKey
import cc.yuler.airvoice.models.ShortcutKeyCatalog
import cc.yuler.airvoice.models.ShortcutModifier
import cc.yuler.airvoice.models.ShortcutOS
import cc.yuler.airvoice.models.ShortcutPresets
import cc.yuler.airvoice.services.AesGcmTokenCipher
import cc.yuler.airvoice.services.ConnectionManager
import cc.yuler.airvoice.services.ConnectionStatus
import cc.yuler.airvoice.services.SendTrigger
import cc.yuler.airvoice.services.ShortcutStore
import cc.yuler.airvoice.services.StorageManager
import cc.yuler.airvoice.services.dataStore
import cc.yuler.airvoice.ui.viewmodel.AirvoiceViewModel
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.atomic.AtomicReference
import javax.crypto.KeyGenerator
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.async
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import kotlinx.coroutines.withTimeout
import kotlinx.serialization.json.Json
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

@OptIn(ExperimentalCoroutinesApi::class)
@RunWith(RobolectricTestRunner::class)
class ShortcutKeyTest {
    private val json = Json { ignoreUnknownKeys = true }
    private val mainDispatcher = UnconfinedTestDispatcher()
    private lateinit var application: Application

    @Before
    fun setUp() {
        // ViewModel init reads DataStore on viewModelScope (Main). Without an unconfined
        // Main, Robolectric's runBlocking on the main thread deadlocks DataStore resume +
        // @After dataStore.edit.
        Dispatchers.setMain(mainDispatcher)
        application = ApplicationProvider.getApplicationContext()
        runBlocking {
            application.dataStore.edit { it.clear() }
        }
        application.getSharedPreferences(ShortcutStore.PREFS_NAME, Context.MODE_PRIVATE)
            .edit()
            .clear()
            .commit()
    }

    @After
    fun tearDown() {
        runBlocking {
            application.dataStore.edit { it.clear() }
        }
        application.getSharedPreferences(ShortcutStore.PREFS_NAME, Context.MODE_PRIVATE)
            .edit()
            .clear()
            .commit()
        Dispatchers.resetMain()
    }

    @Test
    fun testWireOSMappingAndStorageFallback() {
        assertEquals(ShortcutOS.MACOS, ShortcutOS.fromWireOS("darwin"))
        assertEquals(ShortcutOS.MACOS, ShortcutOS.fromWireOS("DARWIN"))
        assertEquals(ShortcutOS.LINUX, ShortcutOS.fromWireOS("linux"))
        assertEquals(ShortcutOS.WINDOWS, ShortcutOS.fromWireOS("windows"))
        assertNull(ShortcutOS.fromWireOS("freebsd"))
        assertNull(ShortcutOS.fromWireOS(null))

        assertEquals(ShortcutOS.LINUX, ShortcutOS.fromStorage("linux"))
        assertEquals(ShortcutOS.WINDOWS, ShortcutOS.fromStorage("windows"))
        assertEquals(ShortcutOS.MACOS, ShortcutOS.fromStorage("unknown"))
        assertEquals(ShortcutOS.MACOS, ShortcutOS.fromStorage(null))
    }

    @Test
    fun testModifierAndShortcutDisplayLabels() {
        assertEquals("⌘", ShortcutModifier.CMD.displayLabel(ShortcutOS.MACOS))
        assertEquals("⌃", ShortcutModifier.CTRL.displayLabel(ShortcutOS.MACOS))
        assertEquals("⌥", ShortcutModifier.ALT.displayLabel(ShortcutOS.MACOS))
        assertEquals("⇧", ShortcutModifier.SHIFT.displayLabel(ShortcutOS.MACOS))

        assertEquals("Super", ShortcutModifier.CMD.displayLabel(ShortcutOS.LINUX))
        assertEquals("Ctrl", ShortcutModifier.CTRL.displayLabel(ShortcutOS.LINUX))
        assertEquals("Win", ShortcutModifier.CMD.displayLabel(ShortcutOS.WINDOWS))
        assertEquals("Alt", ShortcutModifier.ALT.displayLabel(ShortcutOS.WINDOWS))

        val redo = ShortcutKey(key = "z", modifiers = listOf("cmd", "shift"))
        assertEquals("⌘⇧Z", redo.displayLabel(ShortcutOS.MACOS))

        val cmdEnter = ShortcutKey(key = "enter", modifiers = listOf("cmd"))
        assertEquals("⌘↵", cmdEnter.displayLabel(ShortcutOS.MACOS))

        val ctrlShiftC = ShortcutKey(key = "c", modifiers = listOf("ctrl", "shift"))
        assertEquals("Ctrl+Shift+C", ctrlShiftC.displayLabel(ShortcutOS.LINUX))

        val winD = ShortcutKey(key = "d", modifiers = listOf("cmd"))
        assertEquals("Win+D", winD.displayLabel(ShortcutOS.WINDOWS))

        val custom = ShortcutKey(key = "c", modifiers = listOf("ctrl"), customLabel = "Interrupt")
        assertEquals("Interrupt", custom.displayLabel(ShortcutOS.LINUX))
    }

    @Test
    fun testDefaultPresetsAndCatalog() {
        assertEquals(
            listOf("Enter", "Esc", "Tab", "⌘C", "⌘V", "⌘Z", "⌘A", "⌃C"),
            ShortcutPresets.defaultsFor(ShortcutOS.MACOS).map { it.displayLabel(ShortcutOS.MACOS) }
        )
        assertEquals(
            listOf("Enter", "Esc", "Tab", "Ctrl+C", "Ctrl+D", "Ctrl+V", "Ctrl+Z", "Ctrl+L"),
            ShortcutPresets.defaultsFor(ShortcutOS.LINUX).map { it.displayLabel(ShortcutOS.LINUX) }
        )
        assertEquals(
            listOf("Enter", "Esc", "Tab", "Ctrl+C", "Ctrl+V", "Ctrl+Z", "Ctrl+A", "Alt+Tab"),
            ShortcutPresets.defaultsFor(ShortcutOS.WINDOWS).map { it.displayLabel(ShortcutOS.WINDOWS) }
        )

        assertEquals(14, ShortcutKeyCatalog.keysForCategory(KeyCategory.CONTROL).size)
        assertEquals(26, ShortcutKeyCatalog.keysForCategory(KeyCategory.LETTERS).size)
        assertEquals(10, ShortcutKeyCatalog.keysForCategory(KeyCategory.DIGITS).size)
        assertEquals(12, ShortcutKeyCatalog.keysForCategory(KeyCategory.FUNCTION).size)
        assertEquals(11, ShortcutKeyCatalog.keysForCategory(KeyCategory.SYMBOLS).size)
    }

    @Test
    fun testProtocolHelloAndKeySerialization() {
        val helloJson = """{"type":"hello","host":"MacBook-Pro","version":"1.5.0","os":"darwin","capabilities":["key"],"ts":1733060000}"""
        val hello = json.decodeFromString<ProtocolMessage>(helloJson)
        assertEquals("hello", hello.type)
        assertEquals("darwin", hello.os)
        assertEquals(listOf("key"), hello.capabilities)

        val legacyHelloJson = """{"type":"hello","host":"Old-PC","version":"1.0.0"}"""
        val legacyHello = json.decodeFromString<ProtocolMessage>(legacyHelloJson)
        assertNull(legacyHello.os)
        assertNull(legacyHello.capabilities)

        val keyMsg = ProtocolMessage.key(
            id = "key-1",
            key = "c",
            modifiers = listOf("cmd"),
            ts = 1733060000L
        )
        val encoded = json.encodeToString(ProtocolMessage.serializer(), keyMsg)
        assertTrue(encoded.contains(""""type":"key""""))
        assertTrue(encoded.contains(""""id":"key-1""""))
        assertTrue(encoded.contains(""""key":"c""""))
        assertTrue(encoded.contains(""""modifiers":["cmd"]"""))
        assertTrue(encoded.contains(""""ts":1733060000"""))

        val ackJson = """{"type":"ack","id":"key-1","ok":false,"code":"accessibility_permission","message":"denied"}"""
        val ack = json.decodeFromString<ProtocolMessage>(ackJson)
        assertEquals("ack", ack.type)
        assertEquals(false, ack.ok)
        assertEquals("accessibility_permission", ack.code)
        assertEquals("denied", ack.message)
    }

    @Test
    fun testShortcutStorePersistenceAndMutations() {
        val store = ShortcutStore(application)
        val initialMac = store.keysFor(ShortcutOS.MACOS)
        assertEquals(8, initialMac.size)

        val custom = ShortcutKey(id = "custom-1", key = "p", modifiers = listOf("cmd", "shift"))
        store.add(ShortcutOS.MACOS, custom)
        assertEquals(9, store.keysFor(ShortcutOS.MACOS).size)
        assertEquals("custom-1", store.keysFor(ShortcutOS.MACOS).last().id)

        // Move up and down
        store.moveUp(ShortcutOS.MACOS, 8)
        assertEquals("custom-1", store.keysFor(ShortcutOS.MACOS)[7].id)
        store.moveDown(ShortcutOS.MACOS, 7)
        assertEquals("custom-1", store.keysFor(ShortcutOS.MACOS)[8].id)

        // Reorder to front
        store.reorder(ShortcutOS.MACOS, 8, 0)
        assertEquals("custom-1", store.keysFor(ShortcutOS.MACOS).first().id)

        // Reload from SharedPreferences to verify persistence
        val reloaded = ShortcutStore(application)
        assertEquals("custom-1", reloaded.keysFor(ShortcutOS.MACOS).first().id)
        // Linux group should remain untouched
        assertEquals(ShortcutPresets.defaultsFor(ShortcutOS.LINUX).size, reloaded.keysFor(ShortcutOS.LINUX).size)

        // Remove and reset
        reloaded.remove(ShortcutOS.MACOS, "custom-1")
        assertFalse(reloaded.keysFor(ShortcutOS.MACOS).any { it.id == "custom-1" })
        reloaded.remove(ShortcutOS.MACOS, reloaded.keysFor(ShortcutOS.MACOS).first().id)
        assertEquals(7, reloaded.keysFor(ShortcutOS.MACOS).size)

        reloaded.reset(ShortcutOS.MACOS)
        assertEquals(8, reloaded.keysFor(ShortcutOS.MACOS).size)
    }

    @Test
    fun testViewModelRapidKeySendAndCapabilityChecks() = runBlocking {
        val key = KeyGenerator.getInstance("AES").apply { init(256) }.generateKey()
        val storage = StorageManager(application, AesGcmTokenCipher { key })
        val cm = ConnectionManager(OkHttpClient())
        val vm = AirvoiceViewModel(application, storage, cm)

        val server = MockWebServer()
        val receivedFrames = CopyOnWriteArrayList<ProtocolMessage>()
        val twoKeysReceived = CompletableDeferred<Unit>()
        val textReceived = CompletableDeferred<Unit>()
        val serverWebSocket = AtomicReference<WebSocket?>(null)

        server.enqueue(
            MockResponse().withWebSocketUpgrade(object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) {
                    serverWebSocket.set(webSocket)
                    webSocket.send("""{"type":"hello","host":"linux-box","version":"1.5.0","os":"linux","capabilities":["key"]}""")
                }

                override fun onMessage(webSocket: WebSocket, text: String) {
                    val msg = json.decodeFromString<ProtocolMessage>(text)
                    receivedFrames.add(msg)
                    if (msg.type == "text") {
                        textReceived.complete(Unit)
                    } else if (msg.type == "key") {
                        val keyCount = receivedFrames.count { it.type == "key" }
                        if (keyCount == 2) {
                            // Fail the second key to verify error toast mapping
                            webSocket.send("""{"type":"ack","id":"${msg.id}","ok":false,"code":"accessibility_permission"}""")
                            twoKeysReceived.complete(Unit)
                        } else {
                            webSocket.send("""{"type":"ack","id":"${msg.id}","ok":true}""")
                        }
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
            cm.connect(wsUrl, "tok-1")
            withTimeout(3000L) {
                cm.status.first { it is ConnectionStatus.Connected }
            }

            assertEquals(ShortcutOS.LINUX, cm.hostOS.value)
            assertTrue(cm.hostSupportsKey.value)
            assertEquals(
                ShortcutOS.LINUX,
                withTimeout(3000L) { vm.activeShortcutOS.first { it == ShortcutOS.LINUX } }
            )

            // Start an in-flight text send (server intentionally withholds text ack)
            val textJob = async {
                vm.autoSendController.attemptSend("hello world", SendTrigger.MANUAL)
            }
            withTimeout(3000L) { textReceived.await() }
            assertTrue(vm.autoSendController.inFlight.value)

            // Rapidly tap two shortcuts while text send is still in flight
            assertTrue(vm.sendShortcutKey(ShortcutKey(key = "enter")))
            assertTrue(vm.sendShortcutKey(ShortcutKey(key = "c", modifiers = listOf("ctrl"))))

            withTimeout(3000L) { twoKeysReceived.await() }
            withTimeout(3000L) {
                vm.toastMessage.first { it == vm.currentStrings().toastAccessibilityPermission }
            }
            assertTrue(vm.isToastError.value)

            // Text send is still in flight (key acks did not interfere)
            assertTrue(vm.autoSendController.inFlight.value)
            vm.cancelSend()
            withTimeout(3000L) { textJob.await() }

            // Disconnect resets hostOS and hostSupportsKey
            cm.disconnect()
            assertNull(cm.hostOS.value)
            assertFalse(cm.hostSupportsKey.value)
        } finally {
            cm.disconnect()
            vm.autoSendController.cleanup()
            serverWebSocket.get()?.close(1000, null)
            server.shutdown()
        }
    }

    @Test
    fun testLegacyHostWithoutKeyCapabilityShowsUpdateToast() = runBlocking {
        val key = KeyGenerator.getInstance("AES").apply { init(256) }.generateKey()
        val storage = StorageManager(application, AesGcmTokenCipher { key })
        val cm = ConnectionManager(OkHttpClient())
        val vm = AirvoiceViewModel(application, storage, cm)

        val server = MockWebServer()
        val keyFrames = CopyOnWriteArrayList<String>()
        val serverWebSocket = AtomicReference<WebSocket?>(null)
        server.enqueue(
            MockResponse().withWebSocketUpgrade(object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) {
                    serverWebSocket.set(webSocket)
                    webSocket.send("""{"type":"hello","host":"legacy-pc","version":"1.0.0"}""")
                }

                override fun onMessage(webSocket: WebSocket, text: String) {
                    if (text.contains(""""type":"key"""")) {
                        keyFrames.add(text)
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
            cm.connect(wsUrl, "tok-1")
            withTimeout(3000L) {
                cm.status.first { it is ConnectionStatus.Connected }
            }

            assertNull(cm.hostOS.value)
            assertFalse(cm.hostSupportsKey.value)
            assertFalse(vm.sendShortcutKey(ShortcutKey(key = "enter")))
            assertEquals(vm.currentStrings().toastUpdatePcForShortcuts, vm.toastMessage.value)
            assertTrue(vm.isToastError.value)

            delay(150L)
            assertTrue(keyFrames.isEmpty())
        } finally {
            cm.disconnect()
            vm.autoSendController.cleanup()
            serverWebSocket.get()?.close(1000, null)
            server.shutdown()
        }
    }
}
