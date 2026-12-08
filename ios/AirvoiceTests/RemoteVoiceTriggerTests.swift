import XCTest
@testable import Airvoice

@MainActor
private final class MockSpeechRecognizer: SpeechRecognizing {
    var isListening = false
    var permissionStatus: SpeechPermissionStatus = .authorized
    var recognizerAvailable = true
    var startError: Error?
    var finalTranscriptOnStop: String?
    var shouldDeferStopCompletion = false

    private(set) var startCallCount = 0
    private(set) var lastLocaleIdentifier: String?
    private(set) var stopCallCount = 0
    private(set) var cancelCallCount = 0

    private var onPartialResult: ((String) -> Void)?
    private var onError: ((Error) -> Void)?

    func isRecognizerAvailable(localeIdentifier: String?) -> Bool {
        recognizerAvailable
    }

    func requestPermissions() async -> Bool {
        permissionStatus == .authorized
    }

    func start(
        localeIdentifier: String?,
        onPartialResult: @escaping (String) -> Void,
        onError: @escaping (Error) -> Void
    ) throws {
        startCallCount += 1
        lastLocaleIdentifier = localeIdentifier
        if let startError {
            throw startError
        }
        self.onPartialResult = onPartialResult
        self.onError = onError
        isListening = true
    }

    private var pendingStopCompletion: ((String?) -> Void)?

    func stop(completion: @escaping (String?) -> Void) {
        stopCallCount += 1
        isListening = false
        onPartialResult = nil
        onError = nil
        if shouldDeferStopCompletion {
            pendingStopCompletion = completion
        } else {
            completion(finalTranscriptOnStop)
        }
    }

    func completePendingStop() {
        let completion = pendingStopCompletion
        pendingStopCompletion = nil
        completion?(finalTranscriptOnStop)
    }

    func cancel() {
        cancelCallCount += 1
        isListening = false
        onPartialResult = nil
        onError = nil
    }

    func emitPartial(_ text: String) {
        onPartialResult?(text)
    }

    func emitError(_ error: Error) {
        isListening = false
        onError?(error)
    }
}

private final class InMemoryTokenStore: TokenStore {
    private var storage: [String: String] = [:]

    func loadToken() -> String? {
        storage["pairingToken"]
    }

    @discardableResult
    func saveToken(_ token: String) -> Bool {
        storage["pairingToken"] = token
        return true
    }

    func deleteToken() {
        storage.removeValue(forKey: "pairingToken")
    }

    func loadSecret(account: String) -> String? {
        storage[account]
    }

    @discardableResult
    func saveSecret(_ value: String, account: String) -> Bool {
        storage[account] = value
        return true
    }

    func deleteSecret(account: String) {
        storage.removeValue(forKey: account)
    }
}

@MainActor
final class RemoteVoiceTriggerTests: XCTestCase {
    private var suiteName: String!
    private var defaults: UserDefaults!
    private var settings: AppSettings!
    private var speech: MockSpeechRecognizer!
    private var connection: ConnectionManager!
    private var autoSend: AutoSendController!
    private var viewModel: HomeViewModel!

    private var sentTexts: [(id: String, content: String)] = []
    private var sentVoiceAcks: [OutboundVoiceAck] = []

    override func setUp() {
        super.setUp()
        suiteName = "cc.yuler.airvoice.voice.tests.\(UUID().uuidString)"
        defaults = UserDefaults(suiteName: suiteName)!
        defaults.removePersistentDomain(forName: suiteName)

        settings = AppSettings(userDefaults: defaults)
        settings.language = .en
        settings.remoteVoiceTriggerEnabled = true
        settings.hapticFeedbackEnabled = false

        speech = MockSpeechRecognizer()
        connection = ConnectionManager(
            userDefaults: defaults,
            tokenStore: InMemoryTokenStore(),
            startWiFiMonitor: false
        )
        connection.state = .connected

        sentTexts = []
        sentVoiceAcks = []

        connection.sendTextHandlerForTesting = { [weak self] id, content in
            self?.sentTexts.append((id: id, content: content))
            return true
        }
        connection.sendVoiceAckHandlerForTesting = { [weak self] ack in
            self?.sentVoiceAcks.append(ack)
            return true
        }

        autoSend = AutoSendController()
        autoSend.autoSendDelay = 0.05
        viewModel = HomeViewModel(settings: settings, speech: speech)
        viewModel.wire(connection: connection, autoSend: autoSend)
    }

