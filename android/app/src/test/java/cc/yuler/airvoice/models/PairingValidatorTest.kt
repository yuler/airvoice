package cc.yuler.airvoice.models

import cc.yuler.airvoice.AirvoiceApplication
import okhttp3.Request
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import java.io.IOException
import java.net.InetAddress

class PairingValidatorTest {
    @Test
    fun testValidLocalAddressesAccepted() {
        val localUrls = listOf(
            "ws://192.168.1.100:7383/ws",
            "ws://10.0.0.5:7655/ws",
            "ws://172.16.0.2:7655/ws",
            "ws://172.31.255.1:7655/ws",
            "ws://127.0.0.1:7655/ws",
            "ws://169.254.1.2:7655/ws",
            "ws://100.64.0.1:7655/ws",
            "ws://100.127.255.254:7655/ws",
            "ws://localhost:7655/ws",
            "ws://my-mac.local:7655/ws",
            "ws://[::1]:7655/ws",
            "ws://[fd7a:115c:a1e0::1]:7655/ws",
            "ws://[fe80::1]:7655/ws"
        )

        for (ws in localUrls) {
            val result = PairingValidator.validate(PairingPayload(v = 1, ws = ws, token = "tok-123"))
            assertTrue("Expected $ws to be valid, got $result", result is PairingValidationResult.Valid)
            val valid = result as PairingValidationResult.Valid
            assertTrue("Expected $ws to be local", valid.isLocal)
            assertFalse("Expected $ws to be cleartext ws", valid.isSecure)
        }
    }

    @Test
    fun testRejectsUnsupportedVersionEmptyTokenBadSchemesAndCleartextRemote() {
        assertEquals(
            PairingValidationResult.Invalid(PairingValidationError.UNSUPPORTED_VERSION),
            PairingValidator.validate(PairingPayload(v = 3, ws = "ws://192.168.1.1:7655/ws", token = "tok"))
        )

        assertEquals(
            PairingValidationResult.Invalid(PairingValidationError.UNSUPPORTED_MODE),
            PairingValidator.validate(PairingPayload(v = 2, ws = "ws://192.168.1.1:7655/ws", token = "tok"))
        )

        assertEquals(
            PairingValidationResult.Invalid(PairingValidationError.EMPTY_TOKEN),
            PairingValidator.validate(PairingPayload(v = 1, ws = "ws://192.168.1.1:7655/ws", token = "   "))
        )

        assertEquals(
            PairingValidationResult.Invalid(PairingValidationError.UNSUPPORTED_SCHEME),
            PairingValidator.validate(PairingPayload(v = 1, ws = "http://192.168.1.1:7655/ws", token = "tok"))
        )

        assertEquals(
            PairingValidationResult.Invalid(PairingValidationError.UNSUPPORTED_SCHEME),
            PairingValidator.validate(PairingPayload(v = 1, ws = "https://example.com/ws", token = "tok"))
        )

        assertEquals(
            PairingValidationResult.Invalid(PairingValidationError.INVALID_URL),
            PairingValidator.validate(PairingPayload(v = 1, ws = "ws://user:pass@192.168.1.1:7655/ws", token = "tok"))
        )

        val remoteCleartext = listOf(
            "ws://8.8.8.8:7655/ws",
            "ws://evil.example.com/ws",
            "ws://172.32.0.1:7655/ws",
            "ws://100.128.0.1:7655/ws",
            "ws://[2001:4860:4860::8888]:7655/ws"
        )
        for (ws in remoteCleartext) {
            assertEquals(
                "Expected $ws to be rejected as cleartext remote",
                PairingValidationResult.Invalid(PairingValidationError.CLEARTEXT_REMOTE_NOT_ALLOWED),
                PairingValidator.validate(PairingPayload(v = 1, ws = ws, token = "tok"))
            )
        }
    }

    @Test
    fun testRemoteWssAllowedButMarkedNonLocal() {
        val result = PairingValidator.validate(
            PairingPayload(v = 1, ws = "wss://tunnel.example.com:443/ws", token = "tok")
        )
        assertTrue(result is PairingValidationResult.Valid)
        val valid = result as PairingValidationResult.Valid
        assertFalse(valid.isLocal)
        assertTrue(valid.isSecure)
        assertEquals("tunnel.example.com", valid.host)
    }

