package cc.yuler.airvoice.services

import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import java.security.GeneralSecurityException
import java.security.SecureRandom
import java.util.Base64
import javax.crypto.Cipher
import javax.crypto.Mac
import javax.crypto.spec.GCMParameterSpec
import javax.crypto.spec.SecretKeySpec
import kotlin.math.abs

enum class E2EDirection(val wireValue: String) {
    C2H("c2h"),
    H2C("h2c")
}

enum class E2EErrorCode {
    INVALID_KEY,
    INVALID_ENVELOPE,
    INVALID_SESSION_ID,
    INVALID_NONCE,
    AUTH_FAILED,
    REPLAYED_SESSION,
    REPLAYED_SEQUENCE,
    HELLO_REQUIRED,
    STALE_HELLO
}

class E2EException(
    val code: E2EErrorCode,
    message: String,
    cause: Throwable? = null
) : Exception(message, cause)

data class DerivedKeys(
    val roomId: String,
    val hostAuth: String,
    val clientAuth: String,
    val keyC2H: ByteArray,
    val keyH2C: ByteArray
) {
    override fun equals(other: Any?): Boolean {
        if (this === other) return true
        if (other !is DerivedKeys) return false
        return roomId == other.roomId &&
            hostAuth == other.hostAuth &&
            clientAuth == other.clientAuth &&
            keyC2H.contentEquals(other.keyC2H) &&
            keyH2C.contentEquals(other.keyH2C)
    }

    override fun hashCode(): Int {
        var result = roomId.hashCode()
        result = 31 * result + hostAuth.hashCode()
        result = 31 * result + clientAuth.hashCode()
        result = 31 * result + keyC2H.contentHashCode()
        result = 31 * result + keyH2C.contentHashCode()
        return result
    }
}

@Serializable
data class E2EEnvelope(
    val type: String,
    val v: Int,
    val sid: String,
    val seq: Long,
    val iv: String,
    val ct: String
)

object RelayCrypto {
    const val KEY_SIZE = 32
    const val ROOM_ID_SIZE = 16
    const val AUTH_SIZE = 32
    const val NONCE_SIZE = 12
    const val SESSION_ID_SIZE = 8
    const val GCM_TAG_BITS = 128
    const val GCM_TAG_BYTES = 16
    const val ENVELOPE_TYPE = "e2e"
    const val ENVELOPE_VERSION = 1
    const val DEFAULT_HELLO_MAX_SKEW_SECONDS = 300L
    const val DEFAULT_RETIRED_SID_LIMIT = 256

    private const val HMAC_SHA256 = "HmacSHA256"
    private const val AES_GCM_NOPADDING = "AES/GCM/NoPadding"
    private const val INFO_ROOM_ID = "airvoice-relay-room-v1"
    private const val INFO_HOST_AUTH = "airvoice-relay-host-auth-v1"
    private const val INFO_CLIENT_AUTH = "airvoice-relay-client-v1"
    private const val INFO_KEY_C2H = "airvoice-e2e-c2h-v1"
    private const val INFO_KEY_H2C = "airvoice-e2e-h2c-v1"

    private val secureRandom = SecureRandom()
    private val b64UrlEncoder = Base64.getUrlEncoder().withoutPadding()
    private val b64UrlDecoder = Base64.getUrlDecoder()

    fun encodeBase64Url(bytes: ByteArray): String = b64UrlEncoder.encodeToString(bytes)

    fun decodeBase64UrlExact(encoded: String, expectedSize: Int? = null): ByteArray? {
        if (encoded.isEmpty() || encoded.contains('=')) return null
        val decoded = try {
            b64UrlDecoder.decode(encoded)
        } catch (_: IllegalArgumentException) {
            return null
        }
        if (expectedSize != null && decoded.size != expectedSize) return null
        if (encodeBase64Url(decoded) != encoded) return null
        return decoded
    }

    fun parseKey(encoded: String): ByteArray {
        return decodeBase64UrlExact(encoded, KEY_SIZE)
            ?: throw E2EException(
                E2EErrorCode.INVALID_KEY,
                "e2e: relay key must be 32 bytes base64url-encoded without padding"
            )
    }

