package cc.yuler.airvoice.services

import cc.yuler.airvoice.models.LanChannel
import cc.yuler.airvoice.models.OFFICIAL_RELAY_HOST
import cc.yuler.airvoice.models.PairedHost
import cc.yuler.airvoice.models.PairingValidationResult
import cc.yuler.airvoice.models.PairingValidator
import cc.yuler.airvoice.models.ProtocolMessage
import cc.yuler.airvoice.models.RelayChannel
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import okhttp3.Request

internal fun validateHostForConnect(host: PairedHost): String? {
    val lan = host.lan
    if (lan != null) {
        val lanCheck = PairingValidator.validate(lan.ws, lan.token)
        if (lanCheck is PairingValidationResult.Invalid) {
            return PairingValidator.errorMessage(lanCheck.reason)
        }
        val validLan = lanCheck as PairingValidationResult.Valid
        if (!validLan.isLocal && !lan.allowRemote) {
            return "非局域网地址未经确认"
        }
    }
    val relay = host.relay
    if (relay != null) {
        val urlErr = PairingValidator.validateWsUrlRaw(relay.ws)
        if (urlErr != null) {
            return PairingValidator.errorMessage(urlErr.reason)
        }
        if (!RelayCrypto.isValidKey(relay.relayKey)) {
            return "无效的中继加密密钥"
        }
        val relayHost = PairingValidator.extractHost(relay.ws).orEmpty()
        val isOfficial = relayHost.equals(OFFICIAL_RELAY_HOST, ignoreCase = true)
        if (!isOfficial && !relay.allowCustomHost) {
            return "自定义中继地址未经确认"
        }
    }
    return null
}

internal fun buildLanWebSocketRequest(lan: LanChannel): Request? = try {
    Request.Builder()
        .url(lan.ws)
        .header("Authorization", "Bearer ${lan.token.trim()}")
        .build()
} catch (_: IllegalArgumentException) {
    null
}

internal fun encodeLanHello(json: Json): String =
    json.encodeToString(
        ProtocolMessage.serializer(),
        ProtocolMessage(type = "hello", device = "Android Phone", app = "airvoice-android")
    )

internal inline fun logSafe(block: () -> Unit) {
    try {
        block()
    } catch (_: Throwable) {
        // Ignore unmocked android.util.Log in pure JVM unit tests
    }
}

sealed interface ConnectionStatus {
    object Disconnected : ConnectionStatus
    object Connecting : ConnectionStatus
    object WaitingForHost : ConnectionStatus
    data class Connected(val host: String?) : ConnectionStatus
    data class Error(val message: String) : ConnectionStatus
}

sealed interface ActiveTransport {
    object None : ActiveTransport
    object Lan : ActiveTransport
    data class Relay(val host: String) : ActiveTransport
}

data class RelayErrorEvent(
    val code: String,
    val message: String
)

internal sealed interface RelayIncomingAction {
    data class SendEncrypted(val wireJson: String) : RelayIncomingAction
    object HostOffline : RelayIncomingAction
    data class RelayError(val event: RelayErrorEvent, val setWaitingForHost: Boolean) : RelayIncomingAction
    data class AppMessage(val message: ProtocolMessage, val connectedHost: String?) : RelayIncomingAction
    data class ProtocolViolation(val reason: String) : RelayIncomingAction
    object Ignore : RelayIncomingAction
}

@Serializable
private data class RelayFrameHeader(
    val type: String = "",
    val online: Boolean = false,
    val code: String = "",
    val message: String = ""
)

/**
 * Encapsulates Relay WebSocket handshake request construction and per-connection
 * E2E encryption/decryption + replay-guard state.
 */
internal class RelaySession(
    private val keys: DerivedKeys,
    private val nowEpochSeconds: () -> Long
) {
    private val lenientJson = Json {
        ignoreUnknownKeys = true
        encodeDefaults = true
    }
    private val sender = E2ESender(keys.keyC2H, E2EDirection.C2H, keys.roomId)
    private val guard = SessionGuard(
        key = keys.keyH2C,
        dir = E2EDirection.H2C,
        roomId = keys.roomId,
        nowEpochSeconds = nowEpochSeconds
    )

    fun sealMessage(message: ProtocolMessage): String? {
        val plaintext = lenientJson.encodeToString(ProtocolMessage.serializer(), message)
            .toByteArray(Charsets.UTF_8)
        val env = try {
            sender.seal(plaintext)
        } catch (_: E2EException) {
            return null
        }
        return lenientJson.encodeToString(E2EEnvelope.serializer(), env)
    }

    fun handleIncomingText(text: String): RelayIncomingAction {
        val header = try {
            lenientJson.decodeFromString<RelayFrameHeader>(text)
        } catch (_: Exception) {
            return RelayIncomingAction.Ignore
        }

        return when (header.type) {
            "peer_status" -> {
                guard.retireCurrent()
                sender.reset()
                if (header.online) {
                    val hello = ProtocolMessage(
                        type = "hello",
                        device = "Android Phone",
                        app = "airvoice-android",
                        ts = nowEpochSeconds()
                    )
                    val wire = sealMessage(hello)
                        ?: return RelayIncomingAction.ProtocolViolation("Failed to seal hello")
                    RelayIncomingAction.SendEncrypted(wire)
                } else {
                    RelayIncomingAction.HostOffline
                }
            }

            "error" -> RelayIncomingAction.RelayError(
                event = RelayErrorEvent(code = header.code, message = header.message),
                setWaitingForHost = header.code == "peer_offline"
            )

            RelayCrypto.ENVELOPE_TYPE -> {
                val env = try {
                    lenientJson.decodeFromString<E2EEnvelope>(text)
                } catch (_: Exception) {
                    return RelayIncomingAction.ProtocolViolation("Malformed envelope")
                }
                val plaintext = try {
                    guard.open(env)
                } catch (e: E2EException) {
                    return RelayIncomingAction.ProtocolViolation("E2E verification failed: ${e.code}")
                }
                val msg = try {
                    lenientJson.decodeFromString<ProtocolMessage>(String(plaintext, Charsets.UTF_8))
                } catch (_: Exception) {
                    return RelayIncomingAction.Ignore
                }
                val hostName = if (msg.type == "hello") msg.host?.takeIf { it.isNotBlank() } else null
                RelayIncomingAction.AppMessage(message = msg, connectedHost = hostName)
            }

            else -> RelayIncomingAction.Ignore
        }
    }

    fun retire() {
        guard.retireCurrent()
    }

    companion object {
        private const val HEADER_ROOM = "X-Airvoice-Room"
        private const val HEADER_ROLE = "X-Airvoice-Role"
        private const val HEADER_AUTH = "X-Airvoice-Auth"
        private const val ROLE_CLIENT = "client"

        fun buildRequest(relay: RelayChannel, keys: DerivedKeys): Request? {
            val builder = try {
                Request.Builder()
                    .url(relay.ws)
                    .header(HEADER_ROOM, keys.roomId)
                    .header(HEADER_ROLE, ROLE_CLIENT)
                    .header(HEADER_AUTH, keys.clientAuth)
            } catch (_: IllegalArgumentException) {
                return null
            }
            relay.authKey?.trim()?.takeIf { it.isNotEmpty() }?.let { auth ->
                builder.header("Authorization", "Bearer $auth")
            }
            return builder.build()
        }
    }
}
