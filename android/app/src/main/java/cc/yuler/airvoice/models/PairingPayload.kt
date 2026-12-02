package cc.yuler.airvoice.models

import cc.yuler.airvoice.services.RelayCrypto
import cc.yuler.airvoice.ui.i18n.AppStrings
import cc.yuler.airvoice.ui.i18n.ZhStrings
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import java.net.Inet4Address
import java.net.Inet6Address
import java.net.InetAddress
import java.util.UUID

@Serializable
data class PairingPayload(
    val v: Int,
    val ws: String = "",
    val token: String = "",
    val mode: String? = null,
    val key: String? = null,
    val auth: String? = null,
    val lanWs: String? = null,
    val id: String? = null,
    val name: String? = null
)

enum class PairingValidationError {
    UNSUPPORTED_VERSION,
    EMPTY_TOKEN,
    INVALID_URL,
    UNSUPPORTED_SCHEME,
    CLEARTEXT_REMOTE_NOT_ALLOWED,
    UNSUPPORTED_MODE,
    INVALID_RELAY_KEY,
    INVALID_PAIRING_INPUT
}

sealed class PairingValidationResult {
    data class Valid(
        val payload: PairingPayload,
        val normalizedUrl: String,
        val host: String,
        val isLocal: Boolean,
        val isSecure: Boolean,
        val pairedHost: PairedHost,
        val isRelay: Boolean = false,
        val isOfficialRelay: Boolean = false,
        val hasExplicitHostId: Boolean = false
    ) : PairingValidationResult() {
        val requiresConfirmation: Boolean
            get() = if (isRelay) !isOfficialRelay else !isLocal
    }

    data class Invalid(val reason: PairingValidationError) : PairingValidationResult()
}

private data class ValidatedWsUrl(
    val normalizedUrl: String,
    val host: String,
    val isLocal: Boolean,
    val isSecure: Boolean
)

object PairingValidator {
    private val lenientJson = Json { ignoreUnknownKeys = true }

    fun errorMessage(error: PairingValidationError, strings: AppStrings = ZhStrings): String = when (error) {
        PairingValidationError.UNSUPPORTED_VERSION -> strings.errUnsupportedVersion
        PairingValidationError.EMPTY_TOKEN -> strings.errEmptyToken
        PairingValidationError.INVALID_URL -> strings.errInvalidUrl
        PairingValidationError.UNSUPPORTED_SCHEME -> strings.errUnsupportedScheme
        PairingValidationError.CLEARTEXT_REMOTE_NOT_ALLOWED -> strings.errCleartextRemote
        PairingValidationError.UNSUPPORTED_MODE -> strings.errUnsupportedMode
        PairingValidationError.INVALID_RELAY_KEY -> strings.errInvalidRelayKey
        PairingValidationError.INVALID_PAIRING_INPUT -> strings.errInvalidPairingInput
    }

    /**
     * Parses either an `airvoice://pair?...` deep link URI or a JSON pairing payload (`v: 1` / `v: 2`)
     * and validates transport security and credentials.
     */
    fun parseAndValidate(rawInput: String): PairingValidationResult {
        val trimmed = rawInput.trim()
        if (trimmed.isEmpty()) {
            return PairingValidationResult.Invalid(PairingValidationError.INVALID_PAIRING_INPUT)
        }
        if (trimmed.startsWith("airvoice://", ignoreCase = true)) {
            return parsePairingUri(trimmed)
        }
        if (trimmed.startsWith("{")) {
            val payload = try {
                lenientJson.decodeFromString<PairingPayload>(trimmed)
            } catch (_: Exception) {
                return PairingValidationResult.Invalid(PairingValidationError.INVALID_PAIRING_INPUT)
            }
            return validate(payload)
        }
        return PairingValidationResult.Invalid(PairingValidationError.INVALID_PAIRING_INPUT)
    }