    fun isValidKey(encoded: String): Boolean = decodeBase64UrlExact(encoded, KEY_SIZE) != null

    fun deriveKeys(rawKey: ByteArray): DerivedKeys {
        if (rawKey.size != KEY_SIZE) {
            throw E2EException(E2EErrorCode.INVALID_KEY, "e2e: invalid key length")
        }
        val prk = hkdfExtract(salt = null, ikm = rawKey)
        val roomRaw = hkdfExpand(prk, INFO_ROOM_ID.toByteArray(Charsets.UTF_8), ROOM_ID_SIZE)
        val hostAuthRaw = hkdfExpand(prk, INFO_HOST_AUTH.toByteArray(Charsets.UTF_8), AUTH_SIZE)
        val clientAuthRaw = hkdfExpand(prk, INFO_CLIENT_AUTH.toByteArray(Charsets.UTF_8), AUTH_SIZE)
        val keyC2H = hkdfExpand(prk, INFO_KEY_C2H.toByteArray(Charsets.UTF_8), KEY_SIZE)
        val keyH2C = hkdfExpand(prk, INFO_KEY_H2C.toByteArray(Charsets.UTF_8), KEY_SIZE)
        return DerivedKeys(
            roomId = encodeBase64Url(roomRaw),
            hostAuth = encodeBase64Url(hostAuthRaw),
            clientAuth = encodeBase64Url(clientAuthRaw),
            keyC2H = keyC2H,
            keyH2C = keyH2C
        )
    }

    fun deriveKeysFromBase64(encoded: String): DerivedKeys = deriveKeys(parseKey(encoded))

    fun newSessionId(): String {
        val raw = ByteArray(SESSION_ID_SIZE)
        secureRandom.nextBytes(raw)
        return encodeBase64Url(raw)
    }

    fun isValidSessionId(sid: String): Boolean =
        decodeBase64UrlExact(sid, SESSION_ID_SIZE) != null

    fun aad(dir: E2EDirection, roomId: String, sid: String, seq: Long): ByteArray =
        "airvoice-e2e-v1|${dir.wireValue}|$roomId|$sid|$seq".toByteArray(Charsets.UTF_8)

    fun seal(
        key: ByteArray,
        dir: E2EDirection,
        roomId: String,
        sid: String,
        seq: Long,
        plaintext: ByteArray
    ): E2EEnvelope {
        val nonce = ByteArray(NONCE_SIZE)
        secureRandom.nextBytes(nonce)
        return sealWithNonce(key, dir, roomId, sid, seq, nonce, plaintext)
    }

    fun sealWithNonce(
        key: ByteArray,
        dir: E2EDirection,
        roomId: String,
        sid: String,
        seq: Long,
        nonce: ByteArray,
        plaintext: ByteArray
    ): E2EEnvelope {
        if (key.size != KEY_SIZE) {
            throw E2EException(E2EErrorCode.INVALID_KEY, "e2e: invalid key length")
        }
        if (roomId.isEmpty() || seq <= 0L) {
            throw E2EException(E2EErrorCode.INVALID_ENVELOPE, "e2e: invalid roomId or seq")
        }
        if (!isValidSessionId(sid)) {
            throw E2EException(E2EErrorCode.INVALID_SESSION_ID, "e2e: invalid session id")
        }
        if (nonce.size != NONCE_SIZE) {
            throw E2EException(E2EErrorCode.INVALID_NONCE, "e2e: invalid nonce length")
        }

        val cipher = Cipher.getInstance(AES_GCM_NOPADDING)
        cipher.init(
            Cipher.ENCRYPT_MODE,
            SecretKeySpec(key, "AES"),
            GCMParameterSpec(GCM_TAG_BITS, nonce)
        )
        cipher.updateAAD(aad(dir, roomId, sid, seq))
        val ciphertext = cipher.doFinal(plaintext)

        return E2EEnvelope(
            type = ENVELOPE_TYPE,
            v = ENVELOPE_VERSION,
            sid = sid,
            seq = seq,
            iv = encodeBase64Url(nonce),
            ct = encodeBase64Url(ciphertext)
        )
    }

