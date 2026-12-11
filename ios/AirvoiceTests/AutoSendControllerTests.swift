import XCTest
@testable import Airvoice

@MainActor
final class AutoSendControllerTests: XCTestCase {
    var controller: AutoSendController!
    var sentTexts: [(String, SendTrigger)]!

    override func setUp() {
        super.setUp()
        controller = AutoSendController()
        sentTexts = []
        controller.onSend = { [weak self] text, trigger in
            self?.sentTexts.append((text, trigger))
            self?.controller.beginSend()
            return true
        }
    }

    override func tearDown() {
        controller = nil
        sentTexts = nil
        super.tearDown()
    }

    private func sleep(_ fractionOfDelay: Double) async {
        let seconds = controller.autoSendDelay * fractionOfDelay
        try? await Task.sleep(nanoseconds: UInt64(seconds * 1_000_000_000))
    }

    func testTextDidChangeDebounceAndSend() async {
        controller.textDidChange("hello")

        XCTAssertTrue(sentTexts.isEmpty)

        await sleep(1.3)

        XCTAssertEqual(sentTexts.count, 1)
        XCTAssertEqual(sentTexts.first?.0, "hello")
        XCTAssertEqual(sentTexts.first?.1, .auto)
        XCTAssertTrue(controller.inFlight)
    }

    func testDebounceCancellation() async {
        controller.textDidChange("hello")
        await sleep(0.3)

        controller.textDidChange("hello world")

        await sleep(0.5)
        XCTAssertTrue(sentTexts.isEmpty)

        await sleep(0.8)
        XCTAssertEqual(sentTexts.count, 1)
        XCTAssertEqual(sentTexts.first?.0, "hello world")
    }

    func testDeduplicationAfterAck() async {
        controller.attemptSend("duplicate test")
        XCTAssertEqual(sentTexts.count, 1)

        controller.markAcked("duplicate test")
        XCTAssertFalse(controller.inFlight)

        controller.attemptSend("duplicate test")
        XCTAssertEqual(sentTexts.count, 1)

        controller.attemptSend("different test")
        XCTAssertEqual(sentTexts.count, 2)
        XCTAssertEqual(sentTexts.last?.0, "different test")
    }

    func testClearingTextResetsLastAcked() {
        controller.attemptSend("好的")
        controller.markAcked("好的")
        XCTAssertFalse(controller.attemptSend("好的"))

        controller.textDidChange("")

        XCTAssertTrue(controller.attemptSend("好的"))
        XCTAssertEqual(sentTexts.count, 2)
    }

    func testCountdownStopsWhileInFlight() {
        controller.textDidChange("hello")
        XCTAssertTrue(controller.countdownActive)
        let token = controller.countdownToken

        controller.beginSend()
        controller.textDidChange("hello world")

        XCTAssertFalse(controller.countdownActive)
        XCTAssertEqual(controller.countdownToken, token)
    }

    func testDebounceUsesLatestTextFromCurrentTextClosure() async {
        var latest = "first"
        controller.currentText = { latest }

        controller.textDidChange("first")
        latest = "first updated"

        await sleep(1.3)

        XCTAssertEqual(sentTexts.count, 1)
        XCTAssertEqual(sentTexts.first?.0, "first updated")
    }

    func testInFlightLock() async {
        controller.attemptSend("first")
        XCTAssertTrue(controller.inFlight)
        XCTAssertEqual(sentTexts.count, 1)

        controller.attemptSend("second")
        XCTAssertEqual(sentTexts.count, 1)

        controller.clearInFlight()

        controller.attemptSend("second")
        XCTAssertEqual(sentTexts.count, 2)
        XCTAssertEqual(sentTexts.last?.0, "second")
    }

    func testSendNowUsesManualTrigger() {
        XCTAssertTrue(controller.sendNow("manual send", force: true))
        XCTAssertEqual(sentTexts.count, 1)
        XCTAssertEqual(sentTexts.first?.1, .manual)
    }

    func testSendNowWithoutForceRespectsLastAcked() {
        XCTAssertTrue(controller.sendNow("duplicate"))
        controller.markAcked("duplicate")
        XCTAssertEqual(sentTexts.count, 1)

        XCTAssertFalse(controller.sendNow("duplicate"))
        XCTAssertEqual(sentTexts.count, 1)

        XCTAssertTrue(controller.sendNow("duplicate", force: true))
        XCTAssertEqual(sentTexts.count, 2)
    }

    func testAutoSendDisabledSkipsCountdownAndDebounce() async {
        controller.autoSendDelay = 0.2
        controller.setAutoSendEnabled(false)

        controller.textDidChange("manual only")
        XCTAssertFalse(controller.countdownActive)
        XCTAssertEqual(controller.countdownToken, 0)

        await sleep(1.5)
        XCTAssertTrue(sentTexts.isEmpty)

        // Manual send still works when auto-send is disabled.
        XCTAssertTrue(controller.sendNow("manual only", force: true))
        XCTAssertEqual(sentTexts.count, 1)
    }

    func testDisableAutoSendCancelsActiveCountdownAndReEnableWaitsForNextEdit() async {
        controller.autoSendDelay = 0.2

        controller.textDidChange("draft")
        XCTAssertTrue(controller.countdownActive)

        controller.setAutoSendEnabled(false)
        XCTAssertFalse(controller.countdownActive)

        await sleep(1.5)
        XCTAssertTrue(sentTexts.isEmpty)

        // Re-enabling does not automatically start countdown for existing draft.
        controller.setAutoSendEnabled(true)
        XCTAssertFalse(controller.countdownActive)

        await sleep(1.5)
        XCTAssertTrue(sentTexts.isEmpty)
    }

    func testClearInputEmptiesTextAndCancelsCountdown() async {
        controller.autoSendDelay = 0.2
        let viewModel = HomeViewModel()
        viewModel.text = "hello world"
        controller.textDidChange(viewModel.text)
        XCTAssertTrue(controller.countdownActive)

        viewModel.clearInput(autoSend: controller)

        XCTAssertEqual(viewModel.text, "")
        XCTAssertFalse(controller.countdownActive)

        await sleep(1.5)
        XCTAssertTrue(sentTexts.isEmpty)
    }
}
