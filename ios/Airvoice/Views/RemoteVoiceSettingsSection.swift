import Speech
import SwiftUI
import UIKit

/// Compact Settings section for PC-triggered native dictation (`SFSpeechRecognizer`).
struct RemoteVoiceSettingsSection: View {
    @ObservedObject var settings: AppSettings
    let speech: SpeechRecognizing
    let theme: AppTheme

    @Environment(\.scenePhase) private var scenePhase
    @State private var permissionStatus: SpeechPermissionStatus = .notDetermined
    @State private var isRequestingPermission = false

    private var strings: AppStrings { settings.strings }

    private static let curatedLocales: [(id: String, label: String)] = [
        ("zh-CN", "中文（简体）"),
        ("zh-TW", "中文（繁體）"),
        ("en-US", "English (US)"),
        ("en-GB", "English (UK)"),
        ("ja-JP", "日本語"),
        ("ko-KR", "한국어"),
    ]

    private var availableLocales: [(id: String, label: String)] {
        let supported = Set(SFSpeechRecognizer.supportedLocales().map { $0.identifier.replacingOccurrences(of: "_", with: "-") })
        if supported.isEmpty {
            return Self.curatedLocales
        }
        return Self.curatedLocales.filter { supported.contains($0.id) }
    }

    private var selectedLocaleLabel: String {
        let current = settings.speechLocaleIdentifier
        if current.isEmpty {
            return strings.remoteVoiceLocaleSystem
        }
        if let match = Self.curatedLocales.first(where: { $0.id == current }) {
            return match.label
        }
        return Locale.current.localizedString(forIdentifier: current) ?? current
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(strings.sectionRemoteVoice)
                .font(.caption.weight(.medium))
                .foregroundStyle(theme.secondaryText)
                .padding(.horizontal, 4)

            VStack(spacing: 0) {
                Toggle(isOn: $settings.remoteVoiceTriggerEnabled) {
                    Text(strings.remoteVoiceEnabledLabel)
                        .font(.subheadline)
                        .foregroundStyle(theme.primaryText)
                }
                .tint(theme.accent)
                .padding(.horizontal, 14)
                .padding(.vertical, 10)

                if settings.remoteVoiceTriggerEnabled {
                    sectionDivider
                    permissionRow

                    sectionDivider
                    localeRow
                }
            }
            .background(theme.secondaryBackground)
            .clipShape(RoundedRectangle(cornerRadius: 12))
            .overlay(
                RoundedRectangle(cornerRadius: 12)
                    .stroke(theme.border, lineWidth: 1)
            )

            Text(strings.remoteVoiceFootnote)
                .font(.caption)
                .foregroundStyle(theme.secondaryText)
                .padding(.horizontal, 4)
        }
        .onAppear {
            refreshPermissionStatus()
        }
        .onChange(of: scenePhase) { _, newPhase in
            if newPhase == .active {
                refreshPermissionStatus()
            }
        }
        .onChange(of: settings.remoteVoiceTriggerEnabled) { _, enabled in
            refreshPermissionStatus()
            if enabled && permissionStatus == .notDetermined {
                requestPermissions()
            }
        }
    }

    private var permissionRow: some View {
        HStack(spacing: 8) {
            Text(strings.remoteVoicePermissionLabel)
                .font(.subheadline)
                .foregroundStyle(theme.primaryText)

            Spacer(minLength: 8)

            switch permissionStatus {
            case .authorized:
                HStack(spacing: 6) {
                    Circle()
                        .fill(theme.statusBarConnected)
                        .frame(width: 7, height: 7)
                    Text(strings.remoteVoicePermissionReady)
                        .font(.caption.weight(.medium))
                        .foregroundStyle(theme.statusBarConnected)
                }

            case .notDetermined:
                Button {
                    requestPermissions()
                } label: {
                    Text(strings.remoteVoicePermissionGrant)
                        .font(.caption.weight(.semibold))
                        .foregroundStyle(theme.accent)
                }
                .buttonStyle(.plain)
                .disabled(isRequestingPermission)

            case .denied:
                HStack(spacing: 8) {
                    HStack(spacing: 5) {
                        Circle()
                            .fill(theme.statusBarError)
                            .frame(width: 7, height: 7)
                        Text(strings.remoteVoicePermissionDenied)
                            .font(.caption.weight(.medium))
                            .foregroundStyle(theme.statusBarError)
                    }

                    Button {
                        if let url = URL(string: UIApplication.openSettingsURLString) {
                            UIApplication.shared.open(url)
                        }
                    } label: {
                        Text(strings.remoteVoiceOpenSettings)
                            .font(.caption.weight(.semibold))
                            .foregroundStyle(theme.accent)
                    }
                    .buttonStyle(.plain)
                }
            }
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 12)
    }

    private var localeRow: some View {
        HStack(spacing: 8) {
            Text(strings.remoteVoiceLocaleLabel)
                .font(.subheadline)
                .foregroundStyle(theme.primaryText)

            Spacer(minLength: 8)

            Menu {
                Button {
                    settings.speechLocaleIdentifier = ""
                } label: {
                    if settings.speechLocaleIdentifier.isEmpty {
                        Label(strings.remoteVoiceLocaleSystem, systemImage: "checkmark")
                    } else {
                        Text(strings.remoteVoiceLocaleSystem)
                    }
                }

                Divider()

                ForEach(availableLocales, id: \.id) { item in
                    Button {
                        settings.speechLocaleIdentifier = item.id
                    } label: {
                        if settings.speechLocaleIdentifier == item.id {
                            Label(item.label, systemImage: "checkmark")
                        } else {
                            Text(item.label)
                        }
                    }
                }
            } label: {
                HStack(spacing: 4) {
                    Text(selectedLocaleLabel)
                        .font(.subheadline)
                        .foregroundStyle(theme.secondaryText)
                        .lineLimit(1)
                    Image(systemName: "chevron.up.chevron.down")
                        .font(.system(size: 11, weight: .semibold))
                        .foregroundStyle(theme.secondaryText)
                }
            }
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 12)
    }

    private var sectionDivider: some View {
        Rectangle()
            .fill(theme.border)
            .frame(height: 1)
            .padding(.horizontal, 14)
    }

    private func refreshPermissionStatus() {
        permissionStatus = speech.permissionStatus
    }

    private func requestPermissions() {
        guard !isRequestingPermission else { return }
        isRequestingPermission = true
        Task { @MainActor in
            _ = await speech.requestPermissions()
            isRequestingPermission = false
            refreshPermissionStatus()
        }
    }
}
