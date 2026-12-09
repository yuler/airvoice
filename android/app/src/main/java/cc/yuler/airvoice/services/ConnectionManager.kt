package cc.yuler.airvoice.services

// Connection status/transport types and Relay E2E session logic live in RelaySession.kt.

import android.util.Log
import cc.yuler.airvoice.models.LanChannel
import cc.yuler.airvoice.models.PairedHost
import cc.yuler.airvoice.models.PairingValidationResult
import cc.yuler.airvoice.models.PairingValidator
import cc.yuler.airvoice.models.ProtocolMessage
import cc.yuler.airvoice.models.RelayChannel
import cc.yuler.airvoice.models.ShortcutOS
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.channels.BufferOverflow
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch
import kotlinx.serialization.json.Json
import okhttp3.OkHttpClient
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener

class ConnectionManager(
    private val client: OkHttpClient,
    private val lanFallbackTimeoutMs: Long = DEFAULT_LAN_FALLBACK_TIMEOUT_MS,
    private val nowEpochSeconds: () -> Long = { System.currentTimeMillis() / 1000L },
    private val livenessProbeTimeoutMs: Long = DEFAULT_LIVENESS_PROBE_TIMEOUT_MS
) {
    companion object {
        const val DEFAULT_LAN_FALLBACK_TIMEOUT_MS = 1800L
        const val DEFAULT_LIVENESS_PROBE_TIMEOUT_MS = 2500L
        private const val CLOSE_CODE_REPLACED = 4001
    }

    private val lenientJson = Json { ignoreUnknownKeys = true }

    private val _status = MutableStateFlow<ConnectionStatus>(ConnectionStatus.Disconnected)
    val status: StateFlow<ConnectionStatus> = _status

    private val _activeTransport = MutableStateFlow<ActiveTransport>(ActiveTransport.None)
    val activeTransport: StateFlow<ActiveTransport> = _activeTransport

    private val _hostOS = MutableStateFlow<ShortcutOS?>(null)
    val hostOS: StateFlow<ShortcutOS?> = _hostOS

    private val _hostSupportsKey = MutableStateFlow(false)
    val hostSupportsKey: StateFlow<Boolean> = _hostSupportsKey

    private val _incomingMessages = MutableSharedFlow<ProtocolMessage>(
        extraBufferCapacity = 64,
        onBufferOverflow = BufferOverflow.DROP_OLDEST
    )
    val incomingMessages: SharedFlow<ProtocolMessage> = _incomingMessages

    private val _authExpiredEvents = MutableSharedFlow<Unit>(
        extraBufferCapacity = 1,
        onBufferOverflow = BufferOverflow.DROP_OLDEST
    )
    val authExpiredEvents: SharedFlow<Unit> = _authExpiredEvents

    private val _relayErrorEvents = MutableSharedFlow<RelayErrorEvent>(
        extraBufferCapacity = 8,
        onBufferOverflow = BufferOverflow.DROP_OLDEST
    )
    val relayErrorEvents: SharedFlow<RelayErrorEvent> = _relayErrorEvents

    @Volatile private var activeSocket: WebSocket? = null
    @Volatile private var probeSocket: WebSocket? = null
    @Volatile private var currentHost: PairedHost? = null
    @Volatile private var relaySession: RelaySession? = null

    private val scope = CoroutineScope(Dispatchers.IO + SupervisorJob())
    @Volatile private var reconnectJob: Job? = null
    @Volatile private var lanFallbackJob: Job? = null
    @Volatile private var lanProbeJob: Job? = null
    @Volatile private var livenessProbeJob: Job? = null
    private var backoffMs = 2000L

    @Synchronized
    fun connect(wsUrl: String, token: String, allowRemote: Boolean = false) {
        val validation = PairingValidator.validate(wsUrl, token)
        if (validation is PairingValidationResult.Invalid) {
            _status.value = ConnectionStatus.Error(PairingValidator.errorMessage(validation.reason))
            return
        }
        val valid = validation as PairingValidationResult.Valid
        if (!valid.isLocal && !allowRemote) {
            _status.value = ConnectionStatus.Error("非局域网地址未经确认")
            return
        }
        connect(
            PairedHost(
                lan = LanChannel(ws = valid.normalizedUrl, token = token.trim(), allowRemote = allowRemote)
            )
        )
    }

    @Synchronized
    fun connect(host: PairedHost) {
        if (!host.hasAnyChannel) {
            disconnect()
            return
        }
        val validationError = validateHostForConnect(host)
        if (validationError != null) {
            _status.value = ConnectionStatus.Error(validationError)
            return
        }
        val lan = host.lan
        val relay = host.relay

        currentHost = host
        cancelTimersLocked()
        closeSocketsLocked("Reconnecting")
        relaySession?.retire()
        relaySession = null
        resetHostCapabilitiesLocked()
        _activeTransport.value = ActiveTransport.None
        _status.value = ConnectionStatus.Connecting

        if (lan != null) {
            openLanSocketLocked(lan, fallbackRelay = relay)
        } else if (relay != null) {
            openRelaySocketLocked(relay)
        }
    }

    @Synchronized
    fun disconnect() {
        currentHost = null
        cancelTimersLocked()
        closeSocketsLocked("User disconnect")
        relaySession?.retire()
        relaySession = null
        backoffMs = 2000L
        resetHostCapabilitiesLocked()
        _activeTransport.value = ActiveTransport.None
        _status.value = ConnectionStatus.Disconnected
    }

    @Synchronized
    fun send(message: ProtocolMessage): Boolean {
        val ws = activeSocket ?: return false
        return when (_activeTransport.value) {
            is ActiveTransport.Relay -> {
                if (_status.value !is ConnectionStatus.Connected) return false
                val wire = relaySession?.sealMessage(message) ?: return false
                ws.send(wire)
            }
            else -> ws.send(lenientJson.encodeToString(ProtocolMessage.serializer(), message))
        }
    }

    /**
     * Verifies connection health or triggers immediate reconnect.
     * - If disconnected/error (or stuck without an active socket), resets backoff and reconnects immediately.
     * - If Connected, sends a single app-level ping and forces reconnect if no response arrives within timeout.
     */
    @Synchronized
    fun ensureAliveOrReconnect() {
        val host = currentHost ?: return
        when (_status.value) {
            is ConnectionStatus.Disconnected, is ConnectionStatus.Error -> {
                backoffMs = 2000L
                connect(host)
            }
            is ConnectionStatus.Connected -> {
                val ws = activeSocket
                if (ws == null) {
                    backoffMs = 2000L
                    connect(host)
                    return
                }
                if (livenessProbeJob?.isActive == true) return
                val sent = send(ProtocolMessage.ping(ts = nowEpochSeconds()))
                if (!sent) {
                    ws.cancel()
                    backoffMs = 2000L
                    connect(host)
                    return
                }
                livenessProbeJob = scope.launch {
                    delay(livenessProbeTimeoutMs)
                    synchronized(this@ConnectionManager) {
                        if (activeSocket === ws && livenessProbeJob === coroutineContext[Job]) {
                            livenessProbeJob = null
                            val target = currentHost ?: return@launch
                            logSafe { Log.w("ConnectionManager", "Liveness probe timed out; forcing reconnect") }
                            activeSocket = null
                            ws.cancel()
                            backoffMs = 2000L
                            connect(target)
                        }
                    }
                }
            }
            is ConnectionStatus.Connecting, is ConnectionStatus.WaitingForHost -> {
                if (activeSocket == null) {
                    backoffMs = 2000L
                    connect(host)
                }
            }
        }
    }

    /** Background LAN probe when on Relay and idle; promotes LAN socket if reachable. */
    @Synchronized
    fun probeLanAndSwitchBack(isIdle: () -> Boolean = { true }) {
        val host = currentHost ?: return
        val lan = host.lan ?: return
        if (_activeTransport.value !is ActiveTransport.Relay) return
        if (probeSocket != null || !isIdle()) return

        val request = buildLanWebSocketRequest(lan) ?: return
        lateinit var candidate: WebSocket
        candidate = client.newWebSocket(request, object : WebSocketListener() {
            override fun onOpen(webSocket: WebSocket, response: Response) {
                synchronized(this@ConnectionManager) {
                    if (webSocket !== probeSocket) {
                        webSocket.close(1000, "Stale probe")
                        return
                    }
                }
                webSocket.send(encodeLanHello(lenientJson))
            }

            override fun onMessage(webSocket: WebSocket, text: String) {
                val isPromoted = synchronized(this@ConnectionManager) { webSocket === activeSocket }
                if (isPromoted) {
                    handleLanMessage(webSocket, text)
                    return
                }
                val msg = try {
                    lenientJson.decodeFromString<ProtocolMessage>(text)
                } catch (_: Exception) {
                    return
                }
                if (msg.type != "hello") return

                var oldRelaySocket: WebSocket? = null
                var promoted = false
                synchronized(this@ConnectionManager) {
                    if (webSocket !== probeSocket) return
                    lanProbeJob?.cancel()
                    lanProbeJob = null
                    probeSocket = null

                    if (_activeTransport.value is ActiveTransport.Relay && currentHost?.lan == lan && isIdle()) {
                        oldRelaySocket = activeSocket
                        activeSocket = webSocket
                        relaySession?.retire()
                        relaySession = null
                        backoffMs = 2000L
                        _activeTransport.value = ActiveTransport.Lan
                        applyHostHelloLocked(msg)
                        _status.value = ConnectionStatus.Connected(msg.host?.takeIf { it.isNotBlank() })
                        promoted = true
                    } else {
                        webSocket.close(1000, "Probe cancelled")
                    }
                }
                oldRelaySocket?.close(1000, "Switched to LAN")
                if (promoted) {
                    _incomingMessages.tryEmit(msg)
                }
            }

            override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
                if (clearIfProbeLocked(webSocket)) return
                if (isActiveSocket(webSocket)) {
                    handleLanFailure(webSocket, t, response, fallbackRelay = currentHost?.relay)
                }
            }

            override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
                if (clearIfProbeLocked(webSocket)) return
                if (isActiveSocket(webSocket)) {
                    handleLanClosed(webSocket)
                }
            }
        })

        probeSocket = candidate
        lanProbeJob?.cancel()
        lanProbeJob = scope.launch {
            delay(lanFallbackTimeoutMs)
            synchronized(this@ConnectionManager) {
                if (probeSocket === candidate) {
                    probeSocket = null
                    candidate.cancel()
                }
            }
        }
    }

    private fun openLanSocketLocked(lan: LanChannel, fallbackRelay: RelayChannel?) {
        val request = buildLanWebSocketRequest(lan)
        if (request == null) {
            if (fallbackRelay != null) {
                openRelaySocketLocked(fallbackRelay)
            } else {
                _status.value = ConnectionStatus.Error("无效的服务器地址")
            }
            return
        }

        val ws = client.newWebSocket(request, object : WebSocketListener() {
            override fun onOpen(webSocket: WebSocket, response: Response) {
                synchronized(this@ConnectionManager) {
                    if (webSocket !== activeSocket) return
                    backoffMs = 2000L
                }
                webSocket.send(encodeLanHello(lenientJson))
            }

            override fun onMessage(webSocket: WebSocket, text: String) {
                handleLanMessage(webSocket, text)
            }

            override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
                handleLanFailure(webSocket, t, response, fallbackRelay)
            }

            override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
                handleLanClosed(webSocket)
            }
        })
        activeSocket = ws

        if (fallbackRelay != null) {
            lanFallbackJob?.cancel()
            lanFallbackJob = scope.launch {
                delay(lanFallbackTimeoutMs)
                synchronized(this@ConnectionManager) {
                    if (activeSocket === ws && _activeTransport.value !is ActiveTransport.Lan) {
                        logSafe { Log.d("ConnectionManager", "LAN connect timed out; falling back to Relay") }
                        activeSocket = null
                        ws.cancel()
                        openRelaySocketLocked(fallbackRelay)
                    }
                }
            }
        }
    }

    private fun handleLanMessage(webSocket: WebSocket, text: String) {
        synchronized(this) {
            if (webSocket !== activeSocket) return
            cancelLivenessProbeLocked()
        }
        try {
            val msg = lenientJson.decodeFromString<ProtocolMessage>(text)
            if (msg.type == "hello") {
                synchronized(this) {
                    if (webSocket !== activeSocket) return
                    lanFallbackJob?.cancel()
                    lanFallbackJob = null
                    _activeTransport.value = ActiveTransport.Lan
                    applyHostHelloLocked(msg)
                    _status.value = ConnectionStatus.Connected(msg.host?.takeIf { it.isNotBlank() })
                }
            }
            _incomingMessages.tryEmit(msg)
        } catch (e: Exception) {
            logSafe { Log.e("ConnectionManager", "Failed to decode LAN message: ${e.javaClass.simpleName}") }
        }
    }

    private fun handleLanFailure(
        webSocket: WebSocket,
        t: Throwable,
        response: Response?,
        fallbackRelay: RelayChannel?
    ) {
        var authExpired = false
        synchronized(this) {
            if (webSocket !== activeSocket) return
            lanFallbackJob?.cancel()
            lanFallbackJob = null

            val wasConnectedViaLan = _activeTransport.value is ActiveTransport.Lan
            if (response?.code == 401 && fallbackRelay == null) {
                reconnectJob?.cancel()
                currentHost = null
                activeSocket = null
                backoffMs = 2000L
                resetHostCapabilitiesLocked()
                _activeTransport.value = ActiveTransport.None
                _status.value = ConnectionStatus.Disconnected
                authExpired = true
            } else if (!wasConnectedViaLan && fallbackRelay != null) {
                logSafe { Log.d("ConnectionManager", "LAN failed during connect; falling back to Relay") }
                activeSocket = null
                openRelaySocketLocked(fallbackRelay)
            } else {
                activeSocket = null
                resetHostCapabilitiesLocked()
                _activeTransport.value = ActiveTransport.None
                _status.value = ConnectionStatus.Error(t.message ?: "Connection Failure")
                triggerReconnectLocked()
            }
        }
        if (authExpired) {
            _authExpiredEvents.tryEmit(Unit)
        }
    }

    private fun handleLanClosed(webSocket: WebSocket) {
        synchronized(this) {
            if (webSocket !== activeSocket) return
            lanFallbackJob?.cancel()
            lanFallbackJob = null
            activeSocket = null
            resetHostCapabilitiesLocked()
            _activeTransport.value = ActiveTransport.None
            _status.value = ConnectionStatus.Disconnected
            triggerReconnectLocked()
        }
    }

    private fun openRelaySocketLocked(relay: RelayChannel) {
        val keys = try {
            RelayCrypto.deriveKeysFromBase64(relay.relayKey)
        } catch (_: E2EException) {
            _status.value = ConnectionStatus.Error("无效的中继加密密钥")
            return
        }
        val request = RelaySession.buildRequest(relay, keys)
        if (request == null) {
            _status.value = ConnectionStatus.Error("无效的服务器地址")
            return
        }
        val relayHost = PairingValidator.extractHost(relay.ws) ?: relay.ws

        _status.value = ConnectionStatus.Connecting
        activeSocket = client.newWebSocket(request, object : WebSocketListener() {
            override fun onOpen(webSocket: WebSocket, response: Response) {
                synchronized(this@ConnectionManager) {
                    if (webSocket !== activeSocket) return
                    backoffMs = 2000L
                    relaySession = RelaySession(keys, nowEpochSeconds)
                    _activeTransport.value = ActiveTransport.Relay(relayHost)
                    _status.value = ConnectionStatus.WaitingForHost
                }
            }

            override fun onMessage(webSocket: WebSocket, text: String) = handleRelayMessage(webSocket, text)

            override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
                var authExpired = false
                synchronized(this@ConnectionManager) {
                    if (webSocket !== activeSocket) return
                    resetRelayStateLocked()
                    if (response?.code == 401 || response?.code == 403) {
                        reconnectJob?.cancel()
                        currentHost = null
                        backoffMs = 2000L
                        _status.value = ConnectionStatus.Disconnected
                        authExpired = true
                    } else {
                        _status.value = ConnectionStatus.Error(t.message ?: "Relay Connection Failure")
                        triggerReconnectLocked()
                    }
                }
                if (authExpired) _authExpiredEvents.tryEmit(Unit)
            }

            override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
                synchronized(this@ConnectionManager) {
                    if (webSocket !== activeSocket) return
                    resetRelayStateLocked()
                    _status.value = ConnectionStatus.Disconnected
                    if (code != CLOSE_CODE_REPLACED) triggerReconnectLocked()
                }
            }
        })
    }

    private fun resetRelayStateLocked() {
        relaySession?.retire()
        relaySession = null
        activeSocket = null
        resetHostCapabilitiesLocked()
        _activeTransport.value = ActiveTransport.None
    }

    private fun applyHostHelloLocked(msg: ProtocolMessage) {
        _hostOS.value = ShortcutOS.fromWireOS(msg.os)
        _hostSupportsKey.value = msg.capabilities?.contains("key") == true
    }

    private fun resetHostCapabilitiesLocked() {
        _hostOS.value = null
        _hostSupportsKey.value = false
    }

    private fun handleRelayMessage(webSocket: WebSocket, text: String) {
        var emitMessage: ProtocolMessage? = null
        var emitError: RelayErrorEvent? = null

        synchronized(this) {
            if (webSocket !== activeSocket) return
            val session = relaySession ?: return
            when (val action = session.handleIncomingText(text)) {
                is RelayIncomingAction.SendEncrypted -> {
                    cancelLivenessProbeLocked()
                    webSocket.send(action.wireJson)
                }
                RelayIncomingAction.HostOffline -> {
                    cancelLivenessProbeLocked()
                    resetHostCapabilitiesLocked()
                    _status.value = ConnectionStatus.WaitingForHost
                }
                is RelayIncomingAction.RelayError -> {
                    cancelLivenessProbeLocked()
                    if (action.setWaitingForHost) {
                        resetHostCapabilitiesLocked()
                        _status.value = ConnectionStatus.WaitingForHost
                    }
                    emitError = action.event
                }
                is RelayIncomingAction.AppMessage -> {
                    cancelLivenessProbeLocked()
                    if (action.message.type == "hello") {
                        applyHostHelloLocked(action.message)
                        _status.value = ConnectionStatus.Connected(action.connectedHost)
                    }
                    emitMessage = action.message
                }
                is RelayIncomingAction.ProtocolViolation -> {
                    logSafe { Log.w("ConnectionManager", "Relay E2E violation: ${action.reason}") }
                    session.retire()
                    relaySession = null
                    activeSocket = null
                    resetHostCapabilitiesLocked()
                    _activeTransport.value = ActiveTransport.None
                    _status.value = ConnectionStatus.Disconnected
                    webSocket.close(1008, "E2E verification failed")
                    triggerReconnectLocked()
                }
                RelayIncomingAction.Ignore -> Unit
            }
        }

        emitError?.let { _relayErrorEvents.tryEmit(it) }
        emitMessage?.let { _incomingMessages.tryEmit(it) }
    }

    @Synchronized
    private fun clearIfProbeLocked(webSocket: WebSocket): Boolean {
        if (webSocket !== probeSocket) return false
        lanProbeJob?.cancel()
        lanProbeJob = null
        probeSocket = null
        return true
    }

    @Synchronized
    private fun isActiveSocket(webSocket: WebSocket): Boolean = webSocket === activeSocket

    private fun cancelLivenessProbeLocked() {
        livenessProbeJob?.cancel()
        livenessProbeJob = null
    }

    private fun cancelTimersLocked() {
        reconnectJob?.cancel()
        reconnectJob = null
        lanFallbackJob?.cancel()
        lanFallbackJob = null
        lanProbeJob?.cancel()
        lanProbeJob = null
        cancelLivenessProbeLocked()
    }

    private fun closeSocketsLocked(reason: String) {
        activeSocket?.close(1000, reason)
        activeSocket = null
        probeSocket?.cancel()
        probeSocket = null
    }

    private fun triggerReconnectLocked() {
        reconnectJob?.cancel()
        reconnectJob = scope.launch {
            val currentBackoff = synchronized(this@ConnectionManager) {
                val b = backoffMs
                backoffMs = (backoffMs * 2).coerceAtMost(30000L)
                b
            }
            delay(currentBackoff)
            synchronized(this@ConnectionManager) {
                val host = currentHost ?: return@launch
                connect(host)
            }
        }
    }
}
