import XCTest
@testable import Airvoice

private final class RelayInMemoryTokenStore: TokenStore {
    var storedToken: String?
    var secrets: [String: String] = [:]

    func loadToken() -> String? { storedToken }

    @discardableResult
    func saveToken(_ token: String) -> Bool {
        storedToken = token
        return true
    }

    func deleteToken() { storedToken = nil }

    func loadSecret(account: String) -> String? { secrets[account] }

    @discardableResult
    func saveSecret(_ value: String, account: String) -> Bool {
        secrets[account] = value
        return true
    }

    func deleteSecret(account: String) { secrets.removeValue(forKey: account) }
}

@MainActor
final class RelayConnectionTests: XCTestCase {
    private var suiteName: String!
    private var defaults: UserDefaults!
    private var tokenStore: RelayInMemoryTokenStore!

    override func setUp() {
        super.setUp()
        suiteName = "cc.yuler.airvoice.relay.tests.\(UUID().uuidString)"
        defaults = UserDefaults(suiteName: suiteName)!
        defaults.removePersistentDomain(forName: suiteName)
        tokenStore = RelayInMemoryTokenStore()
    }

    override func tearDown() {
        defaults.removePersistentDomain(forName: suiteName)
        defaults = nil
        suiteName = nil
        tokenStore = nil
        super.tearDown()
    }

    func testHybridPairedHostPersistsSecretsInTokenStoreOnly() throws {
        let key = "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA"
        let hybrid = PairingPayload(
            v: 2,
            mode: "relay",
            ws: "wss://relay-airvoice.yuler.cc/ws",
            token: "lan-secret-token",
            key: key,
            auth: "relay-secret-auth",
            lanWs: "ws://192.168.1.5:7654/ws"
        )
        let manager1 = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore, startWiFiMonitor: false)
        manager1.connectHandlerForTesting = { _ in }
        manager1.connect(payload: hybrid)

        XCTAssertEqual(manager1.pairedHost?.lan?.ws, "ws://192.168.1.5:7654/ws")
        XCTAssertEqual(manager1.pairedHost?.relay?.ws, "wss://relay-airvoice.yuler.cc/ws")
        let hostId = try XCTUnwrap(manager1.activeHostId)
        XCTAssertEqual(tokenStore.secrets[PairingStore.lanTokenAccount(for: hostId)], "lan-secret-token")
        XCTAssertEqual(tokenStore.secrets[PairingStore.relayKeyAccount(for: hostId)], key)
        XCTAssertEqual(tokenStore.secrets[PairingStore.relayAuthKeyAccount(for: hostId)], "relay-secret-auth")

        if let regData = defaults.data(forKey: PairingStore.savedHostsRegistryKey),
           let regString = String(data: regData, encoding: .utf8) {
            XCTAssertFalse(regString.contains("lan-secret-token"))
            XCTAssertFalse(regString.contains(key))
            XCTAssertFalse(regString.contains("relay-secret-auth"))
        } else {
            XCTFail("Expected paired host registry metadata in UserDefaults")
        }