    fun open(
        key: ByteArray,
        dir: E2EDirection,
        roomId: String,
        env: E2EEnvelope
    ): ByteArray {
        if (key.size != KEY_SIZE) {
            throw E2EException(E2EErrorCode.INVALID_KEY, "e2e: invalid key length")
        }
        if (env.type != ENVELOPE_TYPE || env.v != ENVELOPE_VERSION || roomId.isEmpty() || env.seq <= 0L) {
            throw E2EException(E2EErrorCode.INVALID_ENVELOPE, "e2e: invalid envelope")
        }
        if (!isValidSessionId(env.sid)) {
            throw E2EException(E2EErrorCode.INVALID_SESSION_ID, "e2e: invalid session id")
        }

        val nonce = decodeBase64UrlExact(env.iv, NONCE_SIZE)
            ?: throw E2EException(E2EErrorCode.INVALID_NONCE, "e2e: invalid nonce")
        val ct = decodeBase64UrlExact(env.ct)
            ?: throw E2EException(E2EErrorCode.INVALID_ENVELOPE, "e2e: invalid ciphertext encoding")
        if (ct.size < GCM_TAG_BYTES) {
            throw E2EException(E2EErrorCode.AUTH_FAILED, "e2e: ciphertext shorter than tag")
        }

        return try {
            val cipher = Cipher.getInstance(AES_GCM_NOPADDING)
            cipher.init(
                Cipher.DECRYPT_MODE,
                SecretKeySpec(key, "AES"),
                GCMParameterSpec(GCM_TAG_BITS, nonce)
            )
            cipher.updateAAD(aad(dir, roomId, env.sid, env.seq))
            cipher.doFinal(ct)
        } catch (e: GeneralSecurityException) {
            throw E2EException(E2EErrorCode.AUTH_FAILED, "e2e: authentication failed", e)
        }
    }

    internal fun hkdfExtract(salt: ByteArray?, ikm: ByteArray): ByteArray {
        val actualSalt = if (salt == null || salt.isEmpty()) ByteArray(32) else salt
        val mac = Mac.getInstance(HMAC_SHA256)
        mac.init(SecretKeySpec(actualSalt, HMAC_SHA256))
        return mac.doFinal(ikm)
    }

    internal fun hkdfExpand(prk: ByteArray, info: ByteArray, length: Int): ByteArray {
        require(length in 1..(255 * 32)) { "Invalid HKDF output length: $length" }
        val mac = Mac.getInstance(HMAC_SHA256)
        val keySpec = SecretKeySpec(prk, HMAC_SHA256)
        val result = ByteArray(length)
        var prev = ByteArray(0)
        var offset = 0
        var counter = 1
        while (offset < length) {
            mac.init(keySpec)
            mac.update(prev)
            mac.update(info)
            mac.update(counter.toByte())
            prev = mac.doFinal()
            val copyLen = minOf(prev.size, length - offset)
            System.arraycopy(prev, 0, result, offset, copyLen)
            offset += copyLen
            counter++
        }
        return result
    }
}

class E2ESender(
    key: ByteArray,
    private val dir: E2EDirection,
    private val roomId: String
) {
    private val keyCopy: ByteArray
    private var sid: String
    private var seq: Long = 0L

    init {
        if (key.size != RelayCrypto.KEY_SIZE) {
            throw E2EException(E2EErrorCode.INVALID_KEY, "e2e: invalid key length")
        }
        if (roomId.isEmpty()) {
            throw E2EException(E2EErrorCode.INVALID_ENVELOPE, "e2e: roomId is required")
        }
        keyCopy = key.copyOf()
        sid = RelayCrypto.newSessionId()
    }

    @Synchronized
    fun reset() {
        sid = RelayCrypto.newSessionId()
        seq = 0L
    }

    @Synchronized
    fun seal(plaintext: ByteArray): E2EEnvelope {
        seq += 1L
        return RelayCrypto.seal(keyCopy, dir, roomId, sid, seq, plaintext)
    }
}

