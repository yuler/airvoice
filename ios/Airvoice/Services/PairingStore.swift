import Foundation

/// Persists non-secret PairedHost metadata in UserDefaults and secrets (LAN token,
/// relayKey, relayAuthKey) in Keychain via TokenStore, migrating legacy formats.
enum PairingStore {
    static let savedPayloadKey = "savedPairingPayload"
    static let savedMetadataKey = "savedPairingMetadata"
    static let savedHostsRegistryKey = "savedPairedHostsV2"

    static let relayKeyAccount = "relayKey"
    static let relayAuthKeyAccount = "relayAuthKey"

    static func lanTokenAccount(for hostId: String) -> String { "lanToken.\(hostId)" }
    static func relayKeyAccount(for hostId: String) -> String { "relayKey.\(hostId)" }
    static func relayAuthKeyAccount(for hostId: String) -> String { "relayAuthKey.\(hostId)" }

    private struct SavedRegistryMetadata: Codable, Equatable {
        let hosts: [SavedMetadata]
        let activeHostId: String?
    }

    private struct SavedMetadata: Codable, Equatable {
        // v2+ fields
        let id: String?
        let name: String?
        let lanWs: String?
        let relayWs: String?
        let allowRemoteLAN: Bool?
        let allowCustomRelay: Bool?

        // Legacy v1 fields (kept for smooth migration)
        let v: Int?
        let ws: String?
        let allowRemote: Bool?
    }

    static func saveRegistry(
        _ registry: PairedHostRegistry,
        to defaults: UserDefaults,
        tokenStore: TokenStore
    ) {
        defaults.removeObject(forKey: savedPayloadKey)
        defaults.removeObject(forKey: savedMetadataKey)

        let validHosts = registry.hosts.filter { $0.hasAnyChannel }
        let activeId = registry.activeHostId.flatMap { id in
            validHosts.contains(where: { $0.id == id }) ? id : nil
        }

        let metas = validHosts.map { host -> SavedMetadata in
            saveSecrets(for: host, tokenStore: tokenStore)
            return SavedMetadata(
                id: host.id,
                name: host.name,
                lanWs: host.lan?.ws,
                relayWs: host.relay?.ws,
                allowRemoteLAN: host.allowRemoteLAN,
                allowCustomRelay: host.allowCustomRelay,
                v: host.relay != nil ? 2 : 1,
                ws: host.relay?.ws ?? host.lan?.ws,
                allowRemote: host.allowRemoteLAN || host.allowCustomRelay
            )
        }

        let saved = SavedRegistryMetadata(hosts: metas, activeHostId: activeId)
        if let encoded = try? JSONEncoder().encode(saved) {
            defaults.set(encoded, forKey: savedHostsRegistryKey)
        }
    }

    static func deleteSecrets(forHostId hostId: String, tokenStore: TokenStore) {
        tokenStore.deleteSecret(account: lanTokenAccount(for: hostId))
        tokenStore.deleteSecret(account: relayKeyAccount(for: hostId))
        tokenStore.deleteSecret(account: relayAuthKeyAccount(for: hostId))
    }

    static func loadRegistryAndMigrate(
        from defaults: UserDefaults,
        tokenStore: TokenStore
    ) -> PairedHostRegistry {
        if let regData = defaults.data(forKey: savedHostsRegistryKey),
           let saved = try? JSONDecoder().decode(SavedRegistryMetadata.self, from: regData) {
            defaults.removeObject(forKey: savedPayloadKey)
            let hosts = saved.hosts.compactMap { reconstructScopedHost(from: $0, tokenStore: tokenStore) }
            let activeId = saved.activeHostId.flatMap { id in
                hosts.contains(where: { $0.id == id }) ? id : nil
            }
            return PairedHostRegistry(hosts: hosts, activeHostId: activeId)
        }

        // Migrate legacy single-host storage into multi-host registry.
        if let legacyHost = loadLegacySingleHost(from: defaults, tokenStore: tokenStore) {
            let registry = PairedHostRegistry(hosts: [legacyHost], activeHostId: legacyHost.id)
            saveRegistry(registry, to: defaults, tokenStore: tokenStore)
            tokenStore.deleteToken()
            tokenStore.deleteSecret(account: relayKeyAccount)
            tokenStore.deleteSecret(account: relayAuthKeyAccount)
            return registry
        }

        return PairedHostRegistry()
    }

    static func save(
        _ host: PairedHost,
        to defaults: UserDefaults,
        tokenStore: TokenStore
    ) {
        saveRegistry(PairedHostRegistry(hosts: [host], activeHostId: host.id), to: defaults, tokenStore: tokenStore)
    }

    static func clear(from defaults: UserDefaults, tokenStore: TokenStore) {
        if let regData = defaults.data(forKey: savedHostsRegistryKey),
           let saved = try? JSONDecoder().decode(SavedRegistryMetadata.self, from: regData) {
            for meta in saved.hosts {
                if let hostId = meta.id {
                    deleteSecrets(forHostId: hostId, tokenStore: tokenStore)
                }
            }
        }
        defaults.removeObject(forKey: savedHostsRegistryKey)
        defaults.removeObject(forKey: savedMetadataKey)
        defaults.removeObject(forKey: savedPayloadKey)
        tokenStore.deleteToken()
        tokenStore.deleteSecret(account: relayKeyAccount)
        tokenStore.deleteSecret(account: relayAuthKeyAccount)
    }

    static func loadAndMigrate(
        from defaults: UserDefaults,
        tokenStore: TokenStore
    ) -> PairedHost? {
        loadRegistryAndMigrate(from: defaults, tokenStore: tokenStore).activeHost
    }

