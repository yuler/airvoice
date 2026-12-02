import XCTest
@testable import Airvoice

@MainActor
final class ShortcutStoreTests: XCTestCase {
    private var suiteName: String!
    private var defaults: UserDefaults!

    override func setUp() {
        super.setUp()
        suiteName = "cc.yuler.airvoice.shortcut.tests.\(UUID().uuidString)"
        defaults = UserDefaults(suiteName: suiteName)!
        defaults.removePersistentDomain(forName: suiteName)
    }

    override func tearDown() {
        defaults.removePersistentDomain(forName: suiteName)
        defaults = nil
        suiteName = nil
        super.tearDown()
    }

    func testDefaultPresetsMatchSpec() {
        let store = ShortcutStore(userDefaults: defaults)

        let macLabels = store.keys(for: .macos).map { $0.displayLabel(for: .macos) }
        XCTAssertEqual(macLabels, ["Enter", "Esc", "Tab", "⌘C", "⌘V", "⌘Z", "⌘A", "⌃C"])

        let linuxLabels = store.keys(for: .linux).map { $0.displayLabel(for: .linux) }
        XCTAssertEqual(linuxLabels, ["Enter", "Esc", "Tab", "Ctrl+C", "Ctrl+D", "Ctrl+V", "Ctrl+Z", "Ctrl+L"])

        let windowsLabels = store.keys(for: .windows).map { $0.displayLabel(for: .windows) }
        XCTAssertEqual(windowsLabels, ["Enter", "Esc", "Tab", "Ctrl+C", "Ctrl+V", "Ctrl+Z", "Ctrl+A", "Alt+Tab"])
    }

    func testPersistenceAddMoveRemoveReset() {
        let store = ShortcutStore(userDefaults: defaults)

        let custom = ShortcutKey(id: "custom-1", key: "p", modifiers: ["shift", "cmd"])
        store.add(for: .macos, shortcut: custom)
        XCTAssertEqual(store.keys(for: .macos).last?.id, "custom-1")
        XCTAssertEqual(store.keys(for: .macos).last?.modifiers, ["cmd", "shift"])

        // Move first item ("enter") to index 2 (after "escape")
        store.move(for: .macos, fromOffsets: IndexSet(integer: 0), toOffset: 2)
        XCTAssertEqual(store.keys(for: .macos)[0].key, "escape")
        XCTAssertEqual(store.keys(for: .macos)[1].key, "enter")

        // Remove the custom key
        store.remove(for: .macos, id: "custom-1")
        XCTAssertFalse(store.keys(for: .macos).contains { $0.id == "custom-1" })

        // Verify persistence across new store instance
        let reloaded = ShortcutStore(userDefaults: defaults)
        XCTAssertEqual(reloaded.keys(for: .macos)[0].key, "escape")
        XCTAssertEqual(reloaded.keys(for: .macos)[1].key, "enter")
        // Other OS groups remain untouched
        XCTAssertEqual(reloaded.keys(for: .linux)[0].key, "enter")

        // Reset restores defaults
        reloaded.reset(for: .macos)
        XCTAssertEqual(reloaded.keys(for: .macos)[0].key, "enter")
        XCTAssertEqual(reloaded.keys(for: .macos).count, ShortcutStore.defaultKeys(for: .macos).count)
    }

    func testRecommendedAvailableExcludesExistingCombos() {
        let store = ShortcutStore(userDefaults: defaults)
        let initialCount = store.recommendedAvailable(for: .macos).count
        XCTAssertGreaterThan(initialCount, 0)

        // Add cmd+s from recommended
        let cmdS = ShortcutKey(key: "s", modifiers: ["cmd"])
        store.add(for: .macos, shortcut: cmdS)

        let updatedRecommended = store.recommendedAvailable(for: .macos)
        XCTAssertEqual(updatedRecommended.count, initialCount - 1)
        XCTAssertFalse(updatedRecommended.contains { $0.matchesCombo(cmdS) })
    }

    func testOSMappingFromProtocol() {
        XCTAssertEqual(ShortcutOS.fromProtocolOS("darwin"), .macos)
        XCTAssertEqual(ShortcutOS.fromProtocolOS("DARWIN"), .macos)
        XCTAssertEqual(ShortcutOS.fromProtocolOS("linux"), .linux)
        XCTAssertEqual(ShortcutOS.fromProtocolOS("windows"), .windows)
        XCTAssertNil(ShortcutOS.fromProtocolOS("freebsd"))
        XCTAssertNil(ShortcutOS.fromProtocolOS(nil))
    }

    func testDisplayLabelFormatting() {
        let cmdEnter = ShortcutKey(key: "enter", modifiers: ["cmd"])
        XCTAssertEqual(cmdEnter.displayLabel(for: .macos), "⌘↵")
        XCTAssertEqual(cmdEnter.displayLabel(for: .linux), "Super+Enter")
        XCTAssertEqual(cmdEnter.displayLabel(for: .windows), "Win+Enter")

        let cmdShiftZ = ShortcutKey(key: "z", modifiers: ["shift", "cmd"])
        XCTAssertEqual(cmdShiftZ.displayLabel(for: .macos), "⌘⇧Z")
        XCTAssertEqual(cmdShiftZ.displayLabel(for: .linux), "Super+Shift+Z")
        XCTAssertEqual(cmdShiftZ.displayLabel(for: .windows), "Win+Shift+Z")

        let arrowUp = ShortcutKey(key: "up")
        XCTAssertEqual(arrowUp.displayLabel(for: .macos), "↑")

        let customNamed = ShortcutKey(key: "c", modifiers: ["ctrl"], customLabel: "Stop")
        XCTAssertEqual(customNamed.displayLabel(for: .macos), "Stop")
        XCTAssertEqual(customNamed.displayLabel(for: .linux), "Stop")
    }

