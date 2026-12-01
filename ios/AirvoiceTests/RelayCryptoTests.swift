import XCTest
@testable import Airvoice

final class RelayCryptoTests: XCTestCase {
    // Vectors copied verbatim from cli/e2e/testdata/vectors.json
    private let vectorRelayKey = "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA"
    private let expectedRoomID = "tvE6WUq2rNOJtjrfZ8B5WA"
    private let expectedHostAuth = "emjuHqMkH1xwo7fRGzrJrhedyNd9EWYIpw7gGcP9m1E"
    private let expectedClientAuth = "fOltZYyocuRBE6PJIfnKOMLhA5XFMIrjIDVIOFkuUJ4"
    private let expectedKeyC2H = "6A1F35DKLAU1bUimH85-mPYzNSjH2TN52XemjMhzeBk"
    private let expectedKeyH2C = "p19kK3FEG1AoUbOBgDNioMRS2KPhIeUCgb2yi8rEeDU"

    private struct FrameVector {
        let name: String
        let direction: RelayDirection
        let sid: String
        let seq: UInt64
        let iv: String
        let aad: String
        let plaintext: String
        let ct: String
    }

    private var frameVectors: [FrameVector] {
        [
            FrameVector(
                name: "c2h_hello",
                direction: .c2h,
                sid: "EBESExQVFhc",
                seq: 1,
                iv: "AQIDBAUGBwgJCgsM",
                aad: "airvoice-e2e-v1|c2h|tvE6WUq2rNOJtjrfZ8B5WA|EBESExQVFhc|1",
                plaintext: #"{"type":"hello","device":"iPhone 16","app":"airvoice-ios","ts":1700000000}"#,
                ct: "CW2qPeumogvWR9yyejrdInacRKz8eL2onY13yndlJr1O9DOcm5Ca6_l_Pji_X1BfCZ-yOAHHvifDRDwdmPbMopTfpI3qXDwyuLO0E_-EvByzPBxbmiBcI4z_"
            ),
            FrameVector(
                name: "h2c_hello",
                direction: .h2c,
                sid: "ICEiIyQlJic",
                seq: 1,
                iv: "ERITFBUWFxgZGhsc",
                aad: "airvoice-e2e-v1|h2c|tvE6WUq2rNOJtjrfZ8B5WA|ICEiIyQlJic|1",
                plaintext: #"{"type":"hello","host":"dev-mac","version":"0.5.0","ts":1700000001}"#,
                ct: "57XOmX1E5iRLOmd4QpW3DbLEMUqCa7DD5Ue7LtToMTS4Z8Fm5uip0uUPBlDaVtTKB7NX-l7yntNrczZ8QfZG10AuAl7moL26wI1EJ4BV0CDATZM"
            ),
            FrameVector(
                name: "c2h_text_unicode",
                direction: .c2h,
                sid: "EBESExQVFhc",
                seq: 2,
                iv: "ISIjJCUmJygpKiss",
                aad: "airvoice-e2e-v1|c2h|tvE6WUq2rNOJtjrfZ8B5WA|EBESExQVFhc|2",
                plaintext: #"{"type":"text","id":"msg-1","content":"你好 Airvoice 🎙️"}"#,
                ct: "KGIl7GseOjxywCa_VfCYabZ_s9DNYxjd3e9Nd24Ruqz9UDVz_pAfYRDU7tXg0N9uHslIiV3HRDqluqkT57h-1S_SNpQJhia3stLlNhhEK0Y"
            ),
            FrameVector(
                name: "h2c_ack",
                direction: .h2c,
                sid: "ICEiIyQlJic",
                seq: 2,
                iv: "MTIzNDU2Nzg5Ojs8",
                aad: "airvoice-e2e-v1|h2c|tvE6WUq2rNOJtjrfZ8B5WA|ICEiIyQlJic|2",
                plaintext: #"{"type":"ack","id":"msg-1","ok":true}"#,
                ct: "-wUlsNZ_fnNxOX_CChJSZQuiEd3e-eVL7bWXJFJQNgPbiui5qMpk1O_dn9J84NPAsfiNgA4"
            ),
        ]
    }

