import Foundation

enum AppLanguage: String, CaseIterable {
    case system
    case zh
    case en

    func isChinese(preferredLanguages: [String] = Locale.preferredLanguages) -> Bool {
        switch self {
        case .zh:
            return true
        case .en:
            return false
        case .system:
            guard let first = preferredLanguages.first?.lowercased() else {
                return false
            }
            return first == "zh" || first.hasPrefix("zh-") || first.hasPrefix("zh_")
        }
    }

    static func fromStorage(_ raw: String?) -> AppLanguage {
        guard let raw, let language = AppLanguage(rawValue: raw) else {
            return .system
        }
        return language
    }
}

struct AppStrings: Equatable {
    let isChinese: Bool

    // Status bar
    let statusDisconnected: String
    let statusConnecting: String
    let statusWaitingForHost: String
    let statusError: String
    let defaultHostName: String
    let statusConnectedPrefix: String
    let statusConnectedE2EPrefix: String
    let transportLAN: String
    let transportRelayBadge: String

    // Home screen
    let editorPlaceholder: String
    let sending: String
    let cancel: String
    let promptReconnect: String
    let promptWaitingForHost: String
    let promptScanQr: String
    let sendToPc: String
    let sendShort: String
    let sendAndEnter: String
    let autoSendShort: String
    let remoteVoiceShort: String
    let clearInputLabel: String
    let editShortcutsLabel: String
    let scannerTitle: String
    let scannerAlignHint: String
    let invalidQrCode: String
    let cameraErrorPrefix: String
    let pastePairingLink: String
    let pasteLinkAlertTitle: String
    let pasteLinkPlaceholder: String
    let pasteLinkConfirm: String
    let invalidPairingLink: String

    // Input method tips
    let tipsTitle: String
    let tipsBody: String
    let tipsInstallHint: String
    let doubaoIme: String
    let wetypeIme: String

    // Remote & custom relay pairing confirmation
    let remoteAlertTitle: String
    let remoteAlertConfirm: String
    let remoteAlertBodyTemplate: String
    let customRelayAlertTitle: String
    let customRelayAlertConfirm: String
    let customRelayAlertBodyTemplate: String

    // Pairing validation errors
    let errUnsupportedVersion: String
    let errInvalidMode: String
    let errEmptyToken: String
    let errInvalidRelayKey: String
    let errInvalidUrl: String
    let errUnsupportedScheme: String
    let errCleartextRemote: String

    // Toasts
    let toastAuthExpired: String
    let toastEnterText: String
    let toastConnectFirst: String
    let toastSendInFlight: String
    let toastSendCancelled: String
    let toastSentToPc: String
    let toastSentWithEnter: String
    let toastSendFailedNotConnected: String
    let toastSendTimeout: String
    let toastSendFailedCheckConnection: String
    let toastSendFailedGeneric: String
    let toastAccessibilityPermissionRequired: String
    let toastSendQueueFull: String
    let toastPasterUnavailable: String
    let toastPairingCleared: String
    let toastSettingsReset: String
    let toastVersionCopied: String
    let toastRelayRateLimited: String
    let toastRelayQuotaExceeded: String
    let toastRelayMessageTooLarge: String
    let toastHostKeyUnsupported: String
    let toastInvalidKey: String

    // Shortcut bar & editor
    let sectionShortcutBar: String
    let showShortcutBarLabel: String
    let customizeShortcutsLabel: String
    let defaultShortcutOSLabel: String
    let shortcutEditorTitle: String
    let shortcutCurrentKeysHeader: String
    let shortcutCurrentKeysEmpty: String
    let shortcutRecommendedHeader: String
    let shortcutAddCustom: String
    let shortcutResetDefaults: String
    let shortcutResetConfirmTitle: String
    let shortcutResetConfirmBody: String
    let shortcutResetConfirmAction: String
    let customShortcutTitle: String
    let customShortcutModifiersLabel: String
    let customShortcutKeyLabel: String
    let customShortcutCustomLabelTitle: String
    let customShortcutCustomLabelPlaceholder: String
    let customShortcutPreviewLabel: String
    let customShortcutAddAction: String
    let keyCategoryControl: String
    let keyCategoryLetters: String
    let keyCategoryDigits: String
    let keyCategoryFunction: String
    let keyCategorySymbols: String

    // Settings sheet
    let settingsTitle: String
    let done: String
    let sectionAppearance: String
    let sectionGeneral: String
    let sectionConnection: String
    let sectionAbout: String
    let themeLabel: String
    let themeSystem: String
    let themeLight: String
    let themeDark: String
    let languageLabel: String
    let languageSystem: String
    let languageZh: String
    let languageEn: String
    let autoSendLabel: String
    let autoSendDelayLabel: String
    let hapticFeedbackLabel: String
    let keepScreenAwakeLabel: String
    let showInputTipsLabel: String
    let sendTimeoutLabel: String
    let activeTransportLabel: String
    let pairedServerLabel: String
    let notPaired: String
    let disconnectAndClear: String
    let disconnectConfirmTitle: String
    let disconnectConfirmBody: String
    let disconnectConfirmAction: String
    let resetDefaults: String
    let resetConfirmTitle: String
    let resetConfirmBody: String
    let resetConfirmAction: String
    let appVersionLabel: String
    let systemVersionLabel: String
    let tapToCopyHint: String
    let privacyPolicyLabel: String
    let termsOfUseLabel: String
    let supportLabel: String

    // Multi-host switcher & management
    let savedDevicesLabel: String
    let scanNewDevice: String
    let switchDeviceHint: String
    let renameDeviceTitle: String
    let renameDevicePlaceholder: String
    let save: String
    let rename: String
    let delete: String
    let deleteDeviceConfirmTitle: String
    let deleteDeviceConfirmBodyTemplate: String
    let toastDeviceRemoved: String
    let toastDeviceRenamed: String
    let capabilityLAN: String
    let capabilityRelay: String
    let capabilityLANRelay: String

