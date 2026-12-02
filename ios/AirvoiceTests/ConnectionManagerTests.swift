import XCTest
import Security
@testable import Airvoice

private final class InMemoryTokenStore: TokenStore {
    var storedToken: String?
    var secrets: [String: String] = [:]

    func loadToken() -> String? {
        storedToken
    }

    @discardableResult
    func saveToken(_ token: String) -> Bool {
        storedToken = token
        return true
    }

    func deleteToken() {
        storedToken = nil
    }

    func loadSecret(account: String) -> String? {
        secrets[account]
    }

    @discardableResult
    func saveSecret(_ value: String, account: String) -> Bool {
        secrets[account] = value
        return true
    }

    func deleteSecret(account: String) {
        secrets.removeValue(forKey: account)
    }
}

@MainActor
final class ConnectionManagerTests: XCTestCase {
    private var suiteName: String!
    private var defaults: UserDefaults!
    private var tokenStore: InMemoryTokenStore!

    override func setUp() {
        super.setUp()
        suiteName = "cc.yuler.airvoice.tests.\(UUID().uuidString)"
        defaults = UserDefaults(suiteName: suiteName)!
        defaults.removePersistentDomain(forName: suiteName)
        tokenStore = InMemoryTokenStore()
    }

    override func tearDown() {
        defaults.removePersistentDomain(forName: suiteName)
        defaults = nil
        suiteName = nil
        tokenStore = nil
        super.tearDown()
    }

    private func makePayload(
        ws: String = "ws://127.0.0.1:7655/ws",
        token: String = "tok-1"
    ) -> PairingPayload {
        PairingPayload(v: 1, ws: ws, token: token)
    }

    func testConnectPersistsPayloadAcrossInstancesUsingTokenStore() throws {
        let payload = makePayload(token: "persisted-token")
        let manager1 = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore)
        var connectedPayloads: [PairingPayload] = []
        manager1.connectHandlerForTesting = { connectedPayloads.append($0) }

        manager1.connect(payload: payload)
        XCTAssertEqual(connectedPayloads, [payload])
        XCTAssertEqual(manager1.lastPayload, payload)
        XCTAssertTrue(manager1.canReconnect)
        let hostId = try XCTUnwrap(manager1.activeHostId)
        XCTAssertEqual(tokenStore.secrets[PairingStore.lanTokenAccount(for: hostId)], "persisted-token")

        // Token must NOT be stored in plaintext UserDefaults.
        XCTAssertNil(defaults.data(forKey: ConnectionManager.savedPayloadKey))
        if let regData = defaults.data(forKey: PairingStore.savedHostsRegistryKey),
           let regString = String(data: regData, encoding: .utf8) {
            XCTAssertFalse(regString.contains("persisted-token"))
        } else {
            XCTFail("Expected pairing registry metadata to be saved in UserDefaults")
        }