    override func tearDown() {
        defaults.removePersistentDomain(forName: suiteName)
        viewModel = nil
        autoSend = nil
        connection = nil
        speech = nil
        settings = nil
        defaults = nil
        suiteName = nil
        super.tearDown()
    }

    func testDisabledSettingRepliesUnsupported() {
        settings.remoteVoiceTriggerEnabled = false

        viewModel.handleVoiceCommand(
            VoiceCommand(id: "cmd-disabled", action: "toggle", ts: 1),
            connection: connection,
            autoSend: autoSend
        )

        XCTAssertFalse(viewModel.isVoiceListening)
        XCTAssertEqual(speech.startCallCount, 0)
        XCTAssertEqual(sentVoiceAcks.count, 1)
        XCTAssertEqual(sentVoiceAcks.first?.id, "cmd-disabled")
        XCTAssertEqual(sentVoiceAcks.first?.ok, false)
        XCTAssertEqual(sentVoiceAcks.first?.code, VoiceAckErrorCode.unsupported.rawValue)
    }

    func testUnsupportedActionRepliesUnsupported() {
        viewModel.handleVoiceCommand(
            VoiceCommand(id: "cmd-bad-action", action: "hold", ts: 1),
            connection: connection,
            autoSend: autoSend
        )

        XCTAssertEqual(sentVoiceAcks.count, 1)
        XCTAssertEqual(sentVoiceAcks.first?.ok, false)
        XCTAssertEqual(sentVoiceAcks.first?.code, VoiceAckErrorCode.unsupported.rawValue)
    }

    func testBackgroundedAppRepliesAppNotInForeground() {
        viewModel.handleScenePhaseChange(isActive: false)

        viewModel.handleVoiceCommand(
            VoiceCommand(id: "cmd-bg", action: "start", ts: 1),
            connection: connection,
            autoSend: autoSend
        )

        XCTAssertFalse(viewModel.isVoiceListening)
        XCTAssertEqual(speech.startCallCount, 0)
        XCTAssertEqual(sentVoiceAcks.count, 1)
        XCTAssertEqual(sentVoiceAcks.first?.ok, false)
        XCTAssertEqual(sentVoiceAcks.first?.code, VoiceAckErrorCode.appNotInForeground.rawValue)
    }

    func testPermissionDeniedRepliesPermissionDenied() {
        speech.permissionStatus = .denied

        viewModel.handleVoiceCommand(
            VoiceCommand(id: "cmd-perm", action: "start", ts: 1),
            connection: connection,
            autoSend: autoSend
        )

        XCTAssertFalse(viewModel.isVoiceListening)
        XCTAssertEqual(sentVoiceAcks.count, 1)
        XCTAssertEqual(sentVoiceAcks.first?.ok, false)
        XCTAssertEqual(sentVoiceAcks.first?.code, VoiceAckErrorCode.permissionDenied.rawValue)
    }

    func testSpeechUnavailableRepliesSpeechUnavailable() {
        speech.recognizerAvailable = false

        viewModel.handleVoiceCommand(
            VoiceCommand(id: "cmd-unavail", action: "start", ts: 1),
            connection: connection,
            autoSend: autoSend
        )

        XCTAssertFalse(viewModel.isVoiceListening)
        XCTAssertEqual(sentVoiceAcks.count, 1)
        XCTAssertEqual(sentVoiceAcks.first?.ok, false)
        XCTAssertEqual(sentVoiceAcks.first?.code, VoiceAckErrorCode.speechUnavailable.rawValue)
    }

