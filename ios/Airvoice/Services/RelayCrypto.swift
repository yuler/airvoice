import Foundation
import CryptoKit
import Security

enum RelayDirection: String, Codable, Equatable, Sendable {
    case c2h = "c2h"
    case h2c = "h2c"
}

enum RelayCryptoError: Error, Equatable {
    case invalidKey
    case invalidEnvelope
    case invalidSessionID
    case invalidNonce
    case authFailed
    case replayedSession
    case replayedSequence
    case helloRequired
    case staleHello
    case randomGenerationFailed
}

struct DerivedRelayKeys: Equatable {
    let roomID: String
    let hostAuth: String
    let clientAuth: String
    let keyC2H: Data
    let keyH2C: Data
}

struct RelayEnvelope: Codable, Equatable {
    let type: String
    let v: Int
    let sid: String
    let seq: UInt64
    let iv: String
    let ct: String
}

enum RelayCrypto {
    static let keySize = 32
    static let roomIDSize = 16
    static let authSize = 32
    static let nonceSize = 12
    static let tagSize = 16
    static let sessionIDSize = 8

    static let envelopeType = "e2e"
    static let envelopeVersion = 1

    static let defaultHelloMaxSkewSeconds: Int64 = 300
    static let defaultRetiredSIDLimit = 256

    private static let infoRoomID = Data("airvoice-relay-room-v1".utf8)
    private static let infoHostAuth = Data("airvoice-relay-host-auth-v1".utf8)
    private static let infoClientAuth = Data("airvoice-relay-client-v1".utf8)
    private static let infoKeyC2H = Data("airvoice-e2e-c2h-v1".utf8)
    private static let infoKeyH2C = Data("airvoice-e2e-h2c-v1".utf8)
    private static let zeroSalt = Data(repeating: 0, count: 32)

    // MARK: - Base64URL (Unpadded, Canonical)

    static func base64URLEncode(_ data: Data) -> String {
        data.base64EncodedString()
            .replacingOccurrences(of: "+", with: "-")
            .replacingOccurrences(of: "/", with: "_")
            .replacingOccurrences(of: "=", with: "")
    }

    static func base64URLDecode(_ encoded: String) -> Data? {
        guard !encoded.isEmpty else { return nil }
        for scalar in encoded.unicodeScalars {
            let v = scalar.value
            let isUpper = (65...90).contains(v)
            let isLower = (97...122).contains(v)
            let isDigit = (48...57).contains(v)
            if !(isUpper || isLower || isDigit || v == 45 || v == 95) { // '-' or '_'
                return nil
            }
        }
        var base64 = encoded
            .replacingOccurrences(of: "-", with: "+")
            .replacingOccurrences(of: "_", with: "/")
        let remainder = base64.count % 4
        if remainder == 1 {
            return nil
        } else if remainder == 2 {
            base64.append("==")
        } else if remainder == 3 {
            base64.append("=")
        }
        guard let decoded = Data(base64Encoded: base64) else {
            return nil
        }
        // Enforce canonical unpadded base64url representation.
        guard base64URLEncode(decoded) == encoded else {
            return nil
        }
        return decoded
    }

    // MARK: - Random & Validation

    static func randomBytes(count: Int) throws -> Data {
        var bytes = Data(count: count)
        let status = bytes.withUnsafeMutableBytes { ptr -> Int32 in
            guard let baseAddress = ptr.baseAddress else { return errSecParam }
            return SecRandomCopyBytes(kSecRandomDefault, count, baseAddress)
        }
        guard status == errSecSuccess else {
            throw RelayCryptoError.randomGenerationFailed
        }
        return bytes
    }

    static func newSessionID() throws -> String {
        let raw = try randomBytes(count: sessionIDSize)
        return base64URLEncode(raw)
    }

    static func isValidSessionID(_ sid: String) -> Bool {
        guard let raw = base64URLDecode(sid) else { return false }
        return raw.count == sessionIDSize
    }

    static func parseKey(_ encoded: String) throws -> Data {
        guard let raw = base64URLDecode(encoded), raw.count == keySize else {
            throw RelayCryptoError.invalidKey
        }
        return raw
    }

    // MARK: - HKDF-SHA256 Key Derivation

    static func deriveKeys(from rawKey: Data) throws -> DerivedRelayKeys {
        guard rawKey.count == keySize else {
            throw RelayCryptoError.invalidKey
        }
        let ikm = SymmetricKey(data: rawKey)
        let roomRaw = hkdfExpand(ikm: ikm, info: infoRoomID, byteCount: roomIDSize)
        let hostAuthRaw = hkdfExpand(ikm: ikm, info: infoHostAuth, byteCount: authSize)
        let clientAuthRaw = hkdfExpand(ikm: ikm, info: infoClientAuth, byteCount: authSize)
        let keyC2H = hkdfExpand(ikm: ikm, info: infoKeyC2H, byteCount: keySize)
        let keyH2C = hkdfExpand(ikm: ikm, info: infoKeyH2C, byteCount: keySize)

        return DerivedRelayKeys(
            roomID: base64URLEncode(roomRaw),
            hostAuth: base64URLEncode(hostAuthRaw),
            clientAuth: base64URLEncode(clientAuthRaw),
            keyC2H: keyC2H,
            keyH2C: keyH2C
        )
    }