    @Test
    fun testIpv4MappedIpv6AndInetAddressCheck() {
        assertTrue(PairingValidator.isLocalHost("::ffff:192.168.1.10"))
        assertFalse(PairingValidator.isLocalHost("::ffff:8.8.8.8"))
        assertTrue(PairingValidator.isLocalAddress(InetAddress.getByAddress(byteArrayOf(127, 0, 0, 1))))
        assertTrue(PairingValidator.isLocalAddress(InetAddress.getByAddress(byteArrayOf(10, 1, 2, 3))))
        assertFalse(PairingValidator.isLocalAddress(InetAddress.getByAddress(byteArrayOf(8, 8, 8, 8))))
    }

    @Test
    fun testOkHttpClientBlocksCleartextToNonLocalHost() {
        val client = AirvoiceApplication.createOkHttpClient()
        val request = Request.Builder().url("http://evil.example.com/ws").build()
        try {
            client.newCall(request).execute()
            fail("Expected cleartext request to non-local host to fail")
        } catch (e: IOException) {
            assertTrue(e.message?.contains("non-local") == true)
        }
    }

    @Test
    fun testV2OfficialHybridJsonAndDeepLinkUri() {
        val relayKey = "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA"
        val json = """
            {
              "v": 2,
              "mode": "relay",
              "ws": "wss://relay-airvoice.yuler.cc/ws",
              "key": "$relayKey",
              "lanWs": "ws://192.168.1.5:7654/ws",
              "token": "lan-token-123"
            }
        """.trimIndent()

        val result = PairingValidator.parseAndValidate(json)
        assertTrue("Expected valid hybrid v2 JSON, got $result", result is PairingValidationResult.Valid)
        val valid = result as PairingValidationResult.Valid
        assertTrue(valid.isRelay)
        assertTrue(valid.isOfficialRelay)
        assertFalse(valid.requiresConfirmation)
        assertEquals("relay-airvoice.yuler.cc", valid.host)
        assertEquals("ws://192.168.1.5:7654/ws", valid.pairedHost.lan?.ws)
        assertEquals("lan-token-123", valid.pairedHost.lan?.token)
        assertEquals("wss://relay-airvoice.yuler.cc/ws", valid.pairedHost.relay?.ws)
        assertEquals(relayKey, valid.pairedHost.relay?.relayKey)

        val uri = "airvoice://pair?v=2&mode=relay&ws=wss%3A%2F%2Frelay.example.com%2Fws" +
            "&key=$relayKey&auth=my-secret&lanWs=ws%3A%2F%2F10.0.0.2%3A7654%2Fws&token=lan-tok"
        val uriResult = PairingValidator.parseAndValidate(uri)
        assertTrue("Expected valid deep link URI, got $uriResult", uriResult is PairingValidationResult.Valid)
        val uriValid = uriResult as PairingValidationResult.Valid
        assertTrue(uriValid.isRelay)
        assertFalse(uriValid.isOfficialRelay)
        assertTrue(uriValid.requiresConfirmation)
        assertEquals("relay.example.com", uriValid.host)
        assertEquals("my-secret", uriValid.pairedHost.relay?.authKey)
        assertEquals("ws://10.0.0.2:7654/ws", uriValid.pairedHost.lan?.ws)
        assertEquals("lan-tok", uriValid.pairedHost.lan?.token)
    }

    @Test
    fun testV2TransportSecurityAndKeyValidation() {
        val relayKey = "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA"

        // Public ws:// rejected
        assertEquals(
            PairingValidationResult.Invalid(PairingValidationError.CLEARTEXT_REMOTE_NOT_ALLOWED),
            PairingValidator.validate(
                PairingPayload(v = 2, mode = "relay", ws = "ws://relay.example.com/ws", key = relayKey)
            )
        )

        // Private/Tailscale ws:// allowed for self-hosted relay (still requires custom confirmation)
        val localRelay = PairingValidator.validate(
            PairingPayload(v = 2, mode = "relay", ws = "ws://100.64.1.2:8787/ws", key = relayKey)
        )
        assertTrue(localRelay is PairingValidationResult.Valid)
        assertTrue((localRelay as PairingValidationResult.Valid).requiresConfirmation)

        // Invalid relay key rejected
        assertEquals(
            PairingValidationResult.Invalid(PairingValidationError.INVALID_RELAY_KEY),
            PairingValidator.validate(
                PairingPayload(v = 2, mode = "relay", ws = "wss://relay-airvoice.yuler.cc/ws", key = "bad-key")
            )
        )
    }
}
