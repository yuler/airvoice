package cc.yuler.airvoice.services

import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import java.io.File

class RelayCryptoTest {
    @Serializable
    private data class VectorFile(
        val description: String,
        val relayKey: String,
        val derived: DerivedVector,
        val frames: List<FrameVector>
    )

    @Serializable
    private data class DerivedVector(
        val roomId: String,
        val hostAuth: String,
        val clientAuth: String,
        val keyC2H: String,
        val keyH2C: String
    )

    @Serializable
    private data class FrameVector(
        val name: String,
        val direction: String,
        val sid: String,
        val seq: Long,
        val iv: String,
        val aad: String,
        val plaintext: String,
        val envelope: E2EEnvelope
    )

    private val json = Json { ignoreUnknownKeys = true }

    private fun loadVectors(): VectorFile {
        val candidates = listOf(
            File("../../cli/e2e/testdata/vectors.json"),
            File("../cli/e2e/testdata/vectors.json"),
            File("cli/e2e/testdata/vectors.json")
        )
        val file = candidates.firstOrNull { it.isFile }
            ?: error("Could not locate cli/e2e/testdata/vectors.json from ${File(".").absolutePath}")
        return json.decodeFromString(file.readText(Charsets.UTF_8))
    }

    @Test
    fun testCrossPlatformVectorsByteForByte() {
        val vectors = loadVectors()
        val derived = RelayCrypto.deriveKeysFromBase64(vectors.relayKey)

        assertEquals(vectors.derived.roomId, derived.roomId)
        assertEquals(vectors.derived.hostAuth, derived.hostAuth)
        assertEquals(vectors.derived.clientAuth, derived.clientAuth)
        assertEquals(vectors.derived.keyC2H, RelayCrypto.encodeBase64Url(derived.keyC2H))
        assertEquals(vectors.derived.keyH2C, RelayCrypto.encodeBase64Url(derived.keyH2C))

        for (frame in vectors.frames) {
            val dir = when (frame.direction) {
                "c2h" -> E2EDirection.C2H
                "h2c" -> E2EDirection.H2C
                else -> error("Unknown direction: ${frame.direction}")
            }
            val key = if (dir == E2EDirection.C2H) derived.keyC2H else derived.keyH2C
            val nonce = RelayCrypto.decodeBase64UrlExact(frame.iv, RelayCrypto.NONCE_SIZE)!!

            val aadStr = String(RelayCrypto.aad(dir, derived.roomId, frame.sid, frame.seq), Charsets.UTF_8)
            assertEquals("AAD mismatch for ${frame.name}", frame.aad, aadStr)

            val sealed = RelayCrypto.sealWithNonce(
                key = key,
                dir = dir,
                roomId = derived.roomId,
                sid = frame.sid,
                seq = frame.seq,
                nonce = nonce,
                plaintext = frame.plaintext.toByteArray(Charsets.UTF_8)
            )
            assertEquals("Envelope mismatch for ${frame.name}", frame.envelope, sealed)

            val opened = RelayCrypto.open(key, dir, derived.roomId, frame.envelope)
            assertEquals(
                "Plaintext mismatch for ${frame.name}",
                frame.plaintext,
                String(opened, Charsets.UTF_8)
            )
        }
    }

    @Test
    fun testKeyValidationRejectsMalformedKeys() {
        assertFalse(RelayCrypto.isValidKey(""))
        assertFalse(RelayCrypto.isValidKey("short"))
        // Padded base64url must be rejected
        assertFalse(RelayCrypto.isValidKey("AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA="))
        // Standard base64 (+ or /) must be rejected
        assertFalse(RelayCrypto.isValidKey("AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0e+yA"))
        assertTrue(RelayCrypto.isValidKey("AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA"))
    }

    @Test
    fun testOpenRejectsBadTagAndTamperedAad() {
        val vectors = loadVectors()
        val derived = RelayCrypto.deriveKeysFromBase64(vectors.relayKey)
        val env = vectors.frames.first { it.name == "c2h_hello" }.envelope

        // Flip a byte in ciphertext/tag
        val rawCt = RelayCrypto.decodeBase64UrlExact(env.ct)!!
        rawCt[rawCt.lastIndex] = (rawCt[rawCt.lastIndex].toInt() xor 0x01).toByte()
        val badTagEnv = env.copy(ct = RelayCrypto.encodeBase64Url(rawCt))
        assertE2EError(E2EErrorCode.AUTH_FAILED) {
            RelayCrypto.open(derived.keyC2H, E2EDirection.C2H, derived.roomId, badTagEnv)
        }

        // Wrong direction (AAD mismatch)
        assertE2EError(E2EErrorCode.AUTH_FAILED) {
            RelayCrypto.open(derived.keyC2H, E2EDirection.H2C, derived.roomId, env)
        }

        // Wrong seq (AAD mismatch)
        assertE2EError(E2EErrorCode.AUTH_FAILED) {
            RelayCrypto.open(derived.keyC2H, E2EDirection.C2H, derived.roomId, env.copy(seq = 2))
        }

        // Wrong key
        assertE2EError(E2EErrorCode.AUTH_FAILED) {
            RelayCrypto.open(derived.keyH2C, E2EDirection.C2H, derived.roomId, env)
        }
    }

