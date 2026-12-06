import XCTest
@testable import Airvoice

final class ProtocolMessageTests: XCTestCase {
    
    func testPairingPayloadDecoding() throws {
        let jsonString = """
        {
            "v": 1,
            "ws": "ws://192.168.1.100:7383/ws",
            "token": "test-uuid-token"
        }
        """
        
        let payload = try PairingPayload.decode(from: jsonString)
        XCTAssertEqual(payload.v, 1)
        XCTAssertEqual(payload.ws, "ws://192.168.1.100:7383/ws")
        XCTAssertEqual(payload.token, "test-uuid-token")
    }

    func testPairingPayloadValidationAcceptsLocalAddresses() throws {
        let localURLs = [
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
            "ws://[fe80::1]:7655/ws",
        ]

        for ws in localURLs {
            let payload = PairingPayload(v: 1, ws: ws, token: "valid-token")
            let validated = try payload.validate()
            XCTAssertTrue(validated.isLocal, "Expected \(ws) to be recognized as local")
            XCTAssertFalse(validated.isSecure)
        }
    }

    func testPairingPayloadValidationRejectsInvalidPayloads() {
        let badVersion = PairingPayload(v: 3, ws: "ws://192.168.1.100:7383/ws", token: "tok")
        XCTAssertThrowsError(try badVersion.validate()) { error in
            XCTAssertEqual(error as? PairingValidationError, .unsupportedVersion(3))
        }

        let badV2Mode = PairingPayload(v: 2, ws: "ws://192.168.1.100:7383/ws", token: "tok")
        XCTAssertThrowsError(try badV2Mode.validate()) { error in
            XCTAssertEqual(error as? PairingValidationError, .invalidMode)
        }

        let emptyToken = PairingPayload(v: 1, ws: "ws://192.168.1.100:7383/ws", token: "   ")
        XCTAssertThrowsError(try emptyToken.validate()) { error in
            XCTAssertEqual(error as? PairingValidationError, .emptyToken)
        }

        let httpScheme = PairingPayload(v: 1, ws: "http://192.168.1.100:7383/ws", token: "tok")
        XCTAssertThrowsError(try httpScheme.validate()) { error in
            XCTAssertEqual(error as? PairingValidationError, .unsupportedScheme("http"))
        }

        let remoteCleartext = [
            ("ws://8.8.8.8:7655/ws", "8.8.8.8"),
            ("ws://evil.example.com/ws", "evil.example.com"),
            ("ws://172.32.0.1:7655/ws", "172.32.0.1"),
            ("ws://100.128.0.1:7655/ws", "100.128.0.1"),
        ]
        for (ws, expectedHost) in remoteCleartext {
            let payload = PairingPayload(v: 1, ws: ws, token: "tok")
            XCTAssertThrowsError(try payload.validate(), "Expected \(ws) to be rejected") { error in
                XCTAssertEqual(error as? PairingValidationError, .cleartextRemoteNotAllowed(host: expectedHost))
            }
        }
    }

    func testPairingPayloadAllowsRemoteWssAndMarksNonLocal() throws {
        let payload = PairingPayload(v: 1, ws: "wss://tunnel.example.com:443/ws", token: "tok")
        let validated = try payload.validate()
        XCTAssertFalse(validated.isLocal)
        XCTAssertTrue(validated.isSecure)
        XCTAssertEqual(validated.host, "tunnel.example.com")
        XCTAssertTrue(validated.needsConfirmation)
        XCTAssertFalse(validated.isCustomRelay)
    }

