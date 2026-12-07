import Foundation
import UIKit

// Remote PC-triggered native dictation state machine for HomeViewModel.
extension HomeViewModel {
    func handleScenePhaseChange(isActive: Bool) {
        isSceneActive = isActive
        if !isActive && isVoiceListening {
            cancelVoiceDictation()
        }
    }

    func handleVoiceCommand(
        _ command: VoiceCommand,
        connection: ConnectionManager,
        autoSend: AutoSendController
    ) {
        let strings = settings.strings

        guard let action = command.parsedAction else {
            connection.sendVoiceAck(.failure(
                id: command.id,
                code: .unsupported,
                message: strings.voiceErrUnsupportedAction
            ))
            return
        }

        let resolvedAction: VoiceAction
        switch action {
        case .toggle:
            resolvedAction = isVoiceListening ? .stop : .start
        case .start:
            resolvedAction = .start
        case .stop:
            resolvedAction = .stop
        }

        switch resolvedAction {
        case .start:
            startRemoteVoiceDictation(commandId: command.id, connection: connection, autoSend: autoSend)
        case .stop:
            stopRemoteVoiceDictation(commandId: command.id, connection: connection, autoSend: autoSend)
        case .toggle:
            break
        }
    }

    func stopVoiceDictationLocally(autoSend: AutoSendController) {
        guard isVoiceListening else { return }
        autoSend.cancelCountdown()
        isVoiceListening = false
        let base = dictationBaseText
        dictationBaseText = ""

        speech.stop { [weak self, weak autoSend] finalTranscript in
            guard let self else { return }
            if let finalTranscript, !finalTranscript.isEmpty {
                self.text = Self.combineDictationText(base: base, transcript: finalTranscript)
            }
            if !self.text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty {
                autoSend?.sendNow(self.text)
            }
        }
    }

    func cancelVoiceDictation() {
        if isVoiceListening || speech.isListening {
            speech.cancel()
        }
        isVoiceListening = false
        dictationBaseText = ""
    }

    // MARK: - Private

    private func startRemoteVoiceDictation(
        commandId: String,
        connection: ConnectionManager,
        autoSend: AutoSendController
    ) {
        let strings = settings.strings

        if isVoiceListening {
            connection.sendVoiceAck(.success(id: commandId, state: .listening))
            return
        }

        guard settings.remoteVoiceTriggerEnabled else {
            connection.sendVoiceAck(.failure(
                id: commandId,
                code: .unsupported,
                message: strings.voiceErrDisabled
            ))
            return
        }

        guard isSceneActive else {
            connection.sendVoiceAck(.failure(
                id: commandId,
                code: .appNotInForeground,
                message: strings.voiceErrNotInForeground
            ))
            return
        }

        guard speech.permissionStatus == .authorized else {
            connection.sendVoiceAck(.failure(
                id: commandId,
                code: .permissionDenied,
                message: strings.voiceErrPermissionDenied
            ))
            return
        }

        let localeIdentifier = settings.speechLocaleIdentifier.isEmpty ? nil : settings.speechLocaleIdentifier
        guard speech.isRecognizerAvailable(localeIdentifier: localeIdentifier) else {
            connection.sendVoiceAck(.failure(
                id: commandId,
                code: .speechUnavailable,
                message: strings.voiceErrSpeechUnavailable
            ))
            return
        }

        dictationBaseText = text

        do {
            try speech.start(
                localeIdentifier: localeIdentifier,
                onPartialResult: { [weak self, weak autoSend] partial in
                    guard let self, self.isVoiceListening else { return }
                    let updated = Self.combineDictationText(base: self.dictationBaseText, transcript: partial)
                    self.text = updated
                    autoSend?.textDidChange(updated)
                },
                onError: { [weak self] _ in
                    guard let self else { return }
                    self.isVoiceListening = false
                    self.dictationBaseText = ""
                }
            )
        } catch SpeechStartError.permissionDenied {
            dictationBaseText = ""
            connection.sendVoiceAck(.failure(
                id: commandId,
                code: .permissionDenied,
                message: strings.voiceErrPermissionDenied
            ))
            return
        } catch SpeechStartError.speechUnavailable {
            dictationBaseText = ""
            connection.sendVoiceAck(.failure(
                id: commandId,
                code: .speechUnavailable,
                message: strings.voiceErrSpeechUnavailable
            ))
            return
        } catch {
            dictationBaseText = ""
            connection.sendVoiceAck(.failure(
                id: commandId,
                code: .speechUnavailable,
                message: error.localizedDescription
            ))
            return
        }

        isVoiceListening = true
        if settings.hapticFeedbackEnabled {
            UIImpactFeedbackGenerator(style: .light).impactOccurred()
        }
        connection.sendVoiceAck(.success(id: commandId, state: .listening))
    }

    private func stopRemoteVoiceDictation(
        commandId: String,
        connection: ConnectionManager,
        autoSend: AutoSendController
    ) {
        guard isVoiceListening else {
            connection.sendVoiceAck(.success(id: commandId, state: .stopped))
            return
        }

        autoSend.cancelCountdown()
        isVoiceListening = false
        let base = dictationBaseText
        dictationBaseText = ""

        speech.stop { [weak self, weak connection, weak autoSend] finalTranscript in
            guard let self else { return }
            if let finalTranscript, !finalTranscript.isEmpty {
                self.text = Self.combineDictationText(base: base, transcript: finalTranscript)
            }
            if !self.text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty {
                autoSend?.sendNow(self.text)
            }
            connection?.sendVoiceAck(.success(id: commandId, state: .stopped))
        }
    }

    /// Toggles PC-triggered remote voice input from the home screen quick button.
    func toggleRemoteVoiceTrigger(autoSend: AutoSendController) {
        let next = !settings.remoteVoiceTriggerEnabled
        settings.remoteVoiceTriggerEnabled = next
        if !next {
            if isVoiceListening {
                stopVoiceDictationLocally(autoSend: autoSend)
            }
            return
        }
        if speech.permissionStatus != .authorized {
            showToast(settings.strings.remoteVoiceToastSetupNeeded, isError: false)
        }
    }

    static func combineDictationText(base: String, transcript: String) -> String {
        if base.isEmpty { return transcript }
        if transcript.isEmpty { return base }
        return base + transcript
    }
}
