package cc.yuler.airvoice.services

import cc.yuler.airvoice.AirvoiceApplication
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.CoroutineStart
import kotlinx.coroutines.async
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import okhttp3.OkHttpClient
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
import java.util.concurrent.TimeUnit

class ConnectionManagerTest {
    private val server = MockWebServer()
    private lateinit var connectionManager: ConnectionManager

    @Before
    fun setUp() {
        server.start()
        connectionManager = ConnectionManager(OkHttpClient())
    }

    @After
    fun tearDown() {
        connectionManager.disconnect()
        runCatching { server.shutdown() }
    }

    @Test
    fun testOkHttpClientHasWebSocketPingIntervalConfigured() {
        val client = AirvoiceApplication.createOkHttpClient()
        assertEquals(
            AirvoiceApplication.WEBSOCKET_PING_INTERVAL_SECONDS * 1000L,
            client.pingIntervalMillis.toLong()
        )
    }

    @Test
    fun testConnectionManagerInitialState() = runBlocking {
        assertEquals(ConnectionStatus.Disconnected, connectionManager.status.value)
    }

    @Test
    fun testUnauthorized401StopsReconnectAndEmitsAuthExpiredAndUsesBearerHeader() = runBlocking {
        server.enqueue(MockResponse().setResponseCode(401).setBody("Unauthorized"))
        val wsUrl = server.url("/ws").toString().replaceFirst("http://", "ws://")

        val authExpired = async(start = CoroutineStart.UNDISPATCHED) {
            connectionManager.authExpiredEvents.first()
        }

        connectionManager.connect(wsUrl, "stale-token")

        withTimeout(3000L) {
            authExpired.await()
        }

        val recorded = server.takeRequest(2, TimeUnit.SECONDS)
        assertEquals("Bearer stale-token", recorded?.getHeader("Authorization"))
        assertNull(recorded?.requestUrl?.queryParameter("token"))

        assertEquals(ConnectionStatus.Disconnected, connectionManager.status.value)
        assertEquals(1, server.requestCount)

        // Ensure no automatic retry is triggered after the default 2s initial backoff.
        delay(2300L)
        assertEquals(1, server.requestCount)
    }

    @Test
    fun testInvalidAndRemoteUrlsRejectedWithoutLeakingTokenInErrorStatus() {
        val secretToken = "super-secret-token-123"

        connectionManager.connect("ws://evil.example.com/ws", secretToken)
        val err1 = connectionManager.status.value
        assertTrue(err1 is ConnectionStatus.Error)
        assertFalse((err1 as ConnectionStatus.Error).message.contains(secretToken))
        assertFalse(err1.message.contains("evil.example.com"))

        connectionManager.connect("not-a-url?token=$secretToken", secretToken)
        val err2 = connectionManager.status.value
        assertTrue(err2 is ConnectionStatus.Error)
        assertFalse((err2 as ConnectionStatus.Error).message.contains(secretToken))

        connectionManager.connect("wss://remote.example.com/ws", secretToken, allowRemote = false)
        val err3 = connectionManager.status.value
        assertTrue(err3 is ConnectionStatus.Error)
        assertFalse((err3 as ConnectionStatus.Error).message.contains(secretToken))
    }

    @Test
    fun testEnsureAliveOrReconnectKeepsConnectionWhenPongArrives() = runBlocking {
        val cm = ConnectionManager(OkHttpClient(), livenessProbeTimeoutMs = 300L)
        try {
            val pingReceived = CompletableDeferred<Unit>()
            server.enqueue(
                MockResponse().withWebSocketUpgrade(object : WebSocketListener() {
                    override fun onMessage(webSocket: WebSocket, text: String) {
                        when {
                            text.contains("\"type\":\"hello\"") -> {
                                webSocket.send("""{"type":"hello","host":"MacBook"}""")
                            }
                            text.contains("\"type\":\"ping\"") -> {
                                pingReceived.complete(Unit)
                                webSocket.send("""{"type":"pong"}""")
                            }
                        }
                    }
                })
            )
            val wsUrl = server.url("/ws").toString().replaceFirst("http://", "ws://")
            cm.connect(wsUrl, "token-ok")

            withTimeout(3000L) {
                cm.status.first { it is ConnectionStatus.Connected }
            }

            cm.ensureAliveOrReconnect()
            withTimeout(1500L) { pingReceived.await() }

            // Wait past livenessProbeTimeoutMs and verify no reconnect happened.
            delay(500L)
            assertTrue(cm.status.value is ConnectionStatus.Connected)
            assertEquals(1, server.requestCount)
        } finally {
            cm.disconnect()
        }
    }