    func testToggleStartStreamPartialsAndToggleStopSendsImmediately() {
        settings.speechLocaleIdentifier = "zh-CN"

        viewModel.handleVoiceCommand(
            VoiceCommand(id: "cmd-1", action: "toggle", ts: 10),
            connection: connection,
            autoSend: autoSend
        )

        XCTAssertTrue(viewModel.isVoiceListening)
        XCTAssertEqual(speech.startCallCount, 1)
        XCTAssertEqual(speech.lastLocaleIdentifier, "zh-CN")
        XCTAssertEqual(sentVoiceAcks.count, 1)
        XCTAssertEqual(sentVoiceAcks[0].id, "cmd-1")
        XCTAssertEqual(sentVoiceAcks[0].ok, true)
        XCTAssertEqual(sentVoiceAcks[0].state, VoiceTriggerState.listening.rawValue)

        speech.emitPartial("你好")
        XCTAssertEqual(viewModel.text, "你好")
        XCTAssertFalse(autoSend.countdownActive)

        speech.finalTranscriptOnStop = "你好，世界。"
        viewModel.handleVoiceCommand(
            VoiceCommand(id: "cmd-2", action: "toggle", ts: 11),
            connection: connection,
            autoSend: autoSend
        )

        XCTAssertFalse(viewModel.isVoiceListening)
        XCTAssertEqual(speech.stopCallCount, 1)
        XCTAssertEqual(viewModel.text, "你好，世界。")
        XCTAssertEqual(sentTexts.count, 1)
        XCTAssertEqual(sentTexts[0].content, "你好，世界。")
        XCTAssertEqual(sentVoiceAcks.count, 2)
        XCTAssertEqual(sentVoiceAcks[1].id, "cmd-2")
        XCTAssertEqual(sentVoiceAcks[1].ok, true)
        XCTAssertEqual(sentVoiceAcks[1].state, VoiceTriggerState.stopped.rawValue)
    }

    func testStartCancelsExistingAutoSendCountdownAndWaitsForSpeechFlushOnStop() async throws {
        autoSend.autoSendDelay = 0.05
        viewModel.text = "prefix"
        autoSend.textDidChange(viewModel.text)
        XCTAssertTrue(autoSend.countdownActive)

        viewModel.handleVoiceCommand(
            VoiceCommand(id: "cmd-start", action: "start", ts: 1),
            connection: connection,
            autoSend: autoSend
        )
        XCTAssertFalse(autoSend.countdownActive)
        speech.emitPartial("hello from voice")
        XCTAssertEqual(viewModel.text, "prefix hello from voice")
        XCTAssertFalse(autoSend.countdownActive)

        speech.shouldDeferStopCompletion = true
        speech.finalTranscriptOnStop = "hello from voice"
        viewModel.handleVoiceCommand(
            VoiceCommand(id: "cmd-stop", action: "stop", ts: 2),
            connection: connection,
            autoSend: autoSend
        )

        XCTAssertFalse(autoSend.countdownActive)
        XCTAssertEqual(speech.stopCallCount, 1)
        XCTAssertTrue(sentTexts.isEmpty)
        XCTAssertTrue(sentVoiceAcks.filter { $0.id == "cmd-stop" }.isEmpty)

        // Auto-send must not fire during the speech-flush window.
        try await Task.sleep(nanoseconds: 120_000_000)
        XCTAssertTrue(sentTexts.isEmpty)

        speech.completePendingStop()
        XCTAssertEqual(sentTexts.count, 1)
        XCTAssertEqual(sentTexts[0].content, "prefix hello from voice")
        XCTAssertEqual(sentVoiceAcks.last?.id, "cmd-stop")
        XCTAssertEqual(sentVoiceAcks.last?.ok, true)
        XCTAssertEqual(sentVoiceAcks.last?.state, VoiceTriggerState.stopped.rawValue)
    }

    func testStopDoesNotResendTextAlreadyAcked() {
        viewModel.handleVoiceCommand(
            VoiceCommand(id: "cmd-start", action: "start", ts: 1),
            connection: connection,
            autoSend: autoSend
        )
        speech.emitPartial("already sent")
        autoSend.markAcked("already sent")

        speech.finalTranscriptOnStop = "already sent"
        viewModel.handleVoiceCommand(
            VoiceCommand(id: "cmd-stop", action: "stop", ts: 2),
            connection: connection,
            autoSend: autoSend
        )

        XCTAssertTrue(sentTexts.isEmpty)
        XCTAssertEqual(sentVoiceAcks.last?.id, "cmd-stop")
        XCTAssertEqual(sentVoiceAcks.last?.ok, true)
        XCTAssertEqual(sentVoiceAcks.last?.state, VoiceTriggerState.stopped.rawValue)
    }

    func testLocalStopCancelsCountdownAndDoesNotResendAckedText() async throws {
        autoSend.autoSendDelay = 0.05

        viewModel.handleVoiceCommand(
            VoiceCommand(id: "cmd-start", action: "start", ts: 1),
            connection: connection,
            autoSend: autoSend
        )
        speech.emitPartial("local stop text")
        XCTAssertFalse(autoSend.countdownActive)
        autoSend.markAcked("local stop text")

        speech.shouldDeferStopCompletion = true
        speech.finalTranscriptOnStop = "local stop text"
        viewModel.stopVoiceDictationLocally(autoSend: autoSend)

        XCTAssertFalse(autoSend.countdownActive)
        XCTAssertEqual(speech.stopCallCount, 1)
        XCTAssertTrue(sentTexts.isEmpty)

        try await Task.sleep(nanoseconds: 120_000_000)
        XCTAssertTrue(sentTexts.isEmpty)

        speech.completePendingStop()
        XCTAssertTrue(sentTexts.isEmpty)
        XCTAssertFalse(viewModel.isVoiceListening)
    }

