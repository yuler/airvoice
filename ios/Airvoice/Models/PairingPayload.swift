import Foundation
import Darwin

enum PairingValidationError: LocalizedError, Equatable {
    case unsupportedVersion(Int)
    case invalidMode
    case emptyToken
    case invalidRelayKey
    case invalidURL
    case unsupportedScheme(String)
    case cleartextRemoteNotAllowed(host: String)

    var errorDescription: String? {
        localizedMessage(.zh)
    }

    func localizedMessage(_ strings: AppStrings) -> String {
        switch self {
        case .unsupportedVersion:
            return strings.errUnsupportedVersion
        case .invalidMode:
            return strings.errInvalidMode
        case .emptyToken:
            return strings.errEmptyToken
        case .invalidRelayKey:
            return strings.errInvalidRelayKey
        case .invalidURL:
            return strings.errInvalidUrl
        case .unsupportedScheme:
            return strings.errUnsupportedScheme
        case .cleartextRemoteNotAllowed:
            return strings.errCleartextRemote
        }
    }
}

struct ValidatedLANChannel: Equatable {
    let url: URL
    let host: String
    let token: String
    let isLocal: Bool
    let isSecure: Bool
}

struct ValidatedRelayChannel: Equatable {
    let url: URL
    let host: String
    let relayKey: String
    let authKey: String?
    let isLocal: Bool
    let isSecure: Bool
    let isOfficial: Bool
}

struct ValidatedPairing: Equatable {
    let payload: PairingPayload
    let lanChannel: ValidatedLANChannel?
    let relayChannel: ValidatedRelayChannel?

    /// Primary URL/host/locality flags (for display and v1 compatibility).
    let url: URL
    let host: String
    let isLocal: Bool
    let isSecure: Bool
    let explicitHostId: String?
    let hostName: String?

    /// Whether the user must explicitly confirm before connecting.
    var needsConfirmation: Bool {
        if let relay = relayChannel {
            return !relay.isOfficial
        }
        return !isLocal
    }

    /// True when confirmation is for a custom self-hosted relay domain.
    var isCustomRelay: Bool {
        if let relay = relayChannel {
            return !relay.isOfficial
        }
        return false
    }

    /// Hostname to display in confirmation alerts.
    var confirmationHost: String {
        relayChannel?.host ?? host
    }
}

struct PairingPayload: Codable, Equatable {
    static let officialRelayHost = "relay-airvoice.yuler.cc"

    let v: Int
    let mode: String?
    let ws: String
    let token: String?
    let key: String?
    let auth: String?
    let lanWs: String?
    let id: String?
    let name: String?

    init(v: Int = 1, ws: String, token: String, id: String? = nil, name: String? = nil) {
        self.v = v
        self.mode = nil
        self.ws = ws
        self.token = token
        self.key = nil
        self.auth = nil
        self.lanWs = nil
        self.id = id
        self.name = name
    }

    init(
        v: Int,
        mode: String?,
        ws: String,
        token: String? = nil,
        key: String? = nil,
        auth: String? = nil,
        lanWs: String? = nil,
        id: String? = nil,
        name: String? = nil
    ) {
        self.v = v
        self.mode = mode
        self.ws = ws
        self.token = token
        self.key = key
        self.auth = auth
        self.lanWs = lanWs
        self.id = id
        self.name = name
    }

    static func decode(from string: String) throws -> PairingPayload {
        let trimmed = string.trimmingCharacters(in: .whitespacesAndNewlines)
        if trimmed.lowercased().hasPrefix("airvoice://") {
            let payload = try decodePairingURI(trimmed)
            _ = try payload.validate()
            return payload
        }

        guard let data = trimmed.data(using: .utf8) else {
            throw DecodingError.dataCorrupted(DecodingError.Context(
                codingPath: [],
                debugDescription: "Failed to convert string to UTF-8 data"
            ))
        }
        let payload = try JSONDecoder().decode(PairingPayload.self, from: data)
        _ = try payload.validate()
        return payload
    }

