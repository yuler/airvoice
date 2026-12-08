import AVFoundation
import Foundation
import Speech

enum SpeechPermissionStatus: Equatable {
    case authorized
    case notDetermined
    case denied
}

enum SpeechStartError: Error, Equatable {
    case permissionDenied
    case speechUnavailable
    case audioEngineFailed(String)
}

/// Accumulates `SFSpeechRecognizer` partial and final transcripts across pauses
/// and utterance resets so previously spoken text is never overwritten.
struct SpeechTranscriptAccumulator {
    static let pauseResetThresholdSeconds: TimeInterval = 0.8

    private(set) var committedText = ""
    private(set) var currentSegment = ""
    private var currentSegmentFirstTimestamp: TimeInterval?
    private var currentSegmentLastEndTime: TimeInterval?
    private var lastNonEmptyUpdateAt: TimeInterval?

    var fullTranscript: String {
        Self.join(committedText, currentSegment)
    }

    mutating func reset() {
        committedText = ""
        currentSegment = ""
        currentSegmentFirstTimestamp = nil
        currentSegmentLastEndTime = nil
        lastNonEmptyUpdateAt = nil
    }

    @discardableResult
    mutating func commitCurrentSegment() -> String {
        if !currentSegment.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty {
            committedText = Self.join(committedText, currentSegment)
        }
        currentSegment = ""
        currentSegmentFirstTimestamp = nil
        currentSegmentLastEndTime = nil
        lastNonEmptyUpdateAt = nil
        return fullTranscript
    }

    @discardableResult
    mutating func ingest(
        transcript: String,
        isFinal: Bool,
        firstSegmentTimestamp: TimeInterval? = nil,
        lastSegmentEndTime: TimeInterval? = nil,
        now: TimeInterval
    ) -> String {
        let trimmed = transcript.trimmingCharacters(in: .whitespacesAndNewlines)

        if isFinal {
            if !trimmed.isEmpty {
                if !currentSegment.isEmpty,
                   shouldCommitBeforeReplacing(
                       incoming: transcript,
                       firstSegmentTimestamp: firstSegmentTimestamp,
                       now: now
                   ) {
                    commitCurrentSegment()
                }
                committedText = Self.join(committedText, transcript)
            } else {
                commitCurrentSegment()
            }
            currentSegment = ""
            currentSegmentFirstTimestamp = nil
            currentSegmentLastEndTime = nil
            lastNonEmptyUpdateAt = nil
            return fullTranscript
        }

        if trimmed.isEmpty {
            if !currentSegment.isEmpty {
                commitCurrentSegment()
            }
            return fullTranscript
        }

        if !currentSegment.isEmpty,
           shouldCommitBeforeReplacing(
               incoming: transcript,
               firstSegmentTimestamp: firstSegmentTimestamp,
               now: now
           ) {
            commitCurrentSegment()
        }

        currentSegment = transcript
        if let first = firstSegmentTimestamp, first > 0 {
            currentSegmentFirstTimestamp = first
        }
        if let lastEnd = lastSegmentEndTime, lastEnd > 0 {
            currentSegmentLastEndTime = lastEnd
        }
        lastNonEmptyUpdateAt = now
        return fullTranscript
    }

    static func join(_ lhs: String, _ rhs: String) -> String {
        if lhs.isEmpty { return rhs }
        if rhs.isEmpty { return lhs }
        if lhs.last?.isWhitespace == true || rhs.first?.isWhitespace == true {
            return lhs + rhs
        }
        if needsSpaceBetween(lhs.last, rhs.first) {
            return lhs + " " + rhs
        }
        return lhs + rhs
    }