    private fun parsePairingUri(rawUri: String): PairingValidationResult {
        val httpCandidate = "https://" + rawUri.substring("airvoice://".length)
        val parsed = httpCandidate.toHttpUrlOrNull()
            ?: return PairingValidationResult.Invalid(PairingValidationError.INVALID_PAIRING_INPUT)
        if (!parsed.host.equals("pair", ignoreCase = true)) {
            return PairingValidationResult.Invalid(PairingValidationError.INVALID_PAIRING_INPUT)
        }
        val version = parsed.queryParameter("v")?.trim()?.toIntOrNull()
            ?: return PairingValidationResult.Invalid(PairingValidationError.UNSUPPORTED_VERSION)
        val payload = PairingPayload(
            v = version,
            ws = parsed.queryParameter("ws")?.trim().orEmpty(),
            token = parsed.queryParameter("token")?.trim().orEmpty(),
            mode = parsed.queryParameter("mode")?.trim(),
            key = parsed.queryParameter("key")?.trim(),
            auth = parsed.queryParameter("auth")?.trim()?.takeIf { it.isNotEmpty() },
            lanWs = parsed.queryParameter("lanWs")?.trim()?.takeIf { it.isNotEmpty() },
            id = parsed.queryParameter("id")?.trim()?.takeIf { it.isNotEmpty() },
            name = parsed.queryParameter("name")?.trim()?.takeIf { it.isNotEmpty() }
        )
        return validate(payload)
    }

    fun validate(payload: PairingPayload): PairingValidationResult = when (payload.v) {
        1 -> validate(payload.ws, payload.token, payload)
        2 -> validateRelayV2(payload)
        else -> PairingValidationResult.Invalid(PairingValidationError.UNSUPPORTED_VERSION)
    }

    fun validate(
        wsUrl: String,
        token: String,
        originalPayload: PairingPayload? = null
    ): PairingValidationResult {
        val trimmedToken = token.trim()
        if (trimmedToken.isEmpty()) {
            return PairingValidationResult.Invalid(PairingValidationError.EMPTY_TOKEN)
        }

        val urlResult = validateWsUrl(wsUrl)
        if (urlResult is PairingValidationError) {
            return PairingValidationResult.Invalid(urlResult)
        }
        val validUrl = urlResult as ValidatedWsUrl
        val payload = originalPayload ?: PairingPayload(v = 1, ws = validUrl.normalizedUrl, token = trimmedToken)
        val explicitId = payload.id?.trim()?.takeIf { it.isNotEmpty() }
        val explicitName = payload.name?.trim()?.takeIf { it.isNotEmpty() }
        val pairedHost = PairedHost(
            id = explicitId ?: UUID.randomUUID().toString(),
            name = explicitName,
            lan = LanChannel(
                ws = validUrl.normalizedUrl,
                token = trimmedToken,
                allowRemote = !validUrl.isLocal
            )
        )
        return PairingValidationResult.Valid(
            payload = payload,
            normalizedUrl = validUrl.normalizedUrl,
            host = validUrl.host,
            isLocal = validUrl.isLocal,
            isSecure = validUrl.isSecure,
            pairedHost = pairedHost,
            isRelay = false,
            isOfficialRelay = false,
            hasExplicitHostId = explicitId != null
        )
    }

    private fun validateRelayV2(payload: PairingPayload): PairingValidationResult {
        if (!payload.mode.equals("relay", ignoreCase = false)) {
            return PairingValidationResult.Invalid(PairingValidationError.UNSUPPORTED_MODE)
        }

        val relayKey = payload.key?.trim().orEmpty()
        if (!RelayCrypto.isValidKey(relayKey)) {
            return PairingValidationResult.Invalid(PairingValidationError.INVALID_RELAY_KEY)
        }

        val relayUrlResult = validateWsUrl(payload.ws)
        if (relayUrlResult is PairingValidationError) {
            return PairingValidationResult.Invalid(relayUrlResult)
        }
        val validRelayUrl = relayUrlResult as ValidatedWsUrl

        val authKey = payload.auth?.trim()?.takeIf { it.isNotEmpty() }
        val lanWsRaw = payload.lanWs?.trim()?.takeIf { it.isNotEmpty() }
        val lanToken = payload.token.trim().takeIf { it.isNotEmpty() }

        val lanChannel: LanChannel? = if (lanWsRaw != null || lanToken != null) {
            if (lanWsRaw == null || lanToken == null) {
                return PairingValidationResult.Invalid(
                    if (lanToken == null) PairingValidationError.EMPTY_TOKEN else PairingValidationError.INVALID_URL
                )
            }
            val lanUrlResult = validateWsUrl(lanWsRaw)
            if (lanUrlResult is PairingValidationError) {
                return PairingValidationResult.Invalid(lanUrlResult)
            }
            val validLanUrl = lanUrlResult as ValidatedWsUrl
            LanChannel(
                ws = validLanUrl.normalizedUrl,
                token = lanToken,
                allowRemote = !validLanUrl.isLocal
            )
        } else {
            null
        }

        val isOfficial = validRelayUrl.host.equals(OFFICIAL_RELAY_HOST, ignoreCase = true)
        val explicitId = payload.id?.trim()?.takeIf { it.isNotEmpty() }
        val explicitName = payload.name?.trim()?.takeIf { it.isNotEmpty() }
        val pairedHost = PairedHost(
            id = explicitId ?: UUID.randomUUID().toString(),
            name = explicitName,
            lan = lanChannel,
            relay = RelayChannel(
                ws = validRelayUrl.normalizedUrl,
                relayKey = relayKey,
                authKey = authKey,
                allowCustomHost = !isOfficial
            )
        )

        return PairingValidationResult.Valid(
            payload = payload,
            normalizedUrl = validRelayUrl.normalizedUrl,
            host = validRelayUrl.host,
            isLocal = validRelayUrl.isLocal,
            isSecure = validRelayUrl.isSecure,
            pairedHost = pairedHost,
            isRelay = true,
            isOfficialRelay = isOfficial,
            hasExplicitHostId = explicitId != null
        )
    }

