import XCTest
@testable import Airvoice

private final class SendEnterInMemoryTokenStore: TokenStore {
    private var storage: [String: String] = [:]

    func loadToken() -> String? { storage["pairingToken"] }

    @discardableResult
    func saveToken(_ token: String) -> Bool {
        storage["pairingToken"] = token
        return true
    }

    func deleteToken() { storage.removeValue(forKey: "pairingToken") }
    func loadSecret(account: String) -> String? { storage[account] }

    @discardableResult
    func saveSecret(_ value: String, account: String) -> Bool {
        storage[account] = value
        return true
    }

    func deleteSecret(account: String) { storage.removeValue(forKey: account) }
}

@MainActor
final class SendWithEnterTests: XCTestCase {
    private var suiteName: String!
    private var defaults: UserDefaults!
    private var settings: AppSettings!
    private var connection: ConnectionManager!
    private var autoSend: AutoSendController!
    private var viewModel: HomeViewModel!

    private var sentTexts: [(id: String, content: String)] = []
    private var sentKeys: [(id: String, key: String, modifiers: [String])] = []

    override func setUp() {
        super.setUp()
        suiteName = "cc.yuler.airvoice.sendenter.tests.\(UUID().uuidString)"
        defaults = UserDefaults(suiteName: suiteName)!
        defaults.removePersistentDomain(forName: suiteName)

        settings = AppSettings(userDefaults: defaults)
        settings.language = .en
        settings.hapticFeedbackEnabled = false

        connection = ConnectionManager(
            userDefaults: defaults,
            tokenStore: SendEnterInMemoryTokenStore(),
            startWiFiMonitor: false
        )
        connection.state = .connected
        connection.hostSupportsKey = true

        sentTexts = []
        sentKeys = []

        connection.sendTextHandlerForTesting = { [weak self] id, content in
            self?.sentTexts.append((id: id, content: content))
            return true
        }
        connection.sendKeyHandlerForTesting = { [weak self] id, key, modifiers in
            self?.sentKeys.append((id: id, key: key, modifiers: modifiers))
            return true
        }

        autoSend = AutoSendController()
        viewModel = HomeViewModel(settings: settings)
        viewModel.wire(connection: connection, autoSend: autoSend)
    }

    override func tearDown() {
        defaults.removePersistentDomain(forName: suiteName)
        viewModel = nil
        autoSend = nil
        connection = nil
        settings = nil
        defaults = nil
        super.tearDown()
    }

    func testSendWithEnterSendsEnterAfterSuccessfulAck() async {
        viewModel.text = "hello world"
        viewModel.manualSend(connection: connection, autoSend: autoSend, appendEnter: true)

        XCTAssertEqual(sentTexts.count, 1)
        XCTAssertEqual(sentTexts.first?.content, "hello world")
        XCTAssertTrue(sentKeys.isEmpty, "Enter must wait for text ACK")

        let textId = sentTexts[0].id
        connection.onAck?(textId, true, nil, nil)
        await Task.yield()

        XCTAssertEqual(sentKeys.count, 1)
        XCTAssertEqual(sentKeys.first?.key, "enter")
        XCTAssertEqual(sentKeys.first?.modifiers, [])
        XCTAssertEqual(viewModel.text, "")
        XCTAssertEqual(viewModel.toastMessage, settings.strings.toastSentWithEnter)
    }

    func testSendWithEnterDoesNotSendEnterWhenAckFails() async {
        viewModel.text = "hello world"
        viewModel.manualSend(connection: connection, autoSend: autoSend, appendEnter: true)

        XCTAssertEqual(sentTexts.count, 1)
        let textId = sentTexts[0].id
        connection.onAck?(textId, false, "paste_failed", "failed")
        await Task.yield()

        XCTAssertTrue(sentKeys.isEmpty, "Enter must not be sent after a failed text ACK")
        XCTAssertEqual(viewModel.text, "hello world")
        XCTAssertTrue(viewModel.isToastError)
    }

    func testSendWithEnterOnEmptyInputSendsEnterDirectly() {
        viewModel.text = "   "
        viewModel.manualSend(connection: connection, autoSend: autoSend, appendEnter: true)

        XCTAssertTrue(sentTexts.isEmpty)
        XCTAssertEqual(sentKeys.count, 1)
        XCTAssertEqual(sentKeys.first?.key, "enter")
        XCTAssertEqual(sentKeys.first?.modifiers, [])
    }

    func testSendWithEnterBlockedWhenHostDoesNotSupportKey() {
        connection.hostSupportsKey = false
        viewModel.text = "hello"
        viewModel.manualSend(connection: connection, autoSend: autoSend, appendEnter: true)

        XCTAssertTrue(sentTexts.isEmpty)
        XCTAssertTrue(sentKeys.isEmpty)
        XCTAssertEqual(viewModel.toastMessage, settings.strings.toastHostKeyUnsupported)
        XCTAssertTrue(viewModel.isToastError)
    }

    func testPlainManualSendDoesNotSendEnter() async {
        viewModel.text = "plain text"
        viewModel.manualSend(connection: connection, autoSend: autoSend, appendEnter: false)

        XCTAssertEqual(sentTexts.count, 1)
        let textId = sentTexts[0].id
        connection.onAck?(textId, true, nil, nil)
        await Task.yield()

        XCTAssertTrue(sentKeys.isEmpty)
        XCTAssertEqual(viewModel.toastMessage, settings.strings.toastSentToPc)
    }
}