    @Test
    fun testSessionGuardReplayAndHelloGating() {
        val vectors = loadVectors()
        val derived = RelayCrypto.deriveKeysFromBase64(vectors.relayKey)
        var now = 1700000000L
        val guard = SessionGuard(
            key = derived.keyC2H,
            dir = E2EDirection.C2H,
            roomId = derived.roomId,
            nowEpochSeconds = { now }
        )

        val helloVec = vectors.frames.first { it.name == "c2h_hello" }
        val textVec = vectors.frames.first { it.name == "c2h_text_unicode" }

        // Reject text frame at seq=2 for unauthenticated sid before hello
        assertE2EError(E2EErrorCode.HELLO_REQUIRED) {
            guard.open(textVec.envelope)
        }

        // Reject text frame at seq=1 for brand-new sid
        val unauthTextSeq1 = RelayCrypto.seal(
            derived.keyC2H,
            E2EDirection.C2H,
            derived.roomId,
            RelayCrypto.newSessionId(),
            1L,
            """{"type":"text","id":"1","content":"hi"}""".toByteArray(Charsets.UTF_8)
        )
        assertE2EError(E2EErrorCode.HELLO_REQUIRED) {
            guard.open(unauthTextSeq1)
        }

        // Valid hello at seq=1 succeeds
        val helloPlain = guard.open(helloVec.envelope)
        assertEquals(helloVec.plaintext, String(helloPlain, Charsets.UTF_8))

        // Replay of seq=1 fails
        assertE2EError(E2EErrorCode.REPLAYED_SEQUENCE) {
            guard.open(helloVec.envelope)
        }

        // seq=2 text succeeds
        val textPlain = guard.open(textVec.envelope)
        assertEquals(textVec.plaintext, String(textPlain, Charsets.UTF_8))

        // Replay of seq=2 fails
        assertE2EError(E2EErrorCode.REPLAYED_SEQUENCE) {
            guard.open(textVec.envelope)
        }

        // Retire current sid; replaying it must fail with REPLAYED_SESSION
        guard.retireCurrent()
        assertE2EError(E2EErrorCode.REPLAYED_SESSION) {
            guard.open(helloVec.envelope)
        }
    }

    @Test
    fun testSessionGuardRejectsStaleHelloTimestamp() {
        val vectors = loadVectors()
        val derived = RelayCrypto.deriveKeysFromBase64(vectors.relayKey)
        val helloVec = vectors.frames.first { it.name == "c2h_hello" }

        // 301 seconds past hello.ts (1700000000) -> stale
        val guardLate = SessionGuard(
            key = derived.keyC2H,
            dir = E2EDirection.C2H,
            roomId = derived.roomId,
            nowEpochSeconds = { 1700000301L }
        )
        assertE2EError(E2EErrorCode.STALE_HELLO) {
            guardLate.open(helloVec.envelope)
        }

        // 301 seconds before hello.ts -> stale
        val guardEarly = SessionGuard(
            key = derived.keyC2H,
            dir = E2EDirection.C2H,
            roomId = derived.roomId,
            nowEpochSeconds = { 1699999699L }
        )
        assertE2EError(E2EErrorCode.STALE_HELLO) {
            guardEarly.open(helloVec.envelope)
        }

        // Exactly 300 seconds skew -> allowed
        val guardBoundary = SessionGuard(
            key = derived.keyC2H,
            dir = E2EDirection.C2H,
            roomId = derived.roomId,
            nowEpochSeconds = { 1700000300L }
        )
        assertArrayEquals(helloVec.plaintext.toByteArray(Charsets.UTF_8), guardBoundary.open(helloVec.envelope))
    }

    @Test
    fun testSessionGuardRetiredRingEvictionAndSenderReset() {
        val vectors = loadVectors()
        val derived = RelayCrypto.deriveKeysFromBase64(vectors.relayKey)
        val now = 1700000000L
        val guard = SessionGuard(
            key = derived.keyC2H,
            dir = E2EDirection.C2H,
            roomId = derived.roomId,
            retiredLimit = 2,
            nowEpochSeconds = { now }
        )
        val sender = E2ESender(derived.keyC2H, E2EDirection.C2H, derived.roomId)
        val helloBytes = """{"type":"hello","device":"Pixel","ts":$now}""".toByteArray(Charsets.UTF_8)

        val env1 = sender.seal(helloBytes)
        guard.open(env1)

        sender.reset()
        val env2 = sender.seal(helloBytes)
        guard.open(env2) // retires env1.sid

        sender.reset()
        val env3 = sender.seal(helloBytes)
        guard.open(env3) // retires env2.sid (ring now [env1, env2])

        assertE2EError(E2EErrorCode.REPLAYED_SESSION) { guard.open(env1) }
        assertE2EError(E2EErrorCode.REPLAYED_SESSION) { guard.open(env2) }

        sender.reset()
        val env4 = sender.seal(helloBytes)
        guard.open(env4) // retires env3.sid, evicts env1.sid (ring now [env2, env3])

        assertE2EError(E2EErrorCode.REPLAYED_SESSION) { guard.open(env2) }
        assertE2EError(E2EErrorCode.REPLAYED_SESSION) { guard.open(env3) }
    }

    private fun assertE2EError(expected: E2EErrorCode, block: () -> Unit) {
        try {
            block()
            fail("Expected E2EException($expected)")
        } catch (e: E2EException) {
            assertEquals(expected, e.code)
        }
    }
}
