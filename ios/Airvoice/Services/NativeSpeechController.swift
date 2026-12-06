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

@MainActor
final class NativeSpeechController: SpeechRecognizing {
    private let finalResultTimeoutNanoseconds: UInt64

    private var audioEngine: AVAudioEngine?
    private var recognitionRequest: SFSpeechAudioBufferRecognitionRequest?
    private var recognitionTask: SFSpeechRecognitionTask?
    private var activeSessionID: UUID?
    private var latestTranscript: String?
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

        let request = SFSpeechAudioBufferRecognitionRequest()
        request.shouldReportPartialResults = true
        request.addsPunctuation = true
        if recognizer.supportsOnDeviceRecognition {
            request.requiresOnDeviceRecognition = true
        }

        let engine = AVAudioEngine()
        let inputNode = engine.inputNode
        let format = inputNode.outputFormat(forBus: 0)
        inputNode.removeTap(onBus: 0)
        inputNode.installTap(onBus: 0, bufferSize: 1024, format: format) { buffer, _ in
            request.append(buffer)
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
        self.recognitionRequest = request
        self.latestTranscript = nil
        self.isListening = true

        self.recognitionTask = recognizer.recognitionTask(with: request) { [weak self] result, error in
            let transcript = result?.bestTranscription.formattedString
            let isFinal = result?.isFinal ?? false

            Task { @MainActor [weak self] in
                guard let self, self.activeSessionID == sessionID else { return }

                if let transcript {
                    self.latestTranscript = transcript
                    if isFinal {
                        if self.stopCompletion != nil {
                            self.finishStop(with: transcript)
                            return
                        }
                        onPartialResult(transcript)
                        self.tearDownSession()
                        return
                    }
                    if self.isListening {
                        onPartialResult(transcript)
                    }
                }

                if let error {
                    if self.stopCompletion != nil {
                        self.finishStop(with: self.latestTranscript)
                        return
                    }
                    self.tearDownSession()
                    onError(error)
                }
            }
        }
    }

    func stop(completion: @escaping (String?) -> Void) {
        guard isListening || recognitionTask != nil else {
            completion(nil)
            return
        }

        isListening = false
        stopAudioEngine()
        recognitionRequest?.endAudio()

        guard recognitionTask != nil else {
            let transcript = latestTranscript
            tearDownSession()
            completion(transcript)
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
            self.finishStop(with: self.latestTranscript)
        }
    }

    func cancel() {
        stopCompletion = nil
        tearDownSession()
    }

    // MARK: - Helpers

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
        activeSessionID = nil
        isListening = false
        stopAudioEngine()
        recognitionRequest?.endAudio()
        recognitionRequest = nil
        recognitionTask?.cancel()
        recognitionTask = nil
        latestTranscript = nil
    }

    static func resolveLocale(_ identifier: String?) -> Locale {
        if let trimmed = identifier?.trimmingCharacters(in: .whitespacesAndNewlines),
           !trimmed.isEmpty {
            return Locale(identifier: trimmed)
        }
        return Locale.current
    }
}
