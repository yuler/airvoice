import Foundation

/// Persisted pairing record for a single host, holding optional LAN and Relay
/// channels and structured cleanly for future multi-pair switching.
struct PairedHost: Equatable {
    struct LANChannel: Equatable {
        let ws: String
        let token: String
    }

    struct RelayChannel: Equatable {
        let ws: String
        let relayKey: String
        let authKey: String?
    }

    let id: String
    var name: String?
    let lan: LANChannel?
    let relay: RelayChannel?
    let allowRemoteLAN: Bool
    let allowCustomRelay: Bool

    var hasLAN: Bool { lan != nil }
    var hasRelay: Bool { relay != nil }

    /// Primary address string for display in Settings.
    var primaryAddress: String? {
        lan?.ws ?? relay?.ws
    }

    /// Reconstructs the corresponding PairingPayload for compatibility and validation.
    var pairingPayload: PairingPayload? {
        if let relay {
            return PairingPayload(
                v: 2,
                mode: "relay",
                ws: relay.ws,
                token: lan?.token,
                key: relay.relayKey,
                auth: relay.authKey,
                lanWs: lan?.ws
            )
        }
        if let lan {
            return PairingPayload(v: 1, ws: lan.ws, token: lan.token)
        }
        return nil
    }

    static func from(
        validated: ValidatedPairing,
        id: String = "default",
        name: String? = nil,
        allowRemote: Bool = false
    ) -> PairedHost {
        let lanChannel = validated.lanChannel.map {
            LANChannel(ws: $0.url.absoluteString, token: $0.token)
        }
        let relayChannel = validated.relayChannel.map {
            RelayChannel(ws: $0.url.absoluteString, relayKey: $0.relayKey, authKey: $0.authKey)
        }
        return PairedHost(
            id: id,
            name: name,
            lan: lanChannel,
            relay: relayChannel,
            allowRemoteLAN: allowRemote,
            allowCustomRelay: allowRemote
        )
    }
}