    private func shouldCommitBeforeReplacing(
        incoming: String,
        firstSegmentTimestamp: TimeInterval?,
        now: TimeInterval
    ) -> Bool {
        if let prevFirst = currentSegmentFirstTimestamp,
           let prevLastEnd = currentSegmentLastEndTime,
           let newFirst = firstSegmentTimestamp,
           newFirst > 0,
           newFirst > prevFirst + 0.5,
           newFirst >= prevLastEnd - 0.15 {
            return true
        }

        let prev = Self.normalizedCore(currentSegment)
        let next = Self.normalizedCore(incoming)
        guard !prev.isEmpty, !next.isEmpty else { return false }
        if next.hasPrefix(prev) {
            return false
        }

        let sharedPrefix = Self.commonPrefixCount(prev, next)
        // CJK numerals (两千…) are Character.isNumber in Swift, so detect
        // ASCII↔non-ASCII numeric rewrites instead of "next has digits, prev doesn't".
        let isDigitFormat = Self.isNumberFormatRewrite(prev, next)
        let elapsed = lastNonEmptyUpdateAt.map { now - $0 } ?? 0

        if elapsed >= Self.pauseResetThresholdSeconds {
            if sharedPrefix == 0 && !isDigitFormat {
                return true
            }
            if next.count * 2 <= prev.count && !isDigitFormat {
                return true
            }
        }

        // Catch resets that arrive shortly after a trailing-punctuation update
        // without a long callback gap.
        if !isDigitFormat && prev.count >= 4 && next.count * 2 <= prev.count {
            if sharedPrefix == 0 || (prev.count - next.count >= 3) {
                return true
            }
        }

        return false
    }

    /// True when ASR rewrites the same number between ASCII digits and
    /// non-ASCII numeric characters (e.g. `两千零二十六` ↔ `2026`).
    private static func isNumberFormatRewrite(_ prev: String, _ next: String) -> Bool {
        func isASCIIDigitString(_ text: String) -> Bool {
            !text.isEmpty && text.allSatisfy { $0.isASCII && $0.isNumber }
        }
        func isNonASCIINumericString(_ text: String) -> Bool {
            !text.isEmpty
                && text.contains(where: { !$0.isASCII })
                && text.allSatisfy(\.isNumber)
        }
        return (isASCIIDigitString(next) && isNonASCIINumericString(prev))
            || (isASCIIDigitString(prev) && isNonASCIINumericString(next))
    }

    private static func normalizedCore(_ text: String) -> String {
        text
            .trimmingCharacters(in: .whitespacesAndNewlines)
            .trimmingCharacters(in: .punctuationCharacters)
            .lowercased()
    }

    private static func commonPrefixCount(_ lhs: String, _ rhs: String) -> Int {
        zip(lhs, rhs).prefix { $0 == $1 }.count
    }

    private static func needsSpaceBetween(_ left: Character?, _ right: Character?) -> Bool {
        guard let left, let right else { return false }
        let leftIsASCIIWordOrPunct = left.isASCII && (left.isLetter || left.isNumber || ",.!?;:".contains(left))
        let rightIsASCIIWord = right.isASCII && (right.isLetter || right.isNumber)
        return leftIsASCIIWordOrPunct && rightIsASCIIWord
    }
}

@MainActor
protocol SpeechRecognizing: AnyObject {
    var isListening: Bool { get }
    var permissionStatus: SpeechPermissionStatus { get }
    func isRecognizerAvailable(localeIdentifier: String?) -> Bool
    func requestPermissions() async -> Bool
    func start(
        localeIdentifier: String?,
        onPartialResult: @escaping (String) -> Void,
        onError: @escaping (Error) -> Void
    ) throws
    func stop(completion: @escaping (String?) -> Void)
    func cancel()
}

private final class ActiveSpeechRequestBox: @unchecked Sendable {
    private let lock = NSLock()
    private var request: SFSpeechAudioBufferRecognitionRequest?

    func set(_ newRequest: SFSpeechAudioBufferRecognitionRequest?) {
        lock.lock()
        request = newRequest
        lock.unlock()
    }

    func append(_ buffer: AVAudioPCMBuffer) {
        lock.lock()
        let current = request
        lock.unlock()
        current?.append(buffer)
    }
}

@MainActor
final class NativeSpeechController: SpeechRecognizing {
    private let finalResultTimeoutNanoseconds: UInt64
    private let activeRequestBox = ActiveSpeechRequestBox()

    private var audioEngine: AVAudioEngine?
    private var activeRecognizer: SFSpeechRecognizer?
    private var recognitionRequest: SFSpeechAudioBufferRecognitionRequest?
    private var recognitionTask: SFSpeechRecognitionTask?
    private var activeSessionID: UUID?
    private var activeTaskID: UUID?
    private var accumulator = SpeechTranscriptAccumulator()
    private var onPartialResultCallback: ((String) -> Void)?
    private var onErrorCallback: ((Error) -> Void)?
    private var stopCompletion: ((String?) -> Void)?
    private var stopTimeoutTask: Task<Void, Never>?

    private(set) var isListening = false