    func testStopWithEmptyTranscriptDoesNotSendText() {
        viewModel.handleVoiceCommand(
            VoiceCommand(id: "cmd-start", action: "start", ts: 1),
            connection: connection,
            autoSend: autoSend
        )
        XCTAssertTrue(viewModel.isVoiceListening)

        speech.finalTranscriptOnStop = "   "
        viewModel.handleVoiceCommand(
            VoiceCommand(id: "cmd-stop", action: "stop", ts: 2),
            connection: connection,
            autoSend: autoSend
        )

        XCTAssertFalse(viewModel.isVoiceListening)
        XCTAssertTrue(sentTexts.isEmpty)
        XCTAssertEqual(sentVoiceAcks.last?.ok, true)
        XCTAssertEqual(sentVoiceAcks.last?.state, VoiceTriggerState.stopped.rawValue)
    }

    func testAutoSendPausedDuringVoiceListeningUntilExplicitStop() async throws {
        autoSend.autoSendDelay = 0.05

        viewModel.handleVoiceCommand(
            VoiceCommand(id: "cmd-auto-1", action: "toggle", ts: 1),
            connection: connection,
            autoSend: autoSend
        )
        XCTAssertTrue(viewModel.isVoiceListening)

        speech.emitPartial("第一句。")
        XCTAssertEqual(viewModel.text, "第一句。")
        XCTAssertFalse(autoSend.countdownActive)

        // Pausing past autoSendDelay must keep listening and not prematurely send.
        try await Task.sleep(nanoseconds: 120_000_000)

        XCTAssertTrue(sentTexts.isEmpty)
        XCTAssertTrue(viewModel.isVoiceListening)
        XCTAssertEqual(speech.cancelCallCount, 0)

        speech.emitPartial("第一句。第二句。")
        speech.finalTranscriptOnStop = "第一句。第二句。"
        viewModel.handleVoiceCommand(
            VoiceCommand(id: "cmd-auto-2", action: "toggle", ts: 2),
            connection: connection,
            autoSend: autoSend
        )

        XCTAssertFalse(viewModel.isVoiceListening)
        XCTAssertEqual(sentTexts.count, 1)
        XCTAssertEqual(sentTexts[0].content, "第一句。第二句。")
        XCTAssertEqual(sentVoiceAcks.last?.state, VoiceTriggerState.stopped.rawValue)
    }

    func testSpeechAccumulatorPreservesSegmentsAcrossPauseAndResets() {
        var acc = SpeechTranscriptAccumulator()

        // Empty-string reset commits previous segment.
        XCTAssertEqual(acc.ingest(transcript: "今天天气不错", isFinal: false, now: 1.0), "今天天气不错")
        XCTAssertEqual(acc.ingest(transcript: "", isFinal: false, now: 2.2), "今天天气不错")
        XCTAssertEqual(acc.ingest(transcript: "我想去公园", isFinal: false, now: 2.5), "今天天气不错我想去公园")

        // Pause + unrelated utterance reset without isFinal commits previous segment.
        acc.reset()
        XCTAssertEqual(acc.ingest(transcript: "今天天气不错。", isFinal: false, now: 1.0), "今天天气不错。")
        XCTAssertEqual(acc.ingest(transcript: "我", isFinal: false, now: 2.2), "今天天气不错。我")
        XCTAssertEqual(acc.ingest(transcript: "我想去公园。", isFinal: false, now: 2.6), "今天天气不错。我想去公园。")

        // Timestamp jump commits even when the next utterance repeats the same words.
        acc.reset()
        XCTAssertEqual(
            acc.ingest(transcript: "你好", isFinal: false, firstSegmentTimestamp: 0.2, lastSegmentEndTime: 0.8, now: 1.0),
            "你好"
        )
        XCTAssertEqual(
            acc.ingest(transcript: "你好", isFinal: false, firstSegmentTimestamp: 2.0, lastSegmentEndTime: 2.6, now: 2.5),
            "你好你好"
        )

        // Live ASR corrections and number formatting stay in the same segment.
        // CJK numerals count as Character.isNumber, so a pause must not commit
        // when ASR rewrites them into ASCII digits (or the reverse).
        acc.reset()
        XCTAssertEqual(acc.ingest(transcript: "今天天汽", isFinal: false, now: 1.0), "今天天汽")
        XCTAssertEqual(acc.ingest(transcript: "今天天气", isFinal: false, now: 1.2), "今天天气")
        acc.reset()
        XCTAssertEqual(acc.ingest(transcript: "两千零二十六", isFinal: false, now: 1.0), "两千零二十六")
        XCTAssertEqual(acc.ingest(transcript: "2026", isFinal: false, now: 1.9), "2026")
        acc.reset()
        XCTAssertEqual(acc.ingest(transcript: "2026", isFinal: false, now: 1.0), "2026")
        XCTAssertEqual(acc.ingest(transcript: "两千零二十六", isFinal: false, now: 1.9), "两千零二十六")

        // Finalization commits English segments with a single space, and empty final keeps current segment.
        acc.reset()
        XCTAssertEqual(acc.ingest(transcript: "Hello world.", isFinal: true, now: 1.0), "Hello world.")
        XCTAssertEqual(acc.ingest(transcript: "How are you?", isFinal: false, now: 2.0), "Hello world. How are you?")
        XCTAssertEqual(acc.ingest(transcript: "", isFinal: true, now: 2.5), "Hello world. How are you?")
    }