    private static func decodePairingURI(_ rawURI: String) throws -> PairingPayload {
        guard let components = URLComponents(string: rawURI),
              components.scheme?.lowercased() == "airvoice",
              components.host?.lowercased() == "pair",
              let queryItems = components.queryItems else {
            throw PairingValidationError.invalidURL
        }

        var params: [String: String] = [:]
        for item in queryItems {
            if let value = item.value {
                params[item.name] = value
            }
        }

        guard let vString = params["v"], let version = Int(vString) else {
            throw PairingValidationError.invalidURL
        }
        guard let ws = params["ws"], !ws.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else {
            throw PairingValidationError.invalidURL
        }

        if version == 1 {
            return PairingPayload(
                v: 1,
                ws: ws,
                token: params["token"] ?? "",
                id: params["id"],
                name: params["name"]
            )
        }

        return PairingPayload(
            v: version,
            mode: params["mode"],
            ws: ws,
            token: params["token"],
            key: params["key"],
            auth: params["auth"],
            lanWs: params["lanWs"],
            id: params["id"],
            name: params["name"]
        )
    }

    func validate() throws -> ValidatedPairing {
        switch v {
        case 1:
            return try validateV1()
        case 2:
            return try validateV2()
        default:
            throw PairingValidationError.unsupportedVersion(v)
        }
    }

    private func validateV1() throws -> ValidatedPairing {
        let trimmedToken = (token ?? "").trimmingCharacters(in: .whitespacesAndNewlines)
        guard !trimmedToken.isEmpty else {
            throw PairingValidationError.emptyToken
        }

        let endpoint = try Self.validateWebSocketURL(ws)
        let lan = ValidatedLANChannel(
            url: endpoint.url,
            host: endpoint.host,
            token: trimmedToken,
            isLocal: endpoint.isLocal,
            isSecure: endpoint.isSecure
        )
        let trimmedId = id?.trimmingCharacters(in: .whitespacesAndNewlines)
        let explicitId = (trimmedId?.isEmpty == false) ? trimmedId : nil
        let trimmedName = name?.trimmingCharacters(in: .whitespacesAndNewlines)
        let resolvedName = (trimmedName?.isEmpty == false) ? trimmedName : nil

        return ValidatedPairing(
            payload: self,
            lanChannel: lan,
            relayChannel: nil,
            url: endpoint.url,
            host: endpoint.host,
            isLocal: endpoint.isLocal,
            isSecure: endpoint.isSecure,
            explicitHostId: explicitId,
            hostName: resolvedName
        )
    }

    private func validateV2() throws -> ValidatedPairing {
        let trimmedMode = (mode ?? "").trimmingCharacters(in: .whitespacesAndNewlines)
        guard trimmedMode == "relay" else {
            throw PairingValidationError.invalidMode
        }

        let trimmedKey = (key ?? "").trimmingCharacters(in: .whitespacesAndNewlines)
        guard (try? RelayCrypto.parseKey(trimmedKey)) != nil else {
            throw PairingValidationError.invalidRelayKey
        }

        let relayEndpoint = try Self.validateWebSocketURL(ws)
        let trimmedAuth = auth?.trimmingCharacters(in: .whitespacesAndNewlines)
        let resolvedAuth = (trimmedAuth?.isEmpty == false) ? trimmedAuth : nil
        let isOfficial = relayEndpoint.host.lowercased() == Self.officialRelayHost

        let relay = ValidatedRelayChannel(
            url: relayEndpoint.url,
            host: relayEndpoint.host,
            relayKey: trimmedKey,
            authKey: resolvedAuth,
            isLocal: relayEndpoint.isLocal,
            isSecure: relayEndpoint.isSecure,
            isOfficial: isOfficial
        )

        var lan: ValidatedLANChannel?
        let trimmedLanWs = lanWs?.trimmingCharacters(in: .whitespacesAndNewlines) ?? ""
        let trimmedToken = token?.trimmingCharacters(in: .whitespacesAndNewlines) ?? ""
        if !trimmedLanWs.isEmpty && !trimmedToken.isEmpty {
            let lanEndpoint = try Self.validateWebSocketURL(trimmedLanWs)
            lan = ValidatedLANChannel(
                url: lanEndpoint.url,
                host: lanEndpoint.host,
                token: trimmedToken,
                isLocal: lanEndpoint.isLocal,
                isSecure: lanEndpoint.isSecure
            )
        }

        let trimmedId = id?.trimmingCharacters(in: .whitespacesAndNewlines)
        let explicitId = (trimmedId?.isEmpty == false) ? trimmedId : nil
        let trimmedName = name?.trimmingCharacters(in: .whitespacesAndNewlines)
        let resolvedName = (trimmedName?.isEmpty == false) ? trimmedName : nil

        return ValidatedPairing(
            payload: self,
            lanChannel: lan,
            relayChannel: relay,
            url: relayEndpoint.url,
            host: relayEndpoint.host,
            isLocal: relayEndpoint.isLocal,
            isSecure: relayEndpoint.isSecure,
            explicitHostId: explicitId,
            hostName: resolvedName
        )
    }