    // Remote voice trigger (native dictation)
    let sectionRemoteVoice: String
    let remoteVoiceLabel: String
    let remoteVoiceEnabledLabel: String
    let remoteVoicePermissionLabel: String
    let remoteVoicePermissionReady: String
    let remoteVoicePermissionGrant: String
    let remoteVoicePermissionDenied: String
    let remoteVoiceOpenSettings: String
    let remoteVoiceLocaleLabel: String
    let remoteVoiceLocaleSystem: String
    let remoteVoiceFootnote: String
    let voiceStop: String
    let remoteVoiceToastSetupNeeded: String
    let voiceErrDisabled: String
    let voiceErrNotInForeground: String
    let voiceErrPermissionDenied: String
    let voiceErrSpeechUnavailable: String
    let voiceErrUnsupportedAction: String

    // Storage & Usage Stats
    let sectionStorage: String
    let storageCacheLabel: String
    let storageCacheHint: String
    let storageClearButton: String
    let storageClearConfirmTitle: String
    let storageClearConfirmBody: String
    let storageClearConfirmAction: String
    let toastCacheCleared: String
    let statsTitle: String
    let statsTotalCount: String
    let statsTotalChars: String
    let statsStreak: String
    let statsDaysUnit: String
    let statsTrend: String
    let statsRange7D: String
    let statsRange30D: String
    let statsActiveHours: String
    let statsPeakHourPrefix: String
    let statsDevices: String
    let statsEmpty: String
    let statsResetButton: String
    let statsResetConfirmTitle: String
    let statsResetConfirmBody: String
    let statsResetConfirmAction: String
    let toastStatsReset: String

    func statsPeakHour(_ hour: Int) -> String {
        String(format: "%@ %02d:00", statsPeakHourPrefix, hour)
    }

    func statusConnected(_ host: String?, isRelay: Bool = false) -> String {
        let trimmed = host?.trimmingCharacters(in: .whitespacesAndNewlines)
        let resolvedHost = (trimmed?.isEmpty == false) ? trimmed! : defaultHostName
        let prefix = isRelay ? statusConnectedE2EPrefix : statusConnectedPrefix
        return "\(prefix): \(resolvedHost)"
    }

    func deleteDeviceConfirmBody(_ name: String) -> String {
        deleteDeviceConfirmBodyTemplate.replacingOccurrences(of: "%NAME%", with: name)
    }

    func capabilityLabel(hasLAN: Bool, hasRelay: Bool) -> String {
        if hasLAN && hasRelay { return capabilityLANRelay }
        if hasRelay { return capabilityRelay }
        return capabilityLAN
    }

    func transportRelayDetail(_ host: String) -> String {
        "\(transportRelayBadge): \(host)"
    }

    func remoteAlertBody(_ host: String) -> String {
        remoteAlertBodyTemplate.replacingOccurrences(of: "%HOST%", with: host)
    }

    func customRelayAlertBody(_ host: String) -> String {
        customRelayAlertBodyTemplate.replacingOccurrences(of: "%HOST%", with: host)
    }

    func relayErrorToast(code: String, fallback: String?) -> String? {
        switch code {
        case "rate_limited":
            return toastRelayRateLimited
        case "quota_exceeded":
            return toastRelayQuotaExceeded
        case "message_too_large":
            return toastRelayMessageTooLarge
        case "peer_offline":
            return nil
        default:
            return fallback
        }
    }

    func cameraError(_ description: String) -> String {
        "\(cameraErrorPrefix): \(description)"
    }

    static func isAccessibilityPermissionError(code: String?, message: String?) -> Bool {
        if code == "accessibility_permission" {
            return true
        }
        guard let message else { return false }
        let lower = message.lowercased()
        return lower.contains("辅助功能")
            || lower.contains("assistive access")
            || lower.contains("not allowed to send keystrokes")
            || lower.contains("(1002)")
    }

    func ackErrorMessage(code: String?, fallbackMessage: String?) -> String {
        if Self.isAccessibilityPermissionError(code: code, message: fallbackMessage) {
            return toastAccessibilityPermissionRequired
        }
        switch code {
        case "queue_full":
            return toastSendQueueFull
        case "paster_unavailable":
            return toastPasterUnavailable
        case "invalid_key":
            return toastInvalidKey
        default:
            break
        }
        if let fallback = fallbackMessage?.trimmingCharacters(in: .whitespacesAndNewlines),
           !fallback.isEmpty {
            let lower = fallback.lowercased()
            if lower.contains("too many pending paste requests") {
                return toastSendQueueFull
            }
            if lower.contains("paster not initialized") {
                return toastPasterUnavailable
            }
            return fallback
        }
        return toastSendFailedGeneric
    }

    var privacyPolicyURL: URL {
        URL(string: isChinese ? "https://airvoice.yuler.cc/privacy/" : "https://airvoice.yuler.cc/en/privacy/")!
    }

    var termsOfUseURL: URL {
        URL(string: isChinese ? "https://airvoice.yuler.cc/terms/" : "https://airvoice.yuler.cc/en/terms/")!
    }

    var supportURL: URL {
        URL(string: isChinese ? "https://airvoice.yuler.cc/support/" : "https://airvoice.yuler.cc/en/support/")!
    }

    static func forLanguage(
        _ language: AppLanguage,
        preferredLanguages: [String] = Locale.preferredLanguages
    ) -> AppStrings {
        language.isChinese(preferredLanguages: preferredLanguages) ? .zh : .en
    }

    // Localized string tables (.zh, .en) live in AppStrings+Localizations.swift.
}