    static func deriveKeys(fromBase64 encoded: String) throws -> DerivedRelayKeys {
        let raw = try parseKey(encoded)
        return try deriveKeys(from: raw)
    }

    private static func hkdfExpand(ikm: SymmetricKey, info: Data, byteCount: Int) -> Data {
        let derived = HKDF<SHA256>.deriveKey(
            inputKeyMaterial: ikm,
            salt: zeroSalt,
            info: info,
            outputByteCount: byteCount
        )
        return derived.withUnsafeBytes { Data($0) }
    }

    // MARK: - AES-256-GCM Envelope Seal / Open

    static func aad(direction: RelayDirection, roomID: String, sid: String, seq: UInt64) -> Data {
        Data("airvoice-e2e-v1|\(direction.rawValue)|\(roomID)|\(sid)|\(seq)".utf8)
    }

    static func seal(
        key: Data,
        direction: RelayDirection,
        roomID: String,
        sid: String,
        seq: UInt64,
        plaintext: Data
    ) throws -> RelayEnvelope {
        let nonce = try randomBytes(count: nonceSize)
        return try sealWithNonce(
            key: key,
            direction: direction,
            roomID: roomID,
            sid: sid,
            seq: seq,
            nonce: nonce,
            plaintext: plaintext
        )
    }

    static func sealWithNonce(
        key: Data,
        direction: RelayDirection,
        roomID: String,
        sid: String,
        seq: UInt64,
        nonce: Data,
        plaintext: Data
    ) throws -> RelayEnvelope {
        guard key.count == keySize else {
            throw RelayCryptoError.invalidKey
        }
        guard !roomID.isEmpty, seq > 0 else {
            throw RelayCryptoError.invalidEnvelope
        }
        guard isValidSessionID(sid) else {
            throw RelayCryptoError.invalidSessionID
        }
        guard nonce.count == nonceSize else {
            throw RelayCryptoError.invalidNonce
        }

        let gcmNonce: AES.GCM.Nonce
        do {
            gcmNonce = try AES.GCM.Nonce(data: nonce)
        } catch {
            throw RelayCryptoError.invalidNonce
        }

        let aadBytes = aad(direction: direction, roomID: roomID, sid: sid, seq: seq)
        let sealedBox: AES.GCM.SealedBox
        do {
            sealedBox = try AES.GCM.seal(
                plaintext,
                using: SymmetricKey(data: key),
                nonce: gcmNonce,
                authenticating: aadBytes
            )
        } catch {
            throw RelayCryptoError.authFailed
        }

        var combinedCT = Data()
        combinedCT.reserveCapacity(sealedBox.ciphertext.count + sealedBox.tag.count)
        combinedCT.append(sealedBox.ciphertext)
        combinedCT.append(sealedBox.tag)

        return RelayEnvelope(
            type: envelopeType,
            v: envelopeVersion,
            sid: sid,
            seq: seq,
            iv: base64URLEncode(nonce),
            ct: base64URLEncode(combinedCT)
        )
    }

    static func open(
        key: Data,
        direction: RelayDirection,
        roomID: String,
        envelope: RelayEnvelope
    ) throws -> Data {
        guard key.count == keySize else {
            throw RelayCryptoError.invalidKey
        }
        guard envelope.type == envelopeType,
              envelope.v == envelopeVersion,
              !roomID.isEmpty,
              envelope.seq > 0 else {
            throw RelayCryptoError.invalidEnvelope
        }
        guard isValidSessionID(envelope.sid) else {
            throw RelayCryptoError.invalidSessionID
        }
        guard let nonceData = base64URLDecode(envelope.iv), nonceData.count == nonceSize else {
            throw RelayCryptoError.invalidNonce
        }
        guard let ctData = base64URLDecode(envelope.ct) else {
            throw RelayCryptoError.invalidEnvelope
        }
        guard ctData.count >= tagSize else {
            throw RelayCryptoError.authFailed
        }

        let ciphertext = ctData.prefix(ctData.count - tagSize)
        let tag = ctData.suffix(tagSize)
        let aadBytes = aad(direction: direction, roomID: roomID, sid: envelope.sid, seq: envelope.seq)

        do {
            let gcmNonce = try AES.GCM.Nonce(data: nonceData)
            let sealedBox = try AES.GCM.SealedBox(nonce: gcmNonce, ciphertext: ciphertext, tag: tag)
            return try AES.GCM.open(sealedBox, using: SymmetricKey(data: key), authenticating: aadBytes)
        } catch {
            throw RelayCryptoError.authFailed
        }
    }
}