    func testHKDFKeyDerivationMatchesGoVectors() throws {
        let derived = try RelayCrypto.deriveKeys(fromBase64: vectorRelayKey)
        XCTAssertEqual(derived.roomID, expectedRoomID)
        XCTAssertEqual(derived.hostAuth, expectedHostAuth)
        XCTAssertEqual(derived.clientAuth, expectedClientAuth)
        XCTAssertEqual(RelayCrypto.base64URLEncode(derived.keyC2H), expectedKeyC2H)
        XCTAssertEqual(RelayCrypto.base64URLEncode(derived.keyH2C), expectedKeyH2C)
    }

    func testAllFrameVectorsSealAndOpenByteForByte() throws {
        let derived = try RelayCrypto.deriveKeys(fromBase64: vectorRelayKey)

        for vector in frameVectors {
            let key = (vector.direction == .c2h) ? derived.keyC2H : derived.keyH2C
            let aadData = RelayCrypto.aad(
                direction: vector.direction,
                roomID: derived.roomID,
                sid: vector.sid,
                seq: vector.seq
            )
            XCTAssertEqual(String(data: aadData, encoding: .utf8), vector.aad, "AAD mismatch for \(vector.name)")

            let nonce = try XCTUnwrap(RelayCrypto.base64URLDecode(vector.iv))
            let plaintext = Data(vector.plaintext.utf8)

            let sealed = try RelayCrypto.sealWithNonce(
                key: key,
                direction: vector.direction,
                roomID: derived.roomID,
                sid: vector.sid,
                seq: vector.seq,
                nonce: nonce,
                plaintext: plaintext
            )
            XCTAssertEqual(sealed.type, "e2e", vector.name)
            XCTAssertEqual(sealed.v, 1, vector.name)
            XCTAssertEqual(sealed.sid, vector.sid, vector.name)
            XCTAssertEqual(sealed.seq, vector.seq, vector.name)
            XCTAssertEqual(sealed.iv, vector.iv, vector.name)
            XCTAssertEqual(sealed.ct, vector.ct, "Ciphertext mismatch for \(vector.name)")

            let opened = try RelayCrypto.open(
                key: key,
                direction: vector.direction,
                roomID: derived.roomID,
                envelope: sealed
            )
            XCTAssertEqual(String(data: opened, encoding: .utf8), vector.plaintext, "Plaintext mismatch for \(vector.name)")
        }
    }

    func testOpenRejectsTamperedTagWrongDirectionAndWrongRoom() throws {
        let derived = try RelayCrypto.deriveKeys(fromBase64: vectorRelayKey)
        let vector = frameVectors[0]
        var ctBytes = try XCTUnwrap(RelayCrypto.base64URLDecode(vector.ct))
        ctBytes[ctBytes.count - 1] ^= 0x01

        let badTagEnv = RelayEnvelope(
            type: "e2e",
            v: 1,
            sid: vector.sid,
            seq: vector.seq,
            iv: vector.iv,
            ct: RelayCrypto.base64URLEncode(ctBytes)
        )
        XCTAssertThrowsError(
            try RelayCrypto.open(key: derived.keyC2H, direction: .c2h, roomID: derived.roomID, envelope: badTagEnv)
        ) { error in
            XCTAssertEqual(error as? RelayCryptoError, .authFailed)
        }

        let validEnv = RelayEnvelope(
            type: "e2e",
            v: 1,
            sid: vector.sid,
            seq: vector.seq,
            iv: vector.iv,
            ct: vector.ct
        )
        XCTAssertThrowsError(
            try RelayCrypto.open(key: derived.keyC2H, direction: .h2c, roomID: derived.roomID, envelope: validEnv)
        ) { error in
            XCTAssertEqual(error as? RelayCryptoError, .authFailed)
        }
        XCTAssertThrowsError(
            try RelayCrypto.open(key: derived.keyC2H, direction: .c2h, roomID: "wrong-room", envelope: validEnv)
        ) { error in
            XCTAssertEqual(error as? RelayCryptoError, .authFailed)
        }
    }