        // Simulate cold app restart with a fresh ConnectionManager backed by the same stores.
        let manager2 = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore)
        var autoConnectedPayloads: [PairingPayload] = []
        manager2.connectHandlerForTesting = { autoConnectedPayloads.append($0) }

        XCTAssertEqual(manager2.lastPayload, payload)
        XCTAssertTrue(manager2.canReconnect)

        manager2.connectSavedIfAvailable()
        XCTAssertEqual(autoConnectedPayloads, [payload])
        XCTAssertEqual(manager2.state, .connecting)
    }

    func testLegacyPlaintextUserDefaultsMigratesToTokenStoreAndPurgesOldKey() throws {
        let legacy = makePayload(token: "legacy-secret-token")
        let data = try JSONEncoder().encode(legacy)
        defaults.set(data, forKey: ConnectionManager.savedPayloadKey)

        let manager = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore)
        XCTAssertEqual(manager.lastPayload, legacy)
        let hostId = try XCTUnwrap(manager.activeHostId)
        XCTAssertEqual(tokenStore.secrets[PairingStore.lanTokenAccount(for: hostId)], "legacy-secret-token")
        XCTAssertNil(defaults.data(forKey: ConnectionManager.savedPayloadKey))
    }

    func testKeychainTokenStoreUsesDeviceOnlyAfterFirstUnlockAccessibility() {
        let store = KeychainTokenStore(service: "cc.yuler.airvoice.test", account: "token")
        let query = store.saveQuery(for: Data("secret".utf8))
        let accessibility = query[kSecAttrAccessible as String] as? String
        XCTAssertEqual(accessibility, kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly as String)
    }

    func testMakeWebSocketRequestUsesBearerHeaderWithoutQueryToken() throws {
        let payload = makePayload(ws: "ws://192.168.1.20:7655/ws", token: "secret-header-token")
        let request = try ConnectionManager.makeWebSocketRequest(for: payload)
        XCTAssertEqual(request.value(forHTTPHeaderField: "Authorization"), "Bearer secret-header-token")
        XCTAssertNil(request.url?.query)
        XCTAssertFalse(request.url?.absoluteString.contains("secret-header-token") ?? true)
    }

    func testRemoteWssBlockedUnlessExplicitlyAllowed() {
        let remotePayload = makePayload(ws: "wss://remote.example.com/ws", token: "tok-remote")
        let manager = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore)
        var connectedPayloads: [PairingPayload] = []
        manager.connectHandlerForTesting = { connectedPayloads.append($0) }

        manager.connect(payload: remotePayload)
        XCTAssertTrue(connectedPayloads.isEmpty)
        XCTAssertNil(manager.lastPayload)
        if case .error = manager.state {
            // expected
        } else {
            XCTFail("Expected error state for unconfirmed remote host, got \(manager.state)")
        }

        manager.connect(payload: remotePayload, allowRemote: true)
        XCTAssertEqual(connectedPayloads, [remotePayload])
        XCTAssertEqual(manager.lastPayload, remotePayload)
        XCTAssertEqual(manager.state, .connecting)
    }

    func testClearStoredPayloadRemovesFromUserDefaultsAndTokenStore() {
        let manager = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore)
        manager.connectHandlerForTesting = { _ in }
        manager.connect(payload: makePayload())

        manager.clearStoredPayload()

        XCTAssertNil(manager.lastPayload)
        XCTAssertFalse(manager.canReconnect)
        XCTAssertNil(tokenStore.storedToken)
        XCTAssertNil(ConnectionManager.loadSavedPayload(from: defaults, tokenStore: tokenStore))
    }

    func testDisconnectAndClearResetsConnectionAndStoredAddress() {
        let manager = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore)
        manager.connectHandlerForTesting = { _ in }
        manager.connect(payload: makePayload(ws: "ws://192.168.1.9:7655/ws"))
        XCTAssertEqual(manager.savedServerAddress, "ws://192.168.1.9:7655/ws")

        manager.disconnectAndClear()

        XCTAssertEqual(manager.state, .disconnected)
        XCTAssertNil(manager.savedServerAddress)
        XCTAssertNil(manager.lastPayload)
        XCTAssertNil(tokenStore.storedToken)
    }

    func testExponentialBackoffProgressionAndCap() {
        let manager = ConnectionManager(
            userDefaults: defaults,
            tokenStore: tokenStore,
            initialBackoffNanoseconds: 2_000_000_000,
            maxBackoffNanoseconds: 30_000_000_000
        )
        manager.connectHandlerForTesting = { _ in }
        manager.connect(payload: makePayload())

        // 1st failure schedules 2s, next becomes 4s
        manager.handleConnectionFailure(for: nil, statusCode: nil, message: "offline")
        XCTAssertEqual(manager.state, .error("offline"))
        XCTAssertTrue(manager.isReconnectScheduled)
        XCTAssertEqual(manager.currentBackoffNanoseconds, 4_000_000_000)

        // 2nd failure: 4s -> 8s
        manager.handleConnectionFailure(for: nil, statusCode: nil, message: "offline")
        XCTAssertEqual(manager.currentBackoffNanoseconds, 8_000_000_000)

        // 3rd failure: 8s -> 16s
        manager.handleConnectionFailure(for: nil, statusCode: nil, message: "offline")
        XCTAssertEqual(manager.currentBackoffNanoseconds, 16_000_000_000)

        // 4th failure: 16s -> capped at 30s
        manager.handleConnectionFailure(for: nil, statusCode: nil, message: "offline")
        XCTAssertEqual(manager.currentBackoffNanoseconds, 30_000_000_000)

        // 5th failure stays capped at 30s
        manager.handleConnectionFailure(for: nil, statusCode: nil, message: "offline")
        XCTAssertEqual(manager.currentBackoffNanoseconds, 30_000_000_000)

        manager.disconnect()
    }

    func testPauseAndResumeReconnect() {
        let manager = ConnectionManager(
            userDefaults: defaults,
            tokenStore: tokenStore,
            initialBackoffNanoseconds: 2_000_000_000,
            maxBackoffNanoseconds: 30_000_000_000
        )
        var attempts = 0
        manager.connectHandlerForTesting = { _ in attempts += 1 }
        manager.connect(payload: makePayload())
        XCTAssertEqual(attempts, 1)

        manager.handleConnectionFailure(for: nil, statusCode: nil, message: "dropped")
        XCTAssertTrue(manager.isReconnectScheduled)
        XCTAssertEqual(manager.currentBackoffNanoseconds, 4_000_000_000)

        // Going to background cancels pending reconnect timer.
        manager.pauseReconnect()
        XCTAssertFalse(manager.isReconnectScheduled)

        // Returning to foreground resets backoff and reconnects immediately.
        manager.resumeReconnect()
        XCTAssertEqual(attempts, 2)
        XCTAssertEqual(manager.state, .connecting)
        XCTAssertEqual(manager.currentBackoffNanoseconds, 2_000_000_000)

        manager.disconnect()
    }

    func testUnauthorized401ClearsPayloadStopsReconnectAndNotifies() {
        let manager = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore)
        manager.connectHandlerForTesting = { _ in }
        manager.connect(payload: makePayload(token: "stale-token"))

        var authExpiredCount = 0
        var transportErrorCount = 0
        manager.onAuthExpired = { authExpiredCount += 1 }
        manager.onTransportError = { _ in transportErrorCount += 1 }

        manager.handleConnectionFailure(for: nil, statusCode: 401, message: "Unauthorized")

        XCTAssertEqual(authExpiredCount, 1)
        XCTAssertEqual(transportErrorCount, 0)
        XCTAssertEqual(manager.state, .disconnected)
        XCTAssertNil(manager.lastPayload)
        XCTAssertFalse(manager.canReconnect)
        XCTAssertFalse(manager.isReconnectScheduled)
        XCTAssertNil(tokenStore.storedToken)
        XCTAssertNil(ConnectionManager.loadSavedPayload(from: defaults, tokenStore: tokenStore))
    }

    func testHomeViewModelSilentReconnectErrorAndAuthExpiredToast() async {
        let settings = AppSettings(userDefaults: defaults)
        settings.language = .zh
        let manager = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore)
        manager.connectHandlerForTesting = { _ in }
        let autoSend = AutoSendController()
        let viewModel = HomeViewModel(settings: settings)
        viewModel.wire(connection: manager, autoSend: autoSend)

        manager.connect(payload: makePayload())

        // Idle transport failure should not spam error toasts.
        manager.handleConnectionFailure(for: nil, statusCode: nil, message: "network down")
        try? await Task.sleep(nanoseconds: 50_000_000)
        XCTAssertNil(viewModel.toastMessage)

        // Active in-flight send failure should show an error toast and clear inFlight.
        autoSend.beginSend()
        manager.handleConnectionFailure(for: nil, statusCode: nil, message: "network down")
        try? await Task.sleep(nanoseconds: 50_000_000)
        XCTAssertFalse(autoSend.inFlight)
        XCTAssertEqual(viewModel.toastMessage, "发送失败，请检查连接")
        XCTAssertTrue(viewModel.isToastError)

        // 401 auth expiration should alert user to re-scan QR code.
        manager.handleConnectionFailure(for: nil, statusCode: 401, message: "Unauthorized")
        try? await Task.sleep(nanoseconds: 50_000_000)
        XCTAssertEqual(viewModel.toastMessage, "配对已失效，请重新扫码")
        XCTAssertTrue(viewModel.isToastError)

        manager.disconnect()
    }

    func testHomeViewModelAckRemovesOnlySentPrefixAndKeepsRemaining() async {
        let manager = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore)
        var sentMessages: [(String, String)] = []
        manager.sendTextHandlerForTesting = { id, content in
            sentMessages.append((id, content))
            return true
        }
        manager.state = .connected

        let autoSend = AutoSendController()
        let viewModel = HomeViewModel()
        viewModel.wire(connection: manager, autoSend: autoSend)

        viewModel.text = "hello"
        viewModel.manualSend(connection: manager, autoSend: autoSend)
        XCTAssertEqual(sentMessages.count, 1)
        let msgId = sentMessages[0].0

        // User keeps dictating while the first segment is in flight.
        viewModel.text = "hello world"

        manager.onAck?(msgId, true, nil, nil)
        try? await Task.sleep(nanoseconds: 50_000_000)

        XCTAssertEqual(viewModel.text, " world")
        XCTAssertFalse(autoSend.inFlight)
        XCTAssertTrue(autoSend.countdownActive)
    }

    func testHomeViewModelIgnoresLateAckAfterCancelWithoutClearingNewTextOrReleasingNewInFlight() async {
        let settings = AppSettings(userDefaults: defaults)
        settings.language = .zh
        let manager = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore)
        var sentMessages: [(String, String)] = []
        manager.sendTextHandlerForTesting = { id, content in
            sentMessages.append((id, content))
            return true
        }
        manager.state = .connected

        let autoSend = AutoSendController()
        let viewModel = HomeViewModel(settings: settings)
        viewModel.wire(connection: manager, autoSend: autoSend)

        // Send first message, then cancel it.
        viewModel.text = "first message"
        viewModel.manualSend(connection: manager, autoSend: autoSend)
        XCTAssertEqual(sentMessages.count, 1)
        let cancelledMsgId = sentMessages[0].0

        viewModel.cancelSend(autoSend: autoSend)
        XCTAssertFalse(autoSend.inFlight)
        XCTAssertEqual(viewModel.toastMessage, "已取消发送")

        // User starts typing and sends a second message.
        viewModel.text = "second message"
        viewModel.manualSend(connection: manager, autoSend: autoSend)
        XCTAssertEqual(sentMessages.count, 2)
        let activeMsgId = sentMessages[1].0
        XCTAssertTrue(autoSend.inFlight)

        // Late ACK (both ok: true and ok: false) for the cancelled message must be ignored.
        manager.onAck?(cancelledMsgId, true, nil, nil)
        try? await Task.sleep(nanoseconds: 50_000_000)
        XCTAssertEqual(viewModel.text, "second message")
        XCTAssertTrue(autoSend.inFlight)

        manager.onAck?(cancelledMsgId, false, nil, "late error")
        try? await Task.sleep(nanoseconds: 50_000_000)
        XCTAssertEqual(viewModel.text, "second message")
        XCTAssertTrue(autoSend.inFlight)

        // Active message ACK still succeeds normally.
        manager.onAck?(activeMsgId, true, nil, nil)
        try? await Task.sleep(nanoseconds: 50_000_000)
        XCTAssertEqual(viewModel.text, "")
        XCTAssertFalse(autoSend.inFlight)
    }

    func testHomeViewModelIgnoresUnknownAckWhenIdleWithoutClearingDraft() async {
        let manager = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore)
        manager.state = .connected

        let autoSend = AutoSendController()
        let viewModel = HomeViewModel()
        viewModel.wire(connection: manager, autoSend: autoSend)

        viewModel.text = "unsent draft"
        manager.onAck?("unknown-stale-id", true, nil, nil)
        try? await Task.sleep(nanoseconds: 50_000_000)

        XCTAssertEqual(viewModel.text, "unsent draft")
        XCTAssertFalse(autoSend.inFlight)
    }

    func testHomeViewModelLocalizesAccessibilityPermissionErrorInEnglishAndChinese() async {
        let settings = AppSettings(userDefaults: defaults)
        settings.language = .en
        let manager = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore)
        var sentMessages: [(String, String)] = []
        manager.sendTextHandlerForTesting = { id, content in
            sentMessages.append((id, content))
            return true
        }
        manager.state = .connected

        let autoSend = AutoSendController()
        let viewModel = HomeViewModel(settings: settings)
        viewModel.wire(connection: manager, autoSend: autoSend)

        viewModel.text = "hello"
        viewModel.manualSend(connection: manager, autoSend: autoSend)
        XCTAssertEqual(sentMessages.count, 1)

        // Legacy server Chinese error message without code should still localize to English.
        manager.onAck?(sentMessages[0].0, false, nil, "系统设置 → 隐私与安全性 → 辅助功能，启用以下全部项")
        try? await Task.sleep(nanoseconds: 50_000_000)
        XCTAssertEqual(viewModel.toastMessage, AppStrings.en.toastAccessibilityPermissionRequired)
        XCTAssertTrue(viewModel.isToastError)

        // Structured code in Chinese mode.
        settings.language = .zh
        viewModel.manualSend(connection: manager, autoSend: autoSend)
        XCTAssertEqual(sentMessages.count, 2)
        manager.onAck?(sentMessages[1].0, false, "accessibility_permission", "raw english error")
        try? await Task.sleep(nanoseconds: 50_000_000)
        XCTAssertEqual(viewModel.toastMessage, AppStrings.zh.toastAccessibilityPermissionRequired)
    }

    func testFlushPendingAutoSendSkipsWhenAutoSendDisabled() {
        let settings = AppSettings(userDefaults: defaults)
        let manager = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore)
        var sentMessages: [(String, String)] = []
        manager.sendTextHandlerForTesting = { id, content in
            sentMessages.append((id, content))
            return true
        }
        manager.state = .disconnected

        let autoSend = AutoSendController()
        let viewModel = HomeViewModel(settings: settings)
        viewModel.wire(connection: manager, autoSend: autoSend)

        // Queue an auto-send while offline.
        _ = autoSend.attemptSend("queued while offline")
        XCTAssertTrue(sentMessages.isEmpty)

        // User disables auto-send before reconnecting; flushing must drop queued text.
        settings.autoSendEnabled = false
        manager.state = .connected
        viewModel.flushPendingAutoSend(connection: manager, autoSend: autoSend)
        XCTAssertTrue(sentMessages.isEmpty)
    }

    func testSwitchHostAndActiveHostRemovalClearSendStateAndResetHostInfo() async {
        let settings = AppSettings(userDefaults: defaults)
        settings.language = .en
        let manager = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore, startWiFiMonitor: false)
        manager.connectHandlerForTesting = { _ in }
        var sentMessages: [(String, String)] = []
        manager.sendTextHandlerForTesting = { id, content in
            sentMessages.append((id, content))
            return true
        }
        var sentKeys: [(String, String, [String])] = []
        manager.sendKeyHandlerForTesting = { id, key, modifiers in
            sentKeys.append((id, key, modifiers))
            return true
        }

        let autoSend = AutoSendController()
        autoSend.autoSendDelay = 0.2
        let viewModel = HomeViewModel(settings: settings)
        viewModel.wire(connection: manager, autoSend: autoSend)

        let pc1 = PairingPayload(v: 1, ws: "ws://192.168.1.10:7654/ws", token: "tok-1", id: "pc-1", name: "Work Mac")
        let pc2 = PairingPayload(v: 1, ws: "ws://192.168.1.20:7654/ws", token: "tok-2", id: "pc-2", name: "Home PC")
        manager.connect(payload: pc1)
        manager.connect(payload: pc2)
        XCTAssertEqual(manager.activeHostId, "pc-2")

        manager.processIncomingText("""
        {"type":"hello","host":"Home PC","os":"darwin","capabilities":["key"]}
        """)
        XCTAssertEqual(manager.hostName, "Home PC")
        XCTAssertEqual(manager.hostOS, .macos)
        XCTAssertTrue(manager.hostSupportsKey)

        // In-flight send, timeout flag, countdown, pending key, and lastAcked from the current host.
        viewModel.text = "hello"
        viewModel.manualSend(connection: manager, autoSend: autoSend)
        XCTAssertEqual(sentMessages.count, 1)
        XCTAssertTrue(autoSend.inFlight)
        viewModel.sendTimedOut = true
        autoSend.markAcked("already-sent")
        autoSend.textDidChange("hello")
        XCTAssertTrue(autoSend.countdownActive)
        viewModel.sendKey(ShortcutKey(key: "enter"), connection: manager)
        XCTAssertEqual(sentKeys.count, 1)
        let pendingKeyId = sentKeys[0].0
        viewModel.toastMessage = nil

        viewModel.switchToHost("pc-1", connection: manager, autoSend: autoSend)

        XCTAssertEqual(manager.activeHostId, "pc-1")
        XCTAssertNil(manager.hostName)
        XCTAssertNil(manager.hostOS)
        XCTAssertFalse(manager.hostSupportsKey)
        XCTAssertFalse(autoSend.inFlight)
        XCTAssertFalse(autoSend.countdownActive)
        XCTAssertFalse(viewModel.sendTimedOut)

        // Cancelled countdown must not paste to the next host.
        try? await Task.sleep(nanoseconds: 400_000_000)
        XCTAssertEqual(sentMessages.count, 1)

        // lastAcked was reset, so the same text can be sent to the new host.
        manager.processIncomingText("""
        {"type":"hello","host":"Work Mac","os":"linux","capabilities":["key"]}
        """)
        XCTAssertTrue(autoSend.attemptSend("already-sent"))
        XCTAssertEqual(sentMessages.count, 2)

        // Stale key ACK from the previous host must not surface after cleanup.
        manager.onAck?(pendingKeyId, false, "invalid_key", "bad key")
        try? await Task.sleep(nanoseconds: 50_000_000)
        XCTAssertNil(viewModel.toastMessage)

        // Deleting the active host also clears send state and host info.
        autoSend.clearInFlight()
        viewModel.sendTimedOut = true
        autoSend.textDidChange("hello")
        XCTAssertTrue(autoSend.countdownActive)
        viewModel.clearSendStateOnHostChange(autoSend: autoSend, resetLastAcked: false)
        manager.removeHost(id: "pc-1")

        XCTAssertEqual(manager.state, .disconnected)
        XCTAssertNil(manager.hostName)
        XCTAssertNil(manager.hostOS)
        XCTAssertFalse(manager.hostSupportsKey)
        XCTAssertFalse(autoSend.inFlight)
        XCTAssertFalse(autoSend.countdownActive)
        XCTAssertFalse(viewModel.sendTimedOut)

        try? await Task.sleep(nanoseconds: 400_000_000)
        XCTAssertEqual(sentMessages.count, 2)
    }

    func testTappingConnectedCurrentHostDoesNotClearSendState() async {
        let settings = AppSettings(userDefaults: defaults)
        settings.language = .en
        let manager = ConnectionManager(userDefaults: defaults, tokenStore: tokenStore, startWiFiMonitor: false)
        manager.connectHandlerForTesting = { _ in }
        var sentMessages: [(String, String)] = []
        manager.sendTextHandlerForTesting = { id, content in
            sentMessages.append((id, content))
            return true
        }
        var sentKeys: [(String, String, [String])] = []
        manager.sendKeyHandlerForTesting = { id, key, modifiers in
            sentKeys.append((id, key, modifiers))
            return true
        }

        let autoSend = AutoSendController()
        autoSend.autoSendDelay = 0.2
        let viewModel = HomeViewModel(settings: settings)
        viewModel.wire(connection: manager, autoSend: autoSend)

        let pc1 = PairingPayload(v: 1, ws: "ws://192.168.1.10:7654/ws", token: "tok-1", id: "pc-1", name: "Work Mac")
        let pc2 = PairingPayload(v: 1, ws: "ws://192.168.1.20:7654/ws", token: "tok-2", id: "pc-2", name: "Home PC")
        manager.connect(payload: pc1)
        manager.connect(payload: pc2)
        manager.processIncomingText("""
        {"type":"hello","host":"Home PC","os":"darwin","capabilities":["key"]}
        """)
        XCTAssertEqual(manager.activeHostId, "pc-2")
        XCTAssertEqual(manager.state, .connected)

        viewModel.text = "hello"
        viewModel.manualSend(connection: manager, autoSend: autoSend)
        XCTAssertEqual(sentMessages.count, 1)
        XCTAssertTrue(autoSend.inFlight)
        viewModel.sendTimedOut = true

        // No-op tap while still in-flight must not clear send state.
        viewModel.switchToHost("pc-2", connection: manager, autoSend: autoSend)
        XCTAssertEqual(manager.activeHostId, "pc-2")
        XCTAssertEqual(manager.state, .connected)
        XCTAssertEqual(manager.hostName, "Home PC")
        XCTAssertTrue(autoSend.inFlight)
        XCTAssertTrue(viewModel.sendTimedOut)

        autoSend.markAcked("already-sent")
        autoSend.textDidChange("hello")
        XCTAssertTrue(autoSend.countdownActive)
        viewModel.sendKey(ShortcutKey(key: "enter"), connection: manager)
        XCTAssertEqual(sentKeys.count, 1)
        let pendingKeyId = sentKeys[0].0
        viewModel.toastMessage = nil

        // No-op tap after ack must also leave send state unchanged.
        viewModel.switchToHost("pc-2", connection: manager, autoSend: autoSend)

        XCTAssertEqual(manager.activeHostId, "pc-2")
        XCTAssertEqual(manager.state, .connected)
        XCTAssertEqual(manager.hostName, "Home PC")
        XCTAssertFalse(autoSend.inFlight)
        XCTAssertTrue(autoSend.countdownActive)
        XCTAssertTrue(viewModel.sendTimedOut)
        // lastAcked must stay so the same text is not re-sent.
        XCTAssertFalse(autoSend.attemptSend("already-sent"))
        XCTAssertEqual(sentMessages.count, 1)

        // Pending key IDs must still be honored.
        manager.onAck?(pendingKeyId, false, "invalid_key", "bad key")
        try? await Task.sleep(nanoseconds: 50_000_000)
        XCTAssertNotNil(viewModel.toastMessage)
    }
}