    @Test
    fun testEnsureAliveOrReconnectForcesReconnectWhenSocketIsSilent() = runBlocking {
        val cm = ConnectionManager(OkHttpClient(), livenessProbeTimeoutMs = 250L)
        try {
            val pingReceived = CompletableDeferred<Unit>()
            val secondConnected = CompletableDeferred<Unit>()

            // First socket replies to hello, then goes completely silent (zombie half-open).
            server.enqueue(
                MockResponse().withWebSocketUpgrade(object : WebSocketListener() {
                    override fun onMessage(webSocket: WebSocket, text: String) {
                        when {
                            text.contains("\"type\":\"hello\"") -> {
                                webSocket.send("""{"type":"hello","host":"MacBook-1"}""")
                            }
                            text.contains("\"type\":\"ping\"") -> {
                                pingReceived.complete(Unit)
                                // Intentionally do not reply with pong.
                            }
                        }
                    }
                })
            )
            // Second socket handles the forced reconnect cleanly.
            server.enqueue(
                MockResponse().withWebSocketUpgrade(object : WebSocketListener() {
                    override fun onMessage(webSocket: WebSocket, text: String) {
                        if (text.contains("\"type\":\"hello\"")) {
                            webSocket.send("""{"type":"hello","host":"MacBook-2"}""")
                            secondConnected.complete(Unit)
                        }
                    }
                })
            )

            val wsUrl = server.url("/ws").toString().replaceFirst("http://", "ws://")
            cm.connect(wsUrl, "token-zombie")

            withTimeout(3000L) {
                cm.status.first { (it as? ConnectionStatus.Connected)?.host == "MacBook-1" }
            }

            cm.ensureAliveOrReconnect()
            withTimeout(1500L) { pingReceived.await() }
            withTimeout(3000L) { secondConnected.await() }
            withTimeout(3000L) {
                cm.status.first { (it as? ConnectionStatus.Connected)?.host == "MacBook-2" }
            }
            assertEquals(2, server.requestCount)
        } finally {
            cm.disconnect()
        }
    }

    @Test
    fun testEnsureAliveOrReconnectImmediatelyReconnectsFromErrorBackoff() = runBlocking {
        val cm = ConnectionManager(OkHttpClient(), livenessProbeTimeoutMs = 250L)
        try {
            val secondConnected = CompletableDeferred<Unit>()
            // First attempt fails with 500 -> enters Error + 2s backoff.
            server.enqueue(MockResponse().setResponseCode(500))
            // Second attempt succeeds.
            server.enqueue(
                MockResponse().withWebSocketUpgrade(object : WebSocketListener() {
                    override fun onMessage(webSocket: WebSocket, text: String) {
                        if (text.contains("\"type\":\"hello\"")) {
                            webSocket.send("""{"type":"hello","host":"Recovered"}""")
                            secondConnected.complete(Unit)
                        }
                    }
                })
            )

            val wsUrl = server.url("/ws").toString().replaceFirst("http://", "ws://")
            cm.connect(wsUrl, "token-backoff")

            withTimeout(3000L) {
                cm.status.first { it is ConnectionStatus.Error }
            }

            // Should reconnect immediately without waiting for the 2s backoff.
            cm.ensureAliveOrReconnect()
            withTimeout(1200L) { secondConnected.await() }
            assertEquals(2, server.requestCount)
        } finally {
            cm.disconnect()
        }
    }
}