    func testSessionGuardAcceptsValidHelloThenFollowupAndRejectsReplay() throws {
        let derived = try RelayCrypto.deriveKeys(fromBase64: vectorRelayKey)
        let fixedNow = Date(timeIntervalSince1970: 1_700_000_010)
        let guardObj = try RelaySessionGuard(
            key: derived.keyC2H,
            direction: .c2h,
            roomID: derived.roomID,
            now: { fixedNow }
        )

        let helloVec = frameVectors[0]
        let textVec = frameVectors[2]
        let helloEnv = RelayEnvelope(type: "e2e", v: 1, sid: helloVec.sid, seq: helloVec.seq, iv: helloVec.iv, ct: helloVec.ct)
        let textEnv = RelayEnvelope(type: "e2e", v: 1, sid: textVec.sid, seq: textVec.seq, iv: textVec.iv, ct: textVec.ct)

        let openedHello = try guardObj.open(helloEnv)
        XCTAssertEqual(String(data: openedHello, encoding: .utf8), helloVec.plaintext)

        let openedText = try guardObj.open(textEnv)
        XCTAssertEqual(String(data: openedText, encoding: .utf8), textVec.plaintext)

        // Replay of seq == 2 must fail.
        XCTAssertThrowsError(try guardObj.open(textEnv)) { error in
            XCTAssertEqual(error as? RelayCryptoError, .replayedSequence)
        }

        // Retiring the session prevents replaying its SID.
        guardObj.retireCurrent()
        XCTAssertThrowsError(try guardObj.open(helloEnv)) { error in
            XCTAssertEqual(error as? RelayCryptoError, .replayedSession)
        }
    }

    func testSessionGuardRejectsUnauthenticatedTextAndStaleHello() throws {
        let derived = try RelayCrypto.deriveKeys(fromBase64: vectorRelayKey)
        let fixedNow = Date(timeIntervalSince1970: 1_700_000_000)
        let guardObj = try RelaySessionGuard(
            key: derived.keyC2H,
            direction: .c2h,
            roomID: derived.roomID,
            now: { fixedNow }
        )

        let sid = try RelayCrypto.newSessionID()
        // A text frame at seq == 1 for a new SID must be rejected with helloRequired.
        let textAtSeq1 = try RelayCrypto.seal(
            key: derived.keyC2H,
            direction: .c2h,
            roomID: derived.roomID,
            sid: sid,
            seq: 1,
            plaintext: Data(#"{"type":"text","id":"1","content":"sneaky"}"#.utf8)
        )
        XCTAssertThrowsError(try guardObj.open(textAtSeq1)) { error in
            XCTAssertEqual(error as? RelayCryptoError, .helloRequired)
        }

        // A text frame at seq == 2 for an unauthenticated SID must be rejected with helloRequired.
        let textAtSeq2 = try RelayCrypto.seal(
            key: derived.keyC2H,
            direction: .c2h,
            roomID: derived.roomID,
            sid: sid,
            seq: 2,
            plaintext: Data(#"{"type":"text","id":"2","content":"sneaky"}"#.utf8)
        )
        XCTAssertThrowsError(try guardObj.open(textAtSeq2)) { error in
            XCTAssertEqual(error as? RelayCryptoError, .helloRequired)
        }

        // A hello frame with ts outside ±5 minutes must be rejected with staleHello.
        let staleTS = Int64(fixedNow.timeIntervalSince1970) - 301
        let staleHello = try RelayCrypto.seal(
            key: derived.keyC2H,
            direction: .c2h,
            roomID: derived.roomID,
            sid: sid,
            seq: 1,
            plaintext: Data("{\"type\":\"hello\",\"device\":\"iPhone\",\"app\":\"1.0\",\"ts\":\(staleTS)}".utf8)
        )
        XCTAssertThrowsError(try guardObj.open(staleHello)) { error in
            XCTAssertEqual(error as? RelayCryptoError, .staleHello)
        }
    }

    func testSenderIncrementsSeqAndResetsSID() throws {
        let derived = try RelayCrypto.deriveKeys(fromBase64: vectorRelayKey)
        let sender = try RelaySender(key: derived.keyC2H, direction: .c2h, roomID: derived.roomID)

        let env1 = try sender.seal(Data(#"{"type":"hello","ts":1700000000}"#.utf8))
        let env2 = try sender.seal(Data(#"{"type":"text","id":"1","content":"hi"}"#.utf8))
        XCTAssertEqual(env1.seq, 1)
        XCTAssertEqual(env2.seq, 2)
        XCTAssertEqual(env1.sid, env2.sid)

        try sender.reset()
        let env3 = try sender.seal(Data(#"{"type":"hello","ts":1700000005}"#.utf8))
        XCTAssertEqual(env3.seq, 1)
        XCTAssertNotEqual(env3.sid, env1.sid)
    }
}