    func testPairingPayloadV2HybridJSONOfficialRelayNeedsNoConfirmation() throws {
        let key = "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA"
        let json = """
        {
            "v": 2,
            "mode": "relay",
            "ws": "wss://relay-airvoice.yuler.cc/ws",
            "key": "\(key)",
            "lanWs": "ws://192.168.1.5:7654/ws",
            "token": "lan-token-1"
        }
        """
        let payload = try PairingPayload.decode(from: json)
        let validated = try payload.validate()
        XCTAssertEqual(validated.relayChannel?.host, "relay-airvoice.yuler.cc")
        XCTAssertEqual(validated.relayChannel?.relayKey, key)
        XCTAssertEqual(validated.relayChannel?.isOfficial, true)
        XCTAssertEqual(validated.lanChannel?.url.absoluteString, "ws://192.168.1.5:7654/ws")
        XCTAssertEqual(validated.lanChannel?.token, "lan-token-1")
        XCTAssertFalse(validated.needsConfirmation)
        XCTAssertFalse(validated.isCustomRelay)
    }

    func testPairingPayloadV2CustomRelayURIRequiresConfirmation() throws {
        let key = "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA"
        let uri = "airvoice://pair?v=2&mode=relay&ws=wss%3A%2F%2Frelay.example.com%2Fws&key=\(key)&auth=my-secret&lanWs=ws%3A%2F%2F10.0.0.8%3A7654%2Fws&token=lan-tok"
        let payload = try PairingPayload.decode(from: uri)
        let validated = try payload.validate()
        XCTAssertEqual(validated.relayChannel?.host, "relay.example.com")
        XCTAssertEqual(validated.relayChannel?.authKey, "my-secret")
        XCTAssertEqual(validated.relayChannel?.isOfficial, false)
        XCTAssertEqual(validated.lanChannel?.url.absoluteString, "ws://10.0.0.8:7654/ws")
        XCTAssertEqual(validated.lanChannel?.token, "lan-tok")
        XCTAssertTrue(validated.needsConfirmation)
        XCTAssertTrue(validated.isCustomRelay)
        XCTAssertEqual(validated.confirmationHost, "relay.example.com")
    }

    func testPairingPayloadV2RejectsCleartextPublicRelayAndBadKey() {
        let key = "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA"
        let cleartext = PairingPayload(v: 2, mode: "relay", ws: "ws://relay.example.com/ws", key: key)
        XCTAssertThrowsError(try cleartext.validate()) { error in
            XCTAssertEqual(error as? PairingValidationError, .cleartextRemoteNotAllowed(host: "relay.example.com"))
        }

        let badKey = PairingPayload(v: 2, mode: "relay", ws: "wss://relay-airvoice.yuler.cc/ws", key: "short")
        XCTAssertThrowsError(try badKey.validate()) { error in
            XCTAssertEqual(error as? PairingValidationError, .invalidRelayKey)
        }

        // Local/private self-hosted relay allows ws://
        let localRelay = PairingPayload(v: 2, mode: "relay", ws: "ws://100.64.1.2:8787/ws", key: key)
        XCTAssertNoThrow(try localRelay.validate())
    }
    
    func testOutboundHelloEncoding() throws {
        let hello = OutboundHello(device: "iPhone", app: "0.1.0")
        let data = try JSONEncoder().encode(hello)
        let json = try XCTUnwrap(JSONSerialization.jsonObject(with: data) as? [String: Any])
        
        XCTAssertEqual(json["type"] as? String, "hello")
        XCTAssertEqual(json["device"] as? String, "iPhone")
        XCTAssertEqual(json["app"] as? String, "0.1.0")
        XCTAssertEqual(json["capabilities"] as? [String], ["voice_trigger"])
    }