    internal fun validateWsUrlRaw(wsUrl: String): PairingValidationResult.Invalid? {
        val res = validateWsUrl(wsUrl)
        return if (res is PairingValidationError) PairingValidationResult.Invalid(res) else null
    }

    private fun validateWsUrl(wsUrl: String): Any {
        val trimmedUrl = wsUrl.trim()
        val schemeEnd = trimmedUrl.indexOf("://")
        if (schemeEnd <= 0) {
            return PairingValidationError.INVALID_URL
        }

        val scheme = trimmedUrl.substring(0, schemeEnd).lowercase()
        if (scheme != "ws" && scheme != "wss") {
            return PairingValidationError.UNSUPPORTED_SCHEME
        }

        val isSecure = scheme == "wss"
        val httpPrefix = if (isSecure) "https://" else "http://"
        val httpCandidate = httpPrefix + trimmedUrl.substring(schemeEnd + 3)
        val parsed = httpCandidate.toHttpUrlOrNull()
            ?: return PairingValidationError.INVALID_URL

        if (parsed.username.isNotEmpty() || parsed.password.isNotEmpty()) {
            return PairingValidationError.INVALID_URL
        }

        val host = parsed.host
        if (host.isBlank()) {
            return PairingValidationError.INVALID_URL
        }

        val isLocal = isLocalHost(host)
        if (!isSecure && !isLocal) {
            return PairingValidationError.CLEARTEXT_REMOTE_NOT_ALLOWED
        }

        val normalizedUrl = parsed.toString()
            .replaceFirst("https://", "wss://")
            .replaceFirst("http://", "ws://")

        return ValidatedWsUrl(
            normalizedUrl = normalizedUrl,
            host = host,
            isLocal = isLocal,
            isSecure = isSecure
        )
    }

    fun extractHost(wsUrl: String): String? {
        val trimmed = wsUrl.trim()
        val schemeEnd = trimmed.indexOf("://")
        if (schemeEnd <= 0) return null
        val scheme = trimmed.substring(0, schemeEnd).lowercase()
        val httpPrefix = if (scheme == "wss") "https://" else "http://"
        return (httpPrefix + trimmed.substring(schemeEnd + 3)).toHttpUrlOrNull()?.host
    }

    fun isLocalHost(rawHost: String): Boolean {
        var host = rawHost.trim()
        if (host.startsWith("[") && host.endsWith("]") && host.length >= 2) {
            host = host.substring(1, host.length - 1)
        }
        val zoneIdx = host.indexOf('%')
        if (zoneIdx >= 0) {
            host = host.substring(0, zoneIdx)
        }
        host = host.lowercase().trimEnd('.')
        if (host.isEmpty()) return false

        if (host == "localhost" ||
            host.endsWith(".localhost") ||
            host.endsWith(".local") ||
            host.endsWith(".lan") ||
            host.endsWith(".home.arpa")
        ) {
            return true
        }

        parseIpv4Bytes(host)?.let { bytes ->
            return isLocalIpv4(bytes)
        }

        if (host.contains(':')) {
            parseIpv6Bytes(host)?.let { bytes ->
                return isLocalIpv6(bytes)
            }
        }

        return false
    }