    init(finalResultTimeoutNanoseconds: UInt64 = 300_000_000) {
        self.finalResultTimeoutNanoseconds = finalResultTimeoutNanoseconds
    }

    var permissionStatus: SpeechPermissionStatus {
        let micStatus = AVAudioApplication.shared.recordPermission
        let speechStatus = SFSpeechRecognizer.authorizationStatus()

        if micStatus == .granted && speechStatus == .authorized {
            return .authorized
        }
        if micStatus == .denied || speechStatus == .denied || speechStatus == .restricted {
            return .denied
        }
        return .notDetermined
    }

    func isRecognizerAvailable(localeIdentifier: String?) -> Bool {
        let locale = Self.resolveLocale(localeIdentifier)
        guard let recognizer = SFSpeechRecognizer(locale: locale) else {
            return false
        }
        return recognizer.isAvailable
    }

    func requestPermissions() async -> Bool {
        let micGranted: Bool
        switch AVAudioApplication.shared.recordPermission {
        case .granted:
            micGranted = true
        case .undetermined:
            micGranted = await AVAudioApplication.requestRecordPermission()
        case .denied:
            micGranted = false
        @unknown default:
            micGranted = false
        }

        guard micGranted else { return false }

        let speechStatus = SFSpeechRecognizer.authorizationStatus()
        switch speechStatus {
        case .authorized:
            return true
        case .notDetermined:
            let grantedStatus = await withCheckedContinuation { continuation in
                SFSpeechRecognizer.requestAuthorization { status in
                    continuation.resume(returning: status)
                }
            }
            return grantedStatus == .authorized
        default:
            return false
        }
    }

    func start(
        localeIdentifier: String?,
        onPartialResult: @escaping (String) -> Void,
        onError: @escaping (Error) -> Void
    ) throws {
        guard permissionStatus == .authorized else {
            throw SpeechStartError.permissionDenied
        }

        let locale = Self.resolveLocale(localeIdentifier)
        guard let recognizer = SFSpeechRecognizer(locale: locale), recognizer.isAvailable else {
            throw SpeechStartError.speechUnavailable
        }

        cancel()

        let audioSession = AVAudioSession.sharedInstance()
        do {
            try audioSession.setCategory(.record, mode: .measurement, options: .duckOthers)
            try audioSession.setActive(true, options: .notifyOthersOnDeactivation)
        } catch {
            throw SpeechStartError.audioEngineFailed(error.localizedDescription)
        }

        let engine = AVAudioEngine()
        let inputNode = engine.inputNode
        let format = inputNode.outputFormat(forBus: 0)
        let requestBox = activeRequestBox
        inputNode.removeTap(onBus: 0)
        inputNode.installTap(onBus: 0, bufferSize: 1024, format: format) { buffer, _ in
            requestBox.append(buffer)
        }

        engine.prepare()
        do {
            try engine.start()
        } catch {
            inputNode.removeTap(onBus: 0)
            try? audioSession.setActive(false, options: .notifyOthersOnDeactivation)
            throw SpeechStartError.audioEngineFailed(error.localizedDescription)
        }

        let sessionID = UUID()
        self.activeSessionID = sessionID
        self.audioEngine = engine
        self.activeRecognizer = recognizer
        self.accumulator.reset()
        self.onPartialResultCallback = onPartialResult
        self.onErrorCallback = onError
        self.isListening = true

        startRecognitionTask(sessionID: sessionID, recognizer: recognizer)
    }

    func stop(completion: @escaping (String?) -> Void) {
        guard isListening || recognitionTask != nil else {
            completion(nil)
            return
        }

        isListening = false
        activeRequestBox.set(nil)
        stopAudioEngine()
        recognitionRequest?.endAudio()

        guard recognitionTask != nil else {
            let transcript = accumulator.commitCurrentSegment()
            tearDownSession()
            completion(transcript.isEmpty ? nil : transcript)
            return
        }

        stopCompletion = completion
        let sessionID = activeSessionID
        let timeoutNs = finalResultTimeoutNanoseconds

        stopTimeoutTask?.cancel()
        stopTimeoutTask = Task { @MainActor [weak self] in
            do {
                try await Task.sleep(nanoseconds: timeoutNs)
            } catch {
                return
            }
            guard !Task.isCancelled, let self, self.activeSessionID == sessionID else { return }
            let transcript = self.accumulator.commitCurrentSegment()
            self.finishStop(with: transcript.isEmpty ? nil : transcript)
        }
    }