/// Manages monotonically increasing sequence numbers for an outgoing E2E session.
final class RelaySender {
    private let key: Data
    private let direction: RelayDirection
    private let roomID: String
    private var sid: String
    private var seq: UInt64 = 0

    init(key: Data, direction: RelayDirection, roomID: String) throws {
        guard key.count == RelayCrypto.keySize else {
            throw RelayCryptoError.invalidKey
        }
        guard !roomID.isEmpty else {
            throw RelayCryptoError.invalidEnvelope
        }
        self.key = key
        self.direction = direction
        self.roomID = roomID
        self.sid = try RelayCrypto.newSessionID()
    }

    func reset() throws {
        sid = try RelayCrypto.newSessionID()
        seq = 0
    }

    func seal(_ plaintext: Data) throws -> RelayEnvelope {
        seq += 1
        return try RelayCrypto.seal(
            key: key,
            direction: direction,
            roomID: roomID,
            sid: sid,
            seq: seq,
            plaintext: plaintext
        )
    }
}

/// Stateful inbound E2E verifier enforcing AEAD auth, seq==1 hello gating with
/// timestamp freshness, strictly monotonic sequence numbers, and retired-SID rejection.
final class RelaySessionGuard {
    private struct HelloHeader: Decodable {
        let type: String
        let ts: Int64?
    }

    private let key: Data
    private let direction: RelayDirection
    private let roomID: String
    private let maxSkewSeconds: Int64
    private let retiredLimit: Int
    private let now: () -> Date

    private var activeSID: String?
    private var lastSeq: UInt64 = 0
    private var retired: Set<String> = []
    private var retiredOrder: [String] = []

    init(
        key: Data,
        direction: RelayDirection,
        roomID: String,
        maxSkewSeconds: Int64 = RelayCrypto.defaultHelloMaxSkewSeconds,
        retiredLimit: Int = RelayCrypto.defaultRetiredSIDLimit,
        now: @escaping () -> Date = Date.init
    ) throws {
        guard key.count == RelayCrypto.keySize else {
            throw RelayCryptoError.invalidKey
        }
        guard !roomID.isEmpty else {
            throw RelayCryptoError.invalidEnvelope
        }
        self.key = key
        self.direction = direction
        self.roomID = roomID
        self.maxSkewSeconds = maxSkewSeconds > 0 ? maxSkewSeconds : RelayCrypto.defaultHelloMaxSkewSeconds
        self.retiredLimit = retiredLimit > 0 ? retiredLimit : RelayCrypto.defaultRetiredSIDLimit
        self.now = now
    }

    func open(_ envelope: RelayEnvelope) throws -> Data {
        guard envelope.type == RelayCrypto.envelopeType,
              envelope.v == RelayCrypto.envelopeVersion,
              envelope.seq > 0 else {
            throw RelayCryptoError.invalidEnvelope
        }
        guard RelayCrypto.isValidSessionID(envelope.sid) else {
            throw RelayCryptoError.invalidSessionID
        }
        if retired.contains(envelope.sid) {
            throw RelayCryptoError.replayedSession
        }

        if let currentSID = activeSID, envelope.sid == currentSID {
            guard envelope.seq > lastSeq else {
                throw RelayCryptoError.replayedSequence
            }
            let plaintext = try RelayCrypto.open(
                key: key,
                direction: direction,
                roomID: roomID,
                envelope: envelope
            )
            lastSeq = envelope.seq
            return plaintext
        }

        // Brand new session ID: must start with seq == 1 carrying a fresh hello frame.
        guard envelope.seq == 1 else {
            throw RelayCryptoError.helloRequired
        }
        let plaintext = try RelayCrypto.open(
            key: key,
            direction: direction,
            roomID: roomID,
            envelope: envelope
        )

        guard let header = try? JSONDecoder().decode(HelloHeader.self, from: plaintext),
              header.type == "hello" else {
            throw RelayCryptoError.helloRequired
        }
        guard let ts = header.ts, isValidHelloTimestamp(ts) else {
            throw RelayCryptoError.staleHello
        }

        if let previousSID = activeSID {
            retire(previousSID)
        }
        activeSID = envelope.sid
        lastSeq = 1
        return plaintext
    }

    func retireCurrent() {
        if let currentSID = activeSID {
            retire(currentSID)
            activeSID = nil
            lastSeq = 0
        }
    }

    private func isValidHelloTimestamp(_ ts: Int64) -> Bool {
        guard ts > 0 else { return false }
        let nowUnix = Int64(now().timeIntervalSince1970)
        let diff = nowUnix >= ts ? (nowUnix - ts) : (ts - nowUnix)
        return diff <= maxSkewSeconds
    }

    private func retire(_ sid: String) {
        guard !retired.contains(sid) else { return }
        if retiredOrder.count >= retiredLimit {
            let evicted = retiredOrder.removeFirst()
            retired.remove(evicted)
        }
        retired.insert(sid)
        retiredOrder.append(sid)
    }
}
