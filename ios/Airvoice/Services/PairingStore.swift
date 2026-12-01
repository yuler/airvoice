import Foundation

/// Persists non-secret PairedHost metadata in UserDefaults and secrets (LAN token,
/// relayKey, relayAuthKey) in Keychain via TokenStore, migrating legacy formats.
enum PairingStore {
    static let savedPayloadKey = "savedPairingPayload"
    static let savedMetadataKey = "savedPairingMetadata"

    static let relayKeyAccount = "relayKey"
    static let relayAuthKeyAccount = "relayAuthKey"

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

    static func save(
        _ host: PairedHost,
        to defaults: UserDefaults,
        tokenStore: TokenStore
    ) {
        defaults.removeObject(forKey: savedPayloadKey)
        let meta = SavedMetadata(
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
        if let encoded = try? JSONEncoder().encode(meta) {
            defaults.set(encoded, forKey: savedMetadataKey)
        }

        if let lan = host.lan {
            tokenStore.saveToken(lan.token)
        } else {
            tokenStore.deleteToken()
        }

        if let relay = host.relay {
            tokenStore.saveSecret(relay.relayKey, account: relayKeyAccount)
            if let authKey = relay.authKey, !authKey.isEmpty {
                tokenStore.saveSecret(authKey, account: relayAuthKeyAccount)
            } else {
                tokenStore.deleteSecret(account: relayAuthKeyAccount)
            }
        } else {
            tokenStore.deleteSecret(account: relayKeyAccount)
            tokenStore.deleteSecret(account: relayAuthKeyAccount)
        }
    }

    static func clear(from defaults: UserDefaults, tokenStore: TokenStore) {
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
        if let metaData = defaults.data(forKey: savedMetadataKey),
           let meta = try? JSONDecoder().decode(SavedMetadata.self, from: metaData) {
            defaults.removeObject(forKey: savedPayloadKey)
            return reconstructHost(from: meta, tokenStore: tokenStore)
        }

        // One-way migration from legacy plaintext UserDefaults storage to Keychain.
        guard let legacyData = defaults.data(forKey: savedPayloadKey) else {
            return nil
        }
        defaults.removeObject(forKey: savedPayloadKey)

        guard let legacy = try? JSONDecoder().decode(PairingPayload.self, from: legacyData),
              let validated = try? legacy.validate(),
              !validated.needsConfirmation else {
            return nil
        }

        let host = PairedHost.from(validated: validated, allowRemote: false)
        save(host, to: defaults, tokenStore: tokenStore)
        return host
    }

    private static func reconstructHost(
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
            // Legacy v1 SavedPairingMetadata format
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

        let host = PairedHost(
            id: meta.id ?? "default",
            name: meta.name,
            lan: lanChannel,
            relay: relayChannel,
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