    private static func saveSecrets(for host: PairedHost, tokenStore: TokenStore) {
        if let lan = host.lan {
            tokenStore.saveSecret(lan.token, account: lanTokenAccount(for: host.id))
        } else {
            tokenStore.deleteSecret(account: lanTokenAccount(for: host.id))
        }

        if let relay = host.relay {
            tokenStore.saveSecret(relay.relayKey, account: relayKeyAccount(for: host.id))
            if let authKey = relay.authKey, !authKey.isEmpty {
                tokenStore.saveSecret(authKey, account: relayAuthKeyAccount(for: host.id))
            } else {
                tokenStore.deleteSecret(account: relayAuthKeyAccount(for: host.id))
            }
        } else {
            tokenStore.deleteSecret(account: relayKeyAccount(for: host.id))
            tokenStore.deleteSecret(account: relayAuthKeyAccount(for: host.id))
        }
    }

    private static func loadLegacySingleHost(
        from defaults: UserDefaults,
        tokenStore: TokenStore
    ) -> PairedHost? {
        if let metaData = defaults.data(forKey: savedMetadataKey),
           let meta = try? JSONDecoder().decode(SavedMetadata.self, from: metaData) {
            defaults.removeObject(forKey: savedPayloadKey)
            return reconstructLegacyHost(from: meta, tokenStore: tokenStore)
        }

        guard let legacyData = defaults.data(forKey: savedPayloadKey) else {
            return nil
        }
        defaults.removeObject(forKey: savedPayloadKey)

        guard let legacy = try? JSONDecoder().decode(PairingPayload.self, from: legacyData),
              let validated = try? legacy.validate(),
              !validated.needsConfirmation else {
            return nil
        }

        return PairedHost.from(validated: validated, allowRemote: false)
    }

    private static func reconstructScopedHost(
        from meta: SavedMetadata,
        tokenStore: TokenStore
    ) -> PairedHost? {
        let hostId = meta.id ?? UUID().uuidString
        let allowRemoteLAN = meta.allowRemoteLAN ?? meta.allowRemote ?? false
        let allowCustomRelay = meta.allowCustomRelay ?? meta.allowRemote ?? false

        var lanChannel: PairedHost.LANChannel?
        if let lanWs = meta.lanWs, !lanWs.isEmpty,
           let token = tokenStore.loadSecret(account: lanTokenAccount(for: hostId)), !token.isEmpty {
            lanChannel = PairedHost.LANChannel(ws: lanWs, token: token)
        }

        var relayChannel: PairedHost.RelayChannel?
        if let relayWs = meta.relayWs, !relayWs.isEmpty,
           let relayKey = tokenStore.loadSecret(account: relayKeyAccount(for: hostId)), !relayKey.isEmpty {
            let authKey = tokenStore.loadSecret(account: relayAuthKeyAccount(for: hostId))
            relayChannel = PairedHost.RelayChannel(
                ws: relayWs,
                relayKey: relayKey,
                authKey: (authKey?.isEmpty == false) ? authKey : nil
            )
        }

        return validateReconstructedHost(
            id: hostId,
            name: meta.name,
            lan: lanChannel,
            relay: relayChannel,
            allowRemoteLAN: allowRemoteLAN,
            allowCustomRelay: allowCustomRelay
        )
    }

    private static func reconstructLegacyHost(
        from meta: SavedMetadata,
        tokenStore: TokenStore
    ) -> PairedHost? {
        let allowRemoteLAN = meta.allowRemoteLAN ?? meta.allowRemote ?? false
        let allowCustomRelay = meta.allowCustomRelay ?? meta.allowRemote ?? false

        var lanChannel: PairedHost.LANChannel?
        if let lanWs = meta.lanWs, !lanWs.isEmpty, let token = tokenStore.loadToken(), !token.isEmpty {
            lanChannel = PairedHost.LANChannel(ws: lanWs, token: token)
        } else if meta.lanWs == nil, meta.relayWs == nil,
                  let legacyWs = meta.ws, !legacyWs.isEmpty,
                  let token = tokenStore.loadToken(), !token.isEmpty {
            lanChannel = PairedHost.LANChannel(ws: legacyWs, token: token)
        }

        var relayChannel: PairedHost.RelayChannel?
        if let relayWs = meta.relayWs, !relayWs.isEmpty,
           let relayKey = tokenStore.loadSecret(account: relayKeyAccount), !relayKey.isEmpty {
            let authKey = tokenStore.loadSecret(account: relayAuthKeyAccount)
            relayChannel = PairedHost.RelayChannel(
                ws: relayWs,
                relayKey: relayKey,
                authKey: (authKey?.isEmpty == false) ? authKey : nil
            )
        }

        return validateReconstructedHost(
            id: meta.id ?? "default",
            name: meta.name,
            lan: lanChannel,
            relay: relayChannel,
            allowRemoteLAN: allowRemoteLAN,
            allowCustomRelay: allowCustomRelay
        )
    }

    private static func validateReconstructedHost(
        id: String,
        name: String?,
        lan: PairedHost.LANChannel?,
        relay: PairedHost.RelayChannel?,
        allowRemoteLAN: Bool,
        allowCustomRelay: Bool
    ) -> PairedHost? {
        let host = PairedHost(
            id: id,
            name: name,
            lan: lan,
            relay: relay,
            allowRemoteLAN: allowRemoteLAN,
            allowCustomRelay: allowCustomRelay
        )

        guard let payload = host.pairingPayload,
              let validated = try? payload.validate() else {
            return nil
        }

        if let relay = validated.relayChannel {
            if !relay.isOfficial && !allowCustomRelay {
                return nil
            }
        } else if let lan = validated.lanChannel {
            if !lan.isLocal && !allowRemoteLAN {
                return nil
            }
        } else {
            return nil
        }

        return host
    }
}