@Serializable
private data class HelloHeader(
    val type: String = "",
    val ts: Long = 0L
)

class SessionGuard(
    key: ByteArray,
    private val dir: E2EDirection,
    private val roomId: String,
    private val maxSkewSeconds: Long = RelayCrypto.DEFAULT_HELLO_MAX_SKEW_SECONDS,
    private val retiredLimit: Int = RelayCrypto.DEFAULT_RETIRED_SID_LIMIT,
    private val nowEpochSeconds: () -> Long = { System.currentTimeMillis() / 1000L }
) {
    private val lenientJson = Json { ignoreUnknownKeys = true }
    private val keyCopy: ByteArray
    private var activeSid: String? = null
    private var lastSeq: Long = 0L
    private val retired = LinkedHashSet<String>()

    init {
        if (key.size != RelayCrypto.KEY_SIZE) {
            throw E2EException(E2EErrorCode.INVALID_KEY, "e2e: invalid key length")
        }
        if (roomId.isEmpty()) {
            throw E2EException(E2EErrorCode.INVALID_ENVELOPE, "e2e: roomId is required")
        }
        require(maxSkewSeconds > 0L) { "maxSkewSeconds must be positive" }
        require(retiredLimit > 0) { "retiredLimit must be positive" }
        keyCopy = key.copyOf()
    }

    @Synchronized
    fun open(env: E2EEnvelope): ByteArray {
        if (env.type != RelayCrypto.ENVELOPE_TYPE || env.v != RelayCrypto.ENVELOPE_VERSION || env.seq <= 0L) {
            throw E2EException(E2EErrorCode.INVALID_ENVELOPE, "e2e: invalid envelope")
        }
        if (!RelayCrypto.isValidSessionId(env.sid)) {
            throw E2EException(E2EErrorCode.INVALID_SESSION_ID, "e2e: invalid session id")
        }
        if (retired.contains(env.sid)) {
            throw E2EException(E2EErrorCode.REPLAYED_SESSION, "e2e: replayed retired session id")
        }

        if (activeSid != null && env.sid == activeSid) {
            if (env.seq <= lastSeq) {
                throw E2EException(E2EErrorCode.REPLAYED_SEQUENCE, "e2e: replayed or out-of-order sequence")
            }
            val plaintext = RelayCrypto.open(keyCopy, dir, roomId, env)
            lastSeq = env.seq
            return plaintext
        }

        if (env.seq != 1L) {
            throw E2EException(E2EErrorCode.HELLO_REQUIRED, "e2e: new session must start with hello at seq 1")
        }
        val plaintext = RelayCrypto.open(keyCopy, dir, roomId, env)

        val header = try {
            lenientJson.decodeFromString<HelloHeader>(String(plaintext, Charsets.UTF_8))
        } catch (_: Exception) {
            throw E2EException(E2EErrorCode.HELLO_REQUIRED, "e2e: new session must start with hello at seq 1")
        }
        if (header.type != "hello") {
            throw E2EException(E2EErrorCode.HELLO_REQUIRED, "e2e: new session must start with hello at seq 1")
        }
        if (header.ts <= 0L || abs(nowEpochSeconds() - header.ts) > maxSkewSeconds) {
            throw E2EException(E2EErrorCode.STALE_HELLO, "e2e: hello timestamp outside allowed skew")
        }

        activeSid?.let { retireLocked(it) }
        activeSid = env.sid
        lastSeq = 1L
        return plaintext
    }

    @Synchronized
    fun retireCurrent() {
        val current = activeSid ?: return
        retireLocked(current)
        activeSid = null
        lastSeq = 0L
    }

    private fun retireLocked(sid: String) {
        if (retired.contains(sid)) return
        if (retired.size >= retiredLimit) {
            val oldest = retired.iterator().next()
            retired.remove(oldest)
        }
        retired.add(sid)
    }
}