        let manager2 = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore, startWiFiMonitor: false)
        XCTAssertEqual(manager2.pairedHost?.lan?.token, "lan-secret-token")
        XCTAssertEqual(manager2.pairedHost?.relay?.relayKey, key)
        XCTAssertEqual(manager2.pairedHost?.relay?.authKey, "relay-secret-auth")
    }

    func testMultiHostSwitchRenameRemoveAndUpgradeToRelay() throws {
        let key = "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA"
        let manager = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore, startWiFiMonitor: false)
        manager.connectHandlerForTesting = { _ in }

        let pc1Lan = PairingPayload(v: 1, ws: "ws://192.168.1.10:7654/ws", token: "tok-1", id: "pc-1", name: "Work Mac")
        let pc2Lan = PairingPayload(v: 1, ws: "ws://192.168.1.20:7654/ws", token: "tok-2", id: "pc-2", name: "Home PC")

        manager.connect(payload: pc1Lan)
        manager.connect(payload: pc2Lan)

        XCTAssertEqual(manager.pairedHosts.count, 2)
        XCTAssertEqual(manager.activeHostId, "pc-2")
        XCTAssertEqual(manager.pairedHost?.displayName, "Home PC")

        // Switch back to pc-1 and rename it.
        manager.switchHost(id: "pc-1")
        XCTAssertEqual(manager.activeHostId, "pc-1")
        manager.renameHost(id: "pc-1", to: "Studio Mac")
        XCTAssertEqual(manager.pairedHost?.displayName, "Studio Mac")

        // Upgrade pc-1 with Relay while preserving its custom name.
        let pc1Hybrid = PairingPayload(
            v: 2,
            mode: "relay",
            ws: "wss://relay-airvoice.yuler.cc/ws",
            token: "tok-1-new",
            key: key,
            lanWs: "ws://192.168.1.10:7654/ws",
            id: "pc-1",
            name: "Work Mac"
        )
        manager.connect(payload: pc1Hybrid)
        XCTAssertEqual(manager.pairedHosts.count, 2)
        XCTAssertEqual(manager.pairedHost?.id, "pc-1")
        XCTAssertEqual(manager.pairedHost?.displayName, "Studio Mac")
        XCTAssertTrue(manager.pairedHost?.hasRelay ?? false)
        XCTAssertTrue(manager.pairedHost?.hasLAN ?? false)

        // Remove active host disconnects and keeps pc-2 intact.
        manager.removeHost(id: "pc-1")
        XCTAssertEqual(manager.pairedHosts.count, 1)
        XCTAssertNil(manager.activeHostId)
        XCTAssertEqual(manager.state, .disconnected)
        XCTAssertEqual(manager.pairedHosts.first?.id, "pc-2")
    }

    func testRelayRequestHeadersAndOfficialVsCustomRelayConfirmation() throws {
        let key = "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA"
        let derived = try RelayCrypto.deriveKeys(fromBase64: key)
        let official = PairingPayload(
            v: 2,
            mode: "relay",
            ws: "wss://relay-airvoice.yuler.cc/ws",
            key: key,
            auth: "opt-auth"
        )
        let req = try ConnectionManager.makeWebSocketRequest(for: official)
        XCTAssertEqual(req.value(forHTTPHeaderField: "X-Airvoice-Room"), derived.roomID)
        XCTAssertEqual(req.value(forHTTPHeaderField: "X-Airvoice-Role"), "client")
        XCTAssertEqual(req.value(forHTTPHeaderField: "X-Airvoice-Auth"), derived.clientAuth)
        XCTAssertEqual(req.value(forHTTPHeaderField: "Authorization"), "Bearer opt-auth")

        let custom = PairingPayload(
            v: 2,
            mode: "relay",
            ws: "wss://relay.custom.example/ws",
            key: key
        )
        let manager = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore, startWiFiMonitor: false)
        var connected = 0
        manager.connectHandlerForTesting = { _ in connected += 1 }

        // Custom relay blocked until explicitly confirmed.
        manager.connect(payload: custom, allowRemote: false)
        XCTAssertEqual(connected, 0)
        manager.connect(payload: custom, allowRemote: true)
        XCTAssertEqual(connected, 1)
    }

    func testRelayErrorsSurfaceLocalizedToastsWithoutWipingCredentials() async {
        let key = "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA"
        let official = PairingPayload(v: 2, mode: "relay", ws: "wss://relay-airvoice.yuler.cc/ws", key: key)

        let settings = AppSettings(userDefaults: defaults)
        settings.language = .en
        let manager = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore, startWiFiMonitor: false)
        manager.connectHandlerForTesting = { _ in }
        let autoSend = AutoSendController()
        let viewModel = HomeViewModel(settings: settings)
        viewModel.wire(connection: manager, autoSend: autoSend)

        manager.connect(payload: official)
        XCTAssertNotNil(manager.pairedHost)

        manager.onRelayError?("rate_limited", nil)
        try? await Task.sleep(nanoseconds: 50_000_000)
        XCTAssertEqual(viewModel.toastMessage, "Too many messages; try again shortly")
        XCTAssertTrue(viewModel.isToastError)
        XCTAssertNotNil(manager.pairedHost)

        manager.onRelayError?("quota_exceeded", nil)
        try? await Task.sleep(nanoseconds: 50_000_000)
        XCTAssertEqual(viewModel.toastMessage, "Daily relay message limit reached")
        XCTAssertNotNil(manager.pairedHost)

        manager.onRelayError?("message_too_large", nil)
        try? await Task.sleep(nanoseconds: 50_000_000)
        XCTAssertEqual(viewModel.toastMessage, "Message exceeds relay size limit")
        XCTAssertNotNil(manager.pairedHost)
    }
}