    func testOutboundVoiceAckEncoding() throws {
        let okAck = OutboundVoiceAck.success(id: "cmd-1", state: .listening, ts: 1733060000)
        let okData = try JSONEncoder().encode(okAck)
        let okJSON = try XCTUnwrap(JSONSerialization.jsonObject(with: okData) as? [String: Any])

        XCTAssertEqual(okJSON["type"] as? String, "voice_ack")
        XCTAssertEqual(okJSON["id"] as? String, "cmd-1")
        XCTAssertEqual(okJSON["ok"] as? Bool, true)
        XCTAssertEqual(okJSON["state"] as? String, "listening")
        XCTAssertEqual(okJSON["ts"] as? Int, 1733060000)
        XCTAssertNil(okJSON["code"])
        XCTAssertNil(okJSON["message"])

        let errAck = OutboundVoiceAck.failure(
            id: "cmd-2",
            code: .appNotInForeground,
            message: "Open Airvoice on your phone first",
            ts: 1733060001
        )
        let errData = try JSONEncoder().encode(errAck)
        let errJSON = try XCTUnwrap(JSONSerialization.jsonObject(with: errData) as? [String: Any])

        XCTAssertEqual(errJSON["type"] as? String, "voice_ack")
        XCTAssertEqual(errJSON["id"] as? String, "cmd-2")
        XCTAssertEqual(errJSON["ok"] as? Bool, false)
        XCTAssertEqual(errJSON["code"] as? String, "app_not_in_foreground")
        XCTAssertEqual(errJSON["message"] as? String, "Open Airvoice on your phone first")
        XCTAssertEqual(errJSON["ts"] as? Int, 1733060001)
        XCTAssertNil(errJSON["state"])
    }
    
    func testOutboundTextEncoding() throws {
        let textMsg = OutboundText(id: "msg-123", content: "Hello World\nLine 2", ts: 1700000000)
        let data = try JSONEncoder().encode(textMsg)
        let json = try XCTUnwrap(JSONSerialization.jsonObject(with: data) as? [String: Any])
        
        XCTAssertEqual(json["type"] as? String, "text")
        XCTAssertEqual(json["id"] as? String, "msg-123")
        XCTAssertEqual(json["content"] as? String, "Hello World\nLine 2")
        XCTAssertEqual(json["ts"] as? Int, 1700000000)
    }
    
    func testInboundMessageDecoding() throws {
        let jsonHello = """
        {
            "type": "hello",
            "host": "my-mac",
            "version": "0.1.0"
        }
        """.data(using: .utf8)!
        
        let helloMsg = try JSONDecoder().decode(InboundMessage.self, from: jsonHello)
        XCTAssertEqual(helloMsg.type, "hello")
        XCTAssertEqual(helloMsg.host, "my-mac")
        XCTAssertNil(helloMsg.id)
        
        let jsonAck = """
        {
            "type": "ack",
            "id": "msg-123",
            "ok": true
        }
        """.data(using: .utf8)!
        
        let ackMsg = try JSONDecoder().decode(InboundMessage.self, from: jsonAck)
        XCTAssertEqual(ackMsg.type, "ack")
        XCTAssertEqual(ackMsg.id, "msg-123")
        XCTAssertEqual(ackMsg.ok, true)
        XCTAssertNil(ackMsg.code)
        XCTAssertNil(ackMsg.message)

        let jsonAckErr = """
        {
            "type": "ack",
            "id": "msg-456",
            "ok": false,
            "code": "accessibility_permission",
            "message": "raw fallback"
        }
        """.data(using: .utf8)!

        let ackErr = try JSONDecoder().decode(InboundMessage.self, from: jsonAckErr)
        XCTAssertEqual(ackErr.ok, false)
        XCTAssertEqual(ackErr.code, "accessibility_permission")
        XCTAssertEqual(ackErr.message, "raw fallback")

        let jsonVoice = """
        {
            "type": "voice",
            "id": "550e8400-e29b-41d4-a716-446655440000",
            "action": "toggle",
            "ts": 1733060000
        }
        """.data(using: .utf8)!

        let voiceMsg = try JSONDecoder().decode(InboundMessage.self, from: jsonVoice)
        XCTAssertEqual(voiceMsg.type, "voice")
        XCTAssertEqual(voiceMsg.id, "550e8400-e29b-41d4-a716-446655440000")
        XCTAssertEqual(voiceMsg.action, "toggle")
        XCTAssertEqual(voiceMsg.ts, 1733060000)
    }
}