    func cancel() {
        stopCompletion = nil
        tearDownSession()
    }

    // MARK: - Helpers

    private func startRecognitionTask(sessionID: UUID, recognizer: SFSpeechRecognizer) {
        recognitionRequest?.endAudio()
        recognitionTask?.cancel()

        let request = SFSpeechAudioBufferRecognitionRequest()
        request.shouldReportPartialResults = true
        request.addsPunctuation = true
        if recognizer.supportsOnDeviceRecognition {
            request.requiresOnDeviceRecognition = true
        }

        let taskID = UUID()
        self.activeTaskID = taskID
        self.recognitionRequest = request
        self.activeRequestBox.set(request)

        self.recognitionTask = recognizer.recognitionTask(with: request) { [weak self] result, error in
            let transcription = result?.bestTranscription
            let transcript = transcription?.formattedString
            let isFinal = result?.isFinal ?? false
            let firstSegmentTimestamp = transcription?.segments.first?.timestamp
            let lastSegmentEndTime = transcription?.segments.last.map { $0.timestamp + $0.duration }
            let now = ProcessInfo.processInfo.systemUptime

            Task { @MainActor [weak self] in
                guard let self,
                      self.activeSessionID == sessionID,
                      self.activeTaskID == taskID else { return }

                if let transcript {
                    let combined = self.accumulator.ingest(
                        transcript: transcript,
                        isFinal: isFinal,
                        firstSegmentTimestamp: firstSegmentTimestamp,
                        lastSegmentEndTime: lastSegmentEndTime,
                        now: now
                    )

                    if isFinal {
                        if self.stopCompletion != nil {
                            self.finishStop(with: combined.isEmpty ? nil : combined)
                            return
                        }
                        if self.isListening {
                            if !combined.isEmpty {
                                self.onPartialResultCallback?(combined)
                            }
                            if let activeRecognizer = self.activeRecognizer {
                                self.startRecognitionTask(sessionID: sessionID, recognizer: activeRecognizer)
                            }
                            return
                        }
                    }

                    if self.isListening && !combined.isEmpty {
                        self.onPartialResultCallback?(combined)
                    }
                }

                if let error {
                    if self.stopCompletion != nil {
                        let fallback = self.accumulator.commitCurrentSegment()
                        self.finishStop(with: fallback.isEmpty ? nil : fallback)
                        return
                    }
                    if self.isListening,
                       Self.isRecoverableSilenceError(error),
                       let activeRecognizer = self.activeRecognizer {
                        self.accumulator.commitCurrentSegment()
                        self.startRecognitionTask(sessionID: sessionID, recognizer: activeRecognizer)
                        return
                    }
                    let onError = self.onErrorCallback
                    self.tearDownSession()
                    onError?(error)
                }
            }
        }
    }

    private static func isRecoverableSilenceError(_ error: Error) -> Bool {
        let nsError = error as NSError
        return nsError.domain == "kAFAssistantErrorDomain" && (nsError.code == 1110 || nsError.code == 203)
    }

    private func finishStop(with transcript: String?) {
        let completion = stopCompletion
        stopCompletion = nil
        tearDownSession()
        completion?(transcript)
    }

    private func stopAudioEngine() {
        if let engine = audioEngine {
            engine.stop()
            engine.inputNode.removeTap(onBus: 0)
            audioEngine = nil
        }
        try? AVAudioSession.sharedInstance().setActive(false, options: .notifyOthersOnDeactivation)
    }

    private func tearDownSession() {
        stopTimeoutTask?.cancel()
        stopTimeoutTask = nil
        activeRequestBox.set(nil)
        activeSessionID = nil
        activeTaskID = nil
        isListening = false
        stopAudioEngine()
        recognitionRequest?.endAudio()
        recognitionRequest = nil
        recognitionTask?.cancel()
        recognitionTask = nil
        activeRecognizer = nil
        onPartialResultCallback = nil
        onErrorCallback = nil
        accumulator.reset()
    }

    static func resolveLocale(_ identifier: String?) -> Locale {
        if let trimmed = identifier?.trimmingCharacters(in: .whitespacesAndNewlines),
           !trimmed.isEmpty {
            return Locale(identifier: trimmed)
        }
        return Locale.current
    }
}
