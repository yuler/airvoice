package cc.yuler.airvoice.services

import cc.yuler.airvoice.models.LanChannel
import cc.yuler.airvoice.models.PairedHost
import cc.yuler.airvoice.models.ProtocolMessage
import cc.yuler.airvoice.models.RelayChannel
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.CoroutineStart
import kotlinx.coroutines.async
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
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
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import java.util.concurrent.TimeUnit

class RelayConnectionManagerTest {
    private val json = Json { ignoreUnknownKeys = true }
    private val relayKey = "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA"
    private val derived = RelayCrypto.deriveKeysFromBase64(relayKey)
    private val fixedNow = 1700000000L

    private lateinit var relayServer: MockWebServer
    private lateinit var lanServer: MockWebServer
    private lateinit var connectionManager: ConnectionManager

    @Before
    fun setUp() {
        relayServer = MockWebServer().apply { start() }
        lanServer = MockWebServer().apply { start() }
        connectionManager = ConnectionManager(
            client = OkHttpClient(),
            lanFallbackTimeoutMs = 300L,
            nowEpochSeconds = { fixedNow }
        )
    }

    @After
    fun tearDown() {
        connectionManager.disconnect()
        relayServer.shutdown()
        lanServer.shutdown()
    }

    @Test
    fun testRelayHandshakePeerStatusE2ERoundTripAndErrorEvents() = runBlocking {
        val hostGuard = SessionGuard(derived.keyC2H, E2EDirection.C2H, derived.roomId, nowEpochSeconds = { fixedNow })
        val hostSender = E2ESender(derived.keyH2C, E2EDirection.H2C, derived.roomId)
        val serverSocket = CompletableDeferred<WebSocket>()
        val receivedText = CompletableDeferred<String>()

        relayServer.enqueue(
            MockResponse().withWebSocketUpgrade(object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) {
                    serverSocket.complete(webSocket)
                    webSocket.send("""{"type":"peer_status","online":false}""")
                }

                override fun onMessage(webSocket: WebSocket, text: String) {
                    val env = json.decodeFromString<E2EEnvelope>(text)
                    val plain = String(hostGuard.open(env), Charsets.UTF_8)
                    val msg = json.decodeFromString<ProtocolMessage>(plain)
                    when (msg.type) {
                        "hello" -> {
                            val reply = ProtocolMessage(type = "hello", host = "dev-mac", version = "1.0.0", ts = fixedNow)
                            val replyEnv = hostSender.seal(
                                json.encodeToString(ProtocolMessage.serializer(), reply).toByteArray(Charsets.UTF_8)
                            )
                            webSocket.send(json.encodeToString(E2EEnvelope.serializer(), replyEnv))
                        }
                        "text" -> {
                            receivedText.complete(msg.content.orEmpty())
                            val ack = ProtocolMessage(type = "ack", id = msg.id, ok = true)
                            val ackEnv = hostSender.seal(
                                json.encodeToString(ProtocolMessage.serializer(), ack).toByteArray(Charsets.UTF_8)
                            )
                            webSocket.send(json.encodeToString(E2EEnvelope.serializer(), ackEnv))
                        }
                    }
                }

                override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
                    webSocket.close(1000, null)
                }
            })
        )

        val relayWsUrl = relayServer.url("/ws").toString().replaceFirst("http://", "ws://")
        val host = PairedHost(
            relay = RelayChannel(
                ws = relayWsUrl,
                relayKey = relayKey,
                authKey = "custom-bearer",
                allowCustomHost = true
            )
        )
        connectionManager.connect(host)

        val req = requireNotNull(relayServer.takeRequest(5, TimeUnit.SECONDS)) {
            "Timed out waiting for relay WebSocket upgrade request"
        }
        assertEquals(derived.roomId, req.getHeader("X-Airvoice-Room"))
        assertEquals("client", req.getHeader("X-Airvoice-Role"))
        assertEquals(derived.clientAuth, req.getHeader("X-Airvoice-Auth"))
        assertEquals("Bearer custom-bearer", req.getHeader("Authorization"))

        withTimeout(3000L) {
            connectionManager.status.first { it is ConnectionStatus.WaitingForHost }
        }
        assertTrue(connectionManager.activeTransport.value is ActiveTransport.Relay)
        // Sending while waitingForHost must be rejected
        assertFalse(connectionManager.send(ProtocolMessage(type = "text", id = "1", content = "blocked")))

        // Host comes online -> phone sends encrypted hello -> host replies -> Connected
        val ws = withTimeout(3000L) { serverSocket.await() }
        ws.send("""{"type":"peer_status","online":true}""")
        val connected = withTimeout(3000L) {
            connectionManager.status.first { it is ConnectionStatus.Connected }
        } as ConnectionStatus.Connected
        assertEquals("dev-mac", connected.host)

        // Encrypted text -> ack round trip
        val ackDeferred = async(start = CoroutineStart.UNDISPATCHED) {
            connectionManager.incomingMessages.first { it.type == "ack" }
        }
        assertTrue(connectionManager.send(ProtocolMessage(type = "text", id = "msg-42", content = "你好 Relay")))
        assertEquals("你好 Relay", withTimeout(3000L) { receivedText.await() })
        val ack = withTimeout(3000L) { ackDeferred.await() }
        assertEquals("msg-42", ack.id)
        assertEquals(true, ack.ok)

        // Relay error frame emits RelayErrorEvent without disconnecting
        val errDeferred = async(start = CoroutineStart.UNDISPATCHED) {
            connectionManager.relayErrorEvents.first()
        }
        ws.send("""{"type":"error","code":"rate_limited","message":"slow down"}""")
        val errEvent = withTimeout(3000L) { errDeferred.await() }
        assertEquals("rate_limited", errEvent.code)
        assertTrue(connectionManager.status.value is ConnectionStatus.Connected)
    }

    @Test
    fun testLanFirstFallbackToRelayAndWifiProbeSwitchBack() = runBlocking {
        // First LAN attempt fails with 503; relay accepts and connects
        lanServer.enqueue(MockResponse().setResponseCode(503))

        val hostGuard = SessionGuard(derived.keyC2H, E2EDirection.C2H, derived.roomId, nowEpochSeconds = { fixedNow })
        val hostSender = E2ESender(derived.keyH2C, E2EDirection.H2C, derived.roomId)
        val relayClosed = CompletableDeferred<Int>()

        relayServer.enqueue(
            MockResponse().withWebSocketUpgrade(object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) {
                    webSocket.send("""{"type":"peer_status","online":true}""")
                }

                override fun onMessage(webSocket: WebSocket, text: String) {
                    val env = json.decodeFromString<E2EEnvelope>(text)
                    val plain = String(hostGuard.open(env), Charsets.UTF_8)
                    val msg = json.decodeFromString<ProtocolMessage>(plain)
                    if (msg.type == "hello") {
                        val reply = ProtocolMessage(type = "hello", host = "relay-pc", version = "1.0.0", ts = fixedNow)
                        val replyEnv = hostSender.seal(
                            json.encodeToString(ProtocolMessage.serializer(), reply).toByteArray(Charsets.UTF_8)
                        )
                        webSocket.send(json.encodeToString(E2EEnvelope.serializer(), replyEnv))
                    }
                }

                override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
                    relayClosed.complete(code)
                    webSocket.close(1000, null)
                }
            })
        )

        val lanWsUrl = lanServer.url("/ws").toString().replaceFirst("http://", "ws://")
        val relayWsUrl = relayServer.url("/ws").toString().replaceFirst("http://", "ws://")
        val host = PairedHost(
            lan = LanChannel(ws = lanWsUrl, token = "lan-tok"),
            relay = RelayChannel(ws = relayWsUrl, relayKey = relayKey, allowCustomHost = true)
        )

        connectionManager.connect(host)

        // Should fall back to Relay and connect
        withTimeout(3000L) {
            connectionManager.status.first { it is ConnectionStatus.Connected }
        }
        assertTrue(connectionManager.activeTransport.value is ActiveTransport.Relay)

        // Now LAN comes back online; trigger Wi-Fi probe and verify seamless switch-back to LAN
        lanServer.enqueue(
            MockResponse().withWebSocketUpgrade(object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) {
                    webSocket.send("""{"type":"hello","host":"lan-pc","version":"1.0.0"}""")
                }

                override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
                    webSocket.close(1000, null)
                }
            })
        )

        connectionManager.probeLanAndSwitchBack(isIdle = { true })

        withTimeout(3000L) {
            connectionManager.status.first { it == ConnectionStatus.Connected("lan-pc") }
        }
        assertTrue(connectionManager.activeTransport.value is ActiveTransport.Lan)
        assertEquals(1000, withTimeout(3000L) { relayClosed.await() })
    }
}
