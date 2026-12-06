package cc.yuler.airvoice.models

import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Test

class ProtocolMessageTest {
    @Test
    fun testPairingPayloadDeserialization() {
        val jsonStr = """{"v":1,"ws":"ws://192.168.1.10:7383/ws","token":"test-token"}"""
        val payload = Json.decodeFromString<PairingPayload>(jsonStr)
        assertEquals(1, payload.v)
        assertEquals("ws://192.168.1.10:7383/ws", payload.ws)
        assertEquals("test-token", payload.token)
    }

    @Test
    fun testProtocolMessageSerialization() {
        val msg = ProtocolMessage(type = "hello", id = "test-id", device = "Android", app = "0.1.0")
        val jsonStr = Json.encodeToString(ProtocolMessage.serializer(), msg)
        println("SERIALIZED JSON: $jsonStr")
        assert(jsonStr.contains("\"id\":\"test-id\""))
    }

    @Test
    fun testAckDecoding() {
        val jsonStr = """{"type":"ack","id":"msg-1","ok":true}"""
        val msg = Json { ignoreUnknownKeys = true }.decodeFromString<ProtocolMessage>(jsonStr)
        assertEquals("ack", msg.type)
        assertEquals("msg-1", msg.id)
        assertEquals(true, msg.ok)
    }

    @Test
    fun testClientHelloAdvertisesVoiceTriggerCapability() {
        val json = Json { ignoreUnknownKeys = true }
        val hello = ProtocolMessage.clientHello(ts = 1733060000L)
        val encoded = json.encodeToString(ProtocolMessage.serializer(), hello)
        val decoded = json.decodeFromString<ProtocolMessage>(encoded)
        assertEquals("hello", decoded.type)
        assertEquals(listOf("voice_trigger"), decoded.capabilities)
        assertEquals(1733060000L, decoded.ts)
    }

    @Test
    fun testVoiceCommandDecoding() {
        val json = Json { ignoreUnknownKeys = true }
        val raw = """{"type":"voice","id":"550e8400-e29b-41d4-a716-446655440000","action":"toggle","ts":1733060000}"""
        val msg = json.decodeFromString<ProtocolMessage>(raw)
        assertEquals("voice", msg.type)
        assertEquals("550e8400-e29b-41d4-a716-446655440000", msg.id)
        assertEquals("toggle", msg.action)
        assertEquals(1733060000L, msg.ts)
    }

    @Test
    fun testVoiceAckOkAndErrorSerialization() {
        val json = Json { ignoreUnknownKeys = true }
        val okMsg = ProtocolMessage.voiceAckOk(id = "cmd-1", state = "listening", ts = 1733060000L)
        val okDecoded = json.decodeFromString<ProtocolMessage>(
            json.encodeToString(ProtocolMessage.serializer(), okMsg)
        )
        assertEquals("voice_ack", okDecoded.type)
        assertEquals("cmd-1", okDecoded.id)
        assertEquals(true, okDecoded.ok)
        assertEquals("listening", okDecoded.state)
        assertEquals(1733060000L, okDecoded.ts)

        val errMsg = ProtocolMessage.voiceAckError(
            id = "cmd-2",
            code = "not_calibrated",
            message = "Calibrate first",
            ts = 1733060001L
        )
        val errDecoded = json.decodeFromString<ProtocolMessage>(
            json.encodeToString(ProtocolMessage.serializer(), errMsg)
        )
        assertEquals("voice_ack", errDecoded.type)
        assertEquals("cmd-2", errDecoded.id)
        assertEquals(false, errDecoded.ok)
        assertEquals("not_calibrated", errDecoded.code)
        assertEquals("Calibrate first", errDecoded.message)
        assertEquals(1733060001L, errDecoded.ts)
    }
}