    fun isLocalAddress(address: InetAddress): Boolean {
        val bytes = address.address
        return when (address) {
            is Inet4Address -> bytes.size == 4 && isLocalIpv4(bytes)
            is Inet6Address -> bytes.size == 16 && isLocalIpv6(bytes)
            else -> false
        }
    }

    private fun isLocalIpv4(bytes: ByteArray): Boolean {
        val b0 = bytes[0].toInt() and 0xFF
        val b1 = bytes[1].toInt() and 0xFF
        return b0 == 127 ||
            b0 == 10 ||
            (b0 == 172 && b1 in 16..31) ||
            (b0 == 192 && b1 == 168) ||
            (b0 == 169 && b1 == 254) ||
            (b0 == 100 && b1 in 64..127)
    }

    private fun isLocalIpv6(bytes: ByteArray): Boolean {
        val isLoopback = (0 until 15).all { bytes[it].toInt() == 0 } && bytes[15].toInt() == 1
        if (isLoopback) return true

        val b0 = bytes[0].toInt() and 0xFF
        val b1 = bytes[1].toInt() and 0xFF

        if ((b0 and 0xFE) == 0xFC) return true
        if (b0 == 0xFE && (b1 and 0xC0) == 0x80) return true

        val isIpv4Mapped = (0 until 10).all { bytes[it].toInt() == 0 } &&
            (bytes[10].toInt() and 0xFF) == 0xFF &&
            (bytes[11].toInt() and 0xFF) == 0xFF
        if (isIpv4Mapped) {
            return isLocalIpv4(bytes.copyOfRange(12, 16))
        }

        return false
    }

    private fun parseIpv4Bytes(host: String): ByteArray? {
        val parts = host.split('.')
        if (parts.size != 4) return null
        val out = ByteArray(4)
        for (i in 0 until 4) {
            val part = parts[i]
            if (part.isEmpty() || part.length > 3 || !part.all { it in '0'..'9' }) return null
            if (part.length > 1 && part[0] == '0') return null
            val v = part.toIntOrNull() ?: return null
            if (v !in 0..255) return null
            out[i] = v.toByte()
        }
        return out
    }

    private fun parseIpv6Bytes(host: String): ByteArray? {
        val normalized = if (host.contains('.')) {
            val lastColon = host.lastIndexOf(':')
            if (lastColon < 0) return null
            val v4 = parseIpv4Bytes(host.substring(lastColon + 1)) ?: return null
            val hi = ((v4[0].toInt() and 0xFF) shl 8) or (v4[1].toInt() and 0xFF)
            val lo = ((v4[2].toInt() and 0xFF) shl 8) or (v4[3].toInt() and 0xFF)
            host.substring(0, lastColon + 1) + hi.toString(16) + ":" + lo.toString(16)
        } else {
            host
        }

        val doubleColonIdx = normalized.indexOf("::")
        if (doubleColonIdx >= 0 && normalized.indexOf("::", doubleColonIdx + 2) >= 0) {
            return null
        }

        val groups: List<Int> = if (doubleColonIdx >= 0) {
            val leftPart = normalized.substring(0, doubleColonIdx)
            val rightPart = normalized.substring(doubleColonIdx + 2)
            val left = if (leftPart.isEmpty()) emptyList() else parseHexGroups(leftPart) ?: return null
            val right = if (rightPart.isEmpty()) emptyList() else parseHexGroups(rightPart) ?: return null
            val missing = 8 - left.size - right.size
            if (missing < 1) return null
            left + List(missing) { 0 } + right
        } else {
            val parsed = parseHexGroups(normalized) ?: return null
            if (parsed.size != 8) return null
            parsed
        }

        val out = ByteArray(16)
        for (i in 0 until 8) {
            out[i * 2] = ((groups[i] ushr 8) and 0xFF).toByte()
            out[i * 2 + 1] = (groups[i] and 0xFF).toByte()
        }
        return out
    }

    private fun parseHexGroups(part: String): List<Int>? {
        val tokens = part.split(':')
        val result = ArrayList<Int>(tokens.size)
        for (tok in tokens) {
            if (tok.isEmpty() || tok.length > 4) return null
            val value = tok.toIntOrNull(16) ?: return null
            if (value !in 0..0xFFFF) return null
            result.add(value)
        }
        return result
    }
}