    func testBackgroundingCancelsActiveDictation() {
        viewModel.handleVoiceCommand(
            VoiceCommand(id: "cmd-1", action: "start", ts: 1),
            connection: connection,
            autoSend: autoSend
        )
        XCTAssertTrue(viewModel.isVoiceListening)

        viewModel.handleScenePhaseChange(isActive: false)
        XCTAssertFalse(viewModel.isVoiceListening)
        XCTAssertEqual(speech.cancelCallCount, 1)
    }

    func testInboundVoiceFrameDispatchesOverLANAndRelay() throws {
        var received: [VoiceCommand] = []
        connection.onVoiceCommand = { cmd in
            received.append(cmd)
        }

        // LAN plaintext path
        connection.activeTransport = .lan
        connection.processIncomingText(#"{"type":"voice","id":"lan-1","action":"toggle","ts":1733060000}"#)
        XCTAssertEqual(received.count, 1)
        XCTAssertEqual(received[0], VoiceCommand(id: "lan-1", action: "toggle", ts: 1733060000))

        // Relay E2E path (RelaySessionGuard requires a valid hello frame first)
        let rawKey = Data((0..<32).map { UInt8($0) })
        let base64Key = rawKey.base64EncodedString()
            .replacingOccurrences(of: "+", with: "-")
            .replacingOccurrences(of: "/", with: "_")
            .replacingOccurrences(of: "=", with: "")
        let keys = try RelayCrypto.deriveKeys(fromBase64: base64Key)
        let hostSender = try RelaySender(key: keys.keyH2C, direction: .h2c, roomID: keys.roomID)
        connection.relayGuard = try RelaySessionGuard(key: keys.keyH2C, direction: .h2c, roomID: keys.roomID)
        connection.activeTransport = .relay(host: "relay.example.com")

        let nowTs = Int64(Date().timeIntervalSince1970)
        let helloPlaintext = Data("{\"type\":\"hello\",\"host\":\"test-mac\",\"os\":\"macos\",\"ts\":\(nowTs)}".utf8)
        let helloEnvelope = try hostSender.seal(helloPlaintext)
        let helloWire = try XCTUnwrap(String(data: try JSONEncoder().encode(helloEnvelope), encoding: .utf8))
        connection.processIncomingText(helloWire)

        let plaintext = Data("{\"type\":\"voice\",\"id\":\"relay-1\",\"action\":\"start\",\"ts\":\(nowTs)}".utf8)
        let envelope = try hostSender.seal(plaintext)
        let wireData = try JSONEncoder().encode(envelope)
        let wireString = try XCTUnwrap(String(data: wireData, encoding: .utf8))

        connection.processIncomingText(wireString)
        XCTAssertEqual(received.count, 2)
        if received.count >= 2 {
            XCTAssertEqual(received[1], VoiceCommand(id: "relay-1", action: "start", ts: nowTs))
        }
    }
}