    private struct ValidatedEndpoint {
        let url: URL
        let host: String
        let isLocal: Bool
        let isSecure: Bool
    }

    private static func validateWebSocketURL(_ rawWS: String) throws -> ValidatedEndpoint {
        let trimmedWS = rawWS.trimmingCharacters(in: .whitespacesAndNewlines)
        guard let components = URLComponents(string: trimmedWS),
              let rawScheme = components.scheme?.lowercased(),
              !rawScheme.isEmpty else {
            throw PairingValidationError.invalidURL
        }

        guard rawScheme == "ws" || rawScheme == "wss" else {
            throw PairingValidationError.unsupportedScheme(rawScheme)
        }

        guard components.user == nil, components.password == nil else {
            throw PairingValidationError.invalidURL
        }

        guard let host = components.host, !host.isEmpty else {
            throw PairingValidationError.invalidURL
        }

        guard let url = components.url else {
            throw PairingValidationError.invalidURL
        }

        let isLocal = Self.isLocalHost(host)
        let isSecure = (rawScheme == "wss")
        if !isSecure && !isLocal {
            throw PairingValidationError.cleartextRemoteNotAllowed(host: host)
        }

        return ValidatedEndpoint(url: url, host: host, isLocal: isLocal, isSecure: isSecure)
    }

    static func isLocalHost(_ rawHost: String) -> Bool {
        var host = rawHost.trimmingCharacters(in: .whitespacesAndNewlines)
        if host.hasPrefix("[") && host.hasSuffix("]") && host.count >= 2 {
            host = String(host.dropFirst().dropLast())
        }
        if let zoneIndex = host.firstIndex(of: "%") {
            host = String(host[..<zoneIndex])
        }
        host = host.lowercased()
        while host.hasSuffix(".") {
            host.removeLast()
        }
        guard !host.isEmpty else { return false }

        if host == "localhost"
            || host.hasSuffix(".localhost")
            || host.hasSuffix(".local")
            || host.hasSuffix(".lan")
            || host.hasSuffix(".home.arpa") {
            return true
        }

        var ipv4 = in_addr()
        if inet_pton(AF_INET, host, &ipv4) == 1 {
            let addr = UInt32(bigEndian: ipv4.s_addr)
            let b0 = UInt8((addr >> 24) & 0xFF)
            let b1 = UInt8((addr >> 16) & 0xFF)
            let b2 = UInt8((addr >> 8) & 0xFF)
            let b3 = UInt8(addr & 0xFF)
            return isLocalIPv4(b0: b0, b1: b1, b2: b2, b3: b3)
        }

        var ipv6 = in6_addr()
        if inet_pton(AF_INET6, host, &ipv6) == 1 {
            let bytes = withUnsafeBytes(of: &ipv6) { Array($0) }
            guard bytes.count == 16 else { return false }

            // ::1 loopback
            if bytes[0..<15].allSatisfy({ $0 == 0 }) && bytes[15] == 1 {
                return true
            }
            // fc00::/7 unique local addresses (includes Tailscale fd7a:115c:a1e0::/48)
            if (bytes[0] & 0xFE) == 0xFC {
                return true
            }
            // fe80::/10 link-local
            if bytes[0] == 0xFE && (bytes[1] & 0xC0) == 0x80 {
                return true
            }
            // ::ffff:0:0/96 IPv4-mapped IPv6
            if bytes[0..<10].allSatisfy({ $0 == 0 }) && bytes[10] == 0xFF && bytes[11] == 0xFF {
                return isLocalIPv4(b0: bytes[12], b1: bytes[13], b2: bytes[14], b3: bytes[15])
            }
            return false
        }

        return false
    }

    private static func isLocalIPv4(b0: UInt8, b1: UInt8, b2: UInt8, b3: UInt8) -> Bool {
        if b0 == 127 { return true }                            // 127.0.0.0/8 loopback
        if b0 == 10 { return true }                             // 10.0.0.0/8 RFC 1918
        if b0 == 172 && (16...31).contains(b1) { return true }  // 172.16.0.0/12 RFC 1918
        if b0 == 192 && b1 == 168 { return true }               // 192.168.0.0/16 RFC 1918
        if b0 == 169 && b1 == 254 { return true }               // 169.254.0.0/16 link-local
        if b0 == 100 && (64...127).contains(b1) { return true } // 100.64.0.0/10 CGNAT / Tailscale
        return false
    }
}
