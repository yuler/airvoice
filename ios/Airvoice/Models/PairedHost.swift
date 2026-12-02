import Foundation

/// Persisted pairing record for a single host, holding optional LAN and Relay
/// channels and structured cleanly for multi-pair switching.
struct PairedHost: Equatable, Identifiable {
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
    var hasAnyChannel: Bool { lan != nil || relay != nil }

    /// Primary address string for display in Settings.
    var primaryAddress: String? {
        lan?.ws ?? relay?.ws
    }

    var displayName: String {
        if let trimmed = name?.trimmingCharacters(in: .whitespacesAndNewlines), !trimmed.isEmpty {
            return trimmed
        }
        if let lanWs = lan?.ws, let host = URLComponents(string: lanWs)?.host, !host.isEmpty {
            return host
        }
        if let relayWs = relay?.ws, let host = URLComponents(string: relayWs)?.host, !host.isEmpty {
            return host
        }
        return id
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
        id: String? = nil,
        name: String? = nil,
        allowRemote: Bool = false
    ) -> PairedHost {
        let lanChannel = validated.lanChannel.map {
            LANChannel(ws: $0.url.absoluteString, token: $0.token)
        }
        let relayChannel = validated.relayChannel.map {
            RelayChannel(ws: $0.url.absoluteString, relayKey: $0.relayKey, authKey: $0.authKey)
        }
        let resolvedId = id ?? validated.explicitHostId ?? UUID().uuidString
        let resolvedName = name ?? validated.hostName
        return PairedHost(
            id: resolvedId,
            name: resolvedName,
            lan: lanChannel,
            relay: relayChannel,
            allowRemoteLAN: allowRemote,
            allowCustomRelay: allowRemote
        )
    }
}

struct PairedHostRegistry: Equatable {
    var hosts: [PairedHost]
    var activeHostId: String?

    init(hosts: [PairedHost] = [], activeHostId: String? = nil) {
        self.hosts = hosts
        self.activeHostId = activeHostId
    }

    var activeHost: PairedHost? {
        guard let activeHostId else { return nil }
        return hosts.first { $0.id == activeHostId }
    }

    func upserting(_ incoming: PairedHost, hasExplicitId: Bool) -> PairedHostRegistry {
        if let existingIdx = findMatchingIndex(for: incoming, hasExplicitId: hasExplicitId) {
            let existing = hosts[existingIdx]
            let existingName = existing.name?.trimmingCharacters(in: .whitespacesAndNewlines)
            let incomingName = incoming.name?.trimmingCharacters(in: .whitespacesAndNewlines)
            let resolvedName = (existingName?.isEmpty == false) ? existingName : (incomingName?.isEmpty == false ? incomingName : nil)
            let merged = PairedHost(
                id: hasExplicitId ? incoming.id : existing.id,
                name: resolvedName,
                lan: incoming.lan,
                relay: incoming.relay,
                allowRemoteLAN: incoming.allowRemoteLAN,
                allowCustomRelay: incoming.allowCustomRelay
            )
            var updated = hosts
            updated[existingIdx] = merged
            return PairedHostRegistry(hosts: updated, activeHostId: merged.id)
        }
        return PairedHostRegistry(hosts: hosts + [incoming], activeHostId: incoming.id)
    }

    func selecting(hostId: String) -> PairedHostRegistry {
        guard hosts.contains(where: { $0.id == hostId }) else { return self }
        return PairedHostRegistry(hosts: hosts, activeHostId: hostId)
    }

    func renaming(hostId: String, to newName: String) -> PairedHostRegistry {
        let trimmed = newName.trimmingCharacters(in: .whitespacesAndNewlines)
        let resolved: String? = trimmed.isEmpty ? nil : trimmed
        let updated = hosts.map { host -> PairedHost in
            guard host.id == hostId else { return host }
            var copy = host
            copy.name = resolved
            return copy
        }
        return PairedHostRegistry(hosts: updated, activeHostId: activeHostId)
    }

    func fillingNameIfMissing(hostId: String, discoveredName: String) -> PairedHostRegistry {
        let trimmed = discoveredName.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !trimmed.isEmpty,
              let target = hosts.first(where: { $0.id == hostId }),
              target.name?.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty ?? true else {
            return self
        }
        return renaming(hostId: hostId, to: trimmed)
    }

    func removing(hostId: String) -> PairedHostRegistry {
        let updated = hosts.filter { $0.id != hostId }
        let nextActive = (activeHostId == hostId) ? nil : activeHostId
        return PairedHostRegistry(hosts: updated, activeHostId: nextActive)
    }

    private func findMatchingIndex(for incoming: PairedHost, hasExplicitId: Bool) -> Int? {
        if hasExplicitId, let idx = hosts.firstIndex(where: { $0.id == incoming.id }) {
            return idx
        }
        if let relayKey = incoming.relay?.relayKey, !relayKey.isEmpty,
           let idx = hosts.firstIndex(where: { $0.relay?.relayKey == relayKey }) {
            return idx
        }
        if let lanWs = incoming.lan?.ws, !lanWs.isEmpty,
           let idx = hosts.firstIndex(where: { $0.lan?.ws == lanWs }) {
            return idx
        }
        return nil
    }
}