    func testProtocolHelloCapabilitiesAndOutboundKey() throws {
        let helloJSON = """
        {
            "type": "hello",
            "host": "MacBook-Pro",
            "version": "1.5.0",
            "os": "darwin",
            "capabilities": ["key"],
            "ts": 1733060000
        }
        """.data(using: .utf8)!

        let msg = try JSONDecoder().decode(InboundMessage.self, from: helloJSON)
        XCTAssertEqual(msg.type, "hello")
        XCTAssertEqual(msg.host, "MacBook-Pro")
        XCTAssertEqual(msg.os, "darwin")
        XCTAssertEqual(msg.capabilities, ["key"])

        let keyMsg = OutboundKey(id: "key-1", key: "c", modifiers: ["cmd"], ts: 1733060000)
        let data = try JSONEncoder().encode(keyMsg)
        let json = try XCTUnwrap(JSONSerialization.jsonObject(with: data) as? [String: Any])
        XCTAssertEqual(json["type"] as? String, "key")
        XCTAssertEqual(json["id"] as? String, "key-1")
        XCTAssertEqual(json["key"] as? String, "c")
        XCTAssertEqual(json["modifiers"] as? [String], ["cmd"])
        XCTAssertEqual(json["ts"] as? Int, 1733060000)
    }

    func testConnectionManagerUpdatesAndResetsHostCapabilities() {
        let manager = ConnectionManager(userDefaults: defaults, startWiFiMonitor: false)
        XCTAssertNil(manager.hostOS)
        XCTAssertFalse(manager.hostSupportsKey)

        manager.processIncomingText("""
        {"type":"hello","host":"DevBox","os":"linux","capabilities":["key"]}
        """)
        XCTAssertEqual(manager.state, .connected)
        XCTAssertEqual(manager.hostName, "DevBox")
        XCTAssertEqual(manager.hostOS, .linux)
        XCTAssertTrue(manager.hostSupportsKey)

        manager.disconnect()
        XCTAssertEqual(manager.state, .disconnected)
        XCTAssertNil(manager.hostOS)
        XCTAssertFalse(manager.hostSupportsKey)
    }

    func testHomeViewModelSendKeyRapidTapAndLegacyHost() async {
        let settings = AppSettings(userDefaults: defaults)
        settings.language = .en
        let manager = ConnectionManager(userDefaults: defaults, startWiFiMonitor: false)
        let autoSend = AutoSendController()
        let vm = HomeViewModel(settings: settings)
        vm.wire(connection: manager, autoSend: autoSend)

        var sentKeys: [(String, String, [String])] = []
        manager.sendKeyHandlerForTesting = { id, key, modifiers in
            sentKeys.append((id, key, modifiers))
            return true
        }

        // Connected to legacy host without "key" capability
        manager.processIncomingText("""
        {"type":"hello","host":"OldMac"}
        """)
        XCTAssertFalse(manager.hostSupportsKey)
        vm.sendKey(ShortcutKey(key: "enter"), connection: manager)
        XCTAssertTrue(sentKeys.isEmpty)
        XCTAssertEqual(vm.toastMessage, settings.strings.toastHostKeyUnsupported)
        XCTAssertTrue(vm.isToastError)

        // Connected to modern host with "key" capability, even while text send is inFlight
        manager.processIncomingText("""
        {"type":"hello","host":"NewMac","os":"darwin","capabilities":["key"]}
        """)
        autoSend.beginSend()
        XCTAssertTrue(autoSend.inFlight)

        vm.sendKey(ShortcutKey(key: "enter"), connection: manager)
        vm.sendKey(ShortcutKey(key: "c", modifiers: ["cmd"]), connection: manager)
        XCTAssertEqual(sentKeys.count, 2)
        XCTAssertEqual(sentKeys[0].1, "enter")
        XCTAssertEqual(sentKeys[1].1, "c")
        XCTAssertEqual(sentKeys[1].2, ["cmd"])
        // AutoSend inFlight must remain untouched
        XCTAssertTrue(autoSend.inFlight)

        // Error ACK for a key shows toast and does NOT clear autoSend.inFlight
        let keyId = sentKeys[0].0
        manager.processIncomingText("""
        {"type":"ack","id":"\(keyId)","ok":false,"code":"invalid_key","message":"bad key"}
        """)
        await Task.yield()
        XCTAssertTrue(autoSend.inFlight)
        XCTAssertEqual(vm.toastMessage, settings.strings.toastInvalidKey)
        XCTAssertTrue(vm.isToastError)
    }

    func testAppSettingsShortcutBarPersistenceAndReset() {
        let settings = AppSettings(userDefaults: defaults)
        XCTAssertTrue(settings.showShortcutBar)
        XCTAssertEqual(settings.defaultShortcutOS, .macos)

        settings.showShortcutBar = false
        settings.defaultShortcutOS = .linux

        let reloaded = AppSettings(userDefaults: defaults)
        XCTAssertFalse(reloaded.showShortcutBar)
        XCTAssertEqual(reloaded.defaultShortcutOS, .linux)

        reloaded.resetToDefaults()
        XCTAssertTrue(reloaded.showShortcutBar)
        XCTAssertEqual(reloaded.defaultShortcutOS, .macos)
    }
}
