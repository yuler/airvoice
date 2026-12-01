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
        XCTAssertEqual(tokenStore.storedToken, "lan-secret-token")
        XCTAssertEqual(tokenStore.secrets[PairingStore.relayKeyAccount], key)
        XCTAssertEqual(tokenStore.secrets[PairingStore.relayAuthKeyAccount], "relay-secret-auth")

        if let metaData = defaults.data(forKey: ConnectionManager.savedMetadataKey),
           let metaString = String(data: metaData, encoding: .utf8) {
            XCTAssertFalse(metaString.contains("lan-secret-token"))
            XCTAssertFalse(metaString.contains(key))
            XCTAssertFalse(metaString.contains("relay-secret-auth"))
        } else {
            XCTFail("Expected paired host metadata in UserDefaults")
        }

        let manager2 = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore, startWiFiMonitor: false)
        XCTAssertEqual(manager2.pairedHost?.lan?.token, "lan-secret-token")
        XCTAssertEqual(manager2.pairedHost?.relay?.relayKey, key)
        XCTAssertEqual(manager2.pairedHost?.relay?.authKey, "relay-secret-auth")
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
