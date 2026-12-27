import SwiftUI
import UIKit

struct SettingsSheetView: View {
    @ObservedObject var settings: AppSettings
    @ObservedObject var connection: ConnectionManager
    @ObservedObject var shortcutStore: ShortcutStore = .shared
    let speech: SpeechRecognizing
    let theme: AppTheme
    let onSwitchHost: (String) -> Void
    let onRemoveHost: (String) -> Void
    let onSettingsReset: () -> Void

    @Environment(\.dismiss) private var dismiss

    @State private var renamingHost: PairedHost?
    @State private var renameDraft = ""
    @State private var deletingHost: PairedHost?
    @State private var showResetConfirm = false
    @State private var showClearCacheConfirm = false
    @State private var cacheBytes: Int64 = 0
    @State private var showShortcutEditor = false
    @State private var toastMessage: String?
    @State private var isToastError = false

    private var strings: AppStrings { settings.strings }

    private var appVersion: String {
        Bundle.main.infoDictionary?["CFBundleShortVersionString"] as? String ?? "0.0.0"
    }

    private var systemVersion: String {
        "\(UIDevice.current.systemName) \(UIDevice.current.systemVersion)"
    }

    var body: some View {
        NavigationStack {
            ZStack {
                theme.background.ignoresSafeArea()

                ScrollView {
                    VStack(spacing: 20) {
                        appearanceSection
                        generalSection
                        RemoteVoiceSettingsSection(settings: settings, speech: speech, theme: theme)
                        shortcutBarSection
                        connectionSection
                        storageSection
                        aboutSection
                    }
                    .padding(.horizontal, 20)
                    .padding(.top, 12)
                    .padding(.bottom, 28)
                }
            }
            .navigationTitle(strings.settingsTitle)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .confirmationAction) {
                    Button(strings.done) {
                        dismiss()
                    }
                    .fontWeight(.semibold)
                    .foregroundStyle(theme.accent)
                }
            }
            .toast(message: $toastMessage, isError: $isToastError, theme: theme)
            .alert(
                strings.renameDeviceTitle,
                isPresented: Binding(
                    get: { renamingHost != nil },
                    set: { if !$0 { renamingHost = nil } }
                ),
                presenting: renamingHost
            ) { target in
                TextField(strings.renameDevicePlaceholder, text: $renameDraft)
                Button(strings.cancel, role: .cancel) {
                    renamingHost = nil
                }
                Button(strings.save) {
                    connection.renameHost(id: target.id, to: renameDraft)
                    renamingHost = nil
                    showLocalToast(strings.toastDeviceRenamed)
                }
            }
            .alert(
                strings.deleteDeviceConfirmTitle,
                isPresented: Binding(
                    get: { deletingHost != nil },
                    set: { if !$0 { deletingHost = nil } }
                ),
                presenting: deletingHost
            ) { target in
                Button(strings.cancel, role: .cancel) {
                    deletingHost = nil
                }
                Button(strings.delete, role: .destructive) {
                    onRemoveHost(target.id)
                    deletingHost = nil
                    showLocalToast(strings.toastDeviceRemoved)
                }
            } message: { target in
                Text(strings.deleteDeviceConfirmBody(target.displayName))
            }
            .alert(strings.resetConfirmTitle, isPresented: $showResetConfirm) {
                Button(strings.cancel, role: .cancel) {}
                Button(strings.resetConfirmAction) {
                    settings.resetToDefaults()
                    onSettingsReset()
                    showLocalToast(settings.strings.toastSettingsReset)
                }
            } message: {
                Text(strings.resetConfirmBody)
            }
            .sheet(isPresented: $showShortcutEditor) {
                ShortcutEditorSheetView(
                    store: shortcutStore,
                    initialOS: connection.hostOS ?? settings.defaultShortcutOS,
                    settings: settings,
                    theme: theme
                )
            }
            .alert(strings.storageClearConfirmTitle, isPresented: $showClearCacheConfirm) {
                Button(strings.cancel, role: .cancel) {}
                Button(strings.storageClearConfirmAction, role: .destructive) {
                    CacheStorageManager.clearCaches()
                    cacheBytes = CacheStorageManager.clearableBytes()
                    showLocalToast(strings.toastCacheCleared)
                }
            } message: {
                Text(strings.storageClearConfirmBody)
            }
            .onAppear {
                cacheBytes = CacheStorageManager.clearableBytes()
            }
        }
        .preferredColorScheme(settings.themeMode.preferredColorScheme)
        .presentationDetents([.large])
        .presentationDragIndicator(.visible)
    }

    // MARK: - Sections

    private var appearanceSection: some View {
        SettingsSectionCard(title: strings.sectionAppearance, theme: theme) {
            SettingsLabelledControl(label: strings.themeLabel, theme: theme) {
                SettingsIconSegmentedControl(
                    options: [
                        (ThemeMode.system, "circle.lefthalf.filled", strings.themeSystem),
                        (ThemeMode.light, "sun.max", strings.themeLight),
                        (ThemeMode.dark, "moon.fill", strings.themeDark),
                    ],
                    selected: settings.themeMode,
                    theme: theme
                ) { mode in
                    settings.themeMode = mode
                }
            }

            sectionDivider

            SettingsLabelledControl(label: strings.languageLabel, theme: theme) {
                SettingsSegmentedControl(
                    options: [
                        (AppLanguage.system, strings.languageSystem),
                        (AppLanguage.zh, "🇨🇳 中"),
                        (AppLanguage.en, "🇺🇸 EN"),
                    ],
                    selected: settings.language,
                    theme: theme
                ) { language in
                    settings.language = language
                }
            }
        }
    }

    private var generalSection: some View {
        SettingsSectionCard(title: strings.sectionGeneral, theme: theme) {
            toggleRow(title: strings.autoSendLabel, isOn: $settings.autoSendEnabled)

            if settings.autoSendEnabled {
                sectionDivider
                SettingsLabelledControl(label: strings.autoSendDelayLabel, theme: theme) {
                    SettingsSegmentedControl(
                        options: AppSettings.autoSendDelayOptions.map { ms in
                            (ms, formatSeconds(ms))
                        },
                        selected: settings.autoSendDelayMs,
                        theme: theme
                    ) { delayMs in
                        settings.autoSendDelayMs = delayMs
                    }
                }
            }

            sectionDivider
            toggleRow(title: strings.hapticFeedbackLabel, isOn: $settings.hapticFeedbackEnabled)

            sectionDivider
            toggleRow(title: strings.keepScreenAwakeLabel, isOn: $settings.keepScreenAwake)

            sectionDivider
            toggleRow(title: strings.showInputTipsLabel, isOn: $settings.showInputTips)

            sectionDivider
            SettingsLabelledControl(label: strings.sendTimeoutLabel, theme: theme) {
                SettingsSegmentedControl(
                    options: AppSettings.sendTimeoutOptions.map { ms in
                        (ms, "\(Int(ms / 1000))s")
                    },
                    selected: settings.sendTimeoutMs,
                    theme: theme
                ) { timeoutMs in
                    settings.sendTimeoutMs = timeoutMs
                }
            }
        }
    }

    private var shortcutBarSection: some View {
        SettingsSectionCard(title: strings.sectionShortcutBar, theme: theme) {
            toggleRow(title: strings.showShortcutBarLabel, isOn: $settings.showShortcutBar)

            sectionDivider

            Button {
                showShortcutEditor = true
            } label: {
                HStack {
                    Text(strings.customizeShortcutsLabel)
                        .font(.subheadline)
                        .foregroundStyle(theme.primaryText)
                    Spacer()
                    Image(systemName: "chevron.right")
                        .font(.system(size: 12, weight: .semibold))
                        .foregroundStyle(theme.secondaryText)
                }
                .padding(.horizontal, 14)
                .padding(.vertical, 13)
            }
            .buttonStyle(.plain)

            sectionDivider

            SettingsLabelledControl(label: strings.defaultShortcutOSLabel, theme: theme) {
                SettingsSegmentedControl(
                    options: ShortcutOS.allCases.map { ($0, $0.displayName) },
                    selected: settings.defaultShortcutOS,
                    theme: theme
                ) { os in
                    settings.defaultShortcutOS = os
                }
            }
        }
    }

    private var activeTransportText: String? {
        switch connection.activeTransport {
        case .none:
            return nil
        case .lan:
            return strings.transportLAN
        case .relay(let host):
            return strings.transportRelayDetail(host)
        }
    }

    private var connectionSection: some View {
        SettingsSectionCard(title: strings.sectionConnection, theme: theme) {
            if let transportText = activeTransportText {
                HStack {
                    Text(strings.activeTransportLabel)
                        .font(.subheadline)
                        .foregroundStyle(theme.primaryText)
                    Spacer()
                    Text(transportText)
                        .font(.system(size: 13, weight: .medium, design: .monospaced))
                        .foregroundStyle(theme.accent)
                        .lineLimit(1)
                        .truncationMode(.middle)
                }
                .padding(.horizontal, 14)
                .padding(.vertical, 12)

                sectionDivider
            }

            VStack(alignment: .leading, spacing: 8) {
                Text(strings.savedDevicesLabel)
                    .font(.subheadline)
                    .foregroundStyle(theme.primaryText)

                if connection.pairedHosts.isEmpty {
                    Text(strings.notPaired)
                        .font(.footnote)
                        .foregroundStyle(theme.secondaryText)
                } else {
                    ForEach(Array(connection.pairedHosts.enumerated()), id: \.element.id) { index, host in
                        if index > 0 {
                            Rectangle()
                                .fill(theme.border)
                                .frame(height: 1)
                        }
                        savedHostRow(host)
                    }
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 14)
            .padding(.vertical, 10)

            sectionDivider

            Button {
                showResetConfirm = true
            } label: {
                Text(strings.resetDefaults)
                    .font(.subheadline.weight(.medium))
                    .foregroundStyle(theme.primaryText)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(.horizontal, 14)
                    .padding(.vertical, 13)
            }
        }
    }

    private func savedHostRow(_ host: PairedHost) -> some View {
        let isActive = (host.id == connection.activeHostId)
        let dotColor: Color = {
            if isActive && connection.state == .connected {
                return theme.statusBarConnected
            }
            if isActive {
                return theme.statusBarConnecting
            }
            return theme.statusBarDisconnected
        }()
        let capability = strings.capabilityLabel(hasLAN: host.hasLAN, hasRelay: host.hasRelay)

        return HStack(spacing: 10) {
            Button {
                if !isActive {
                    onSwitchHost(host.id)
                }
            } label: {
                HStack(spacing: 10) {
                    Circle()
                        .fill(dotColor)
                        .frame(width: 8, height: 8)

                    VStack(alignment: .leading, spacing: 2) {
                        HStack(spacing: 6) {
                            Text(host.displayName)
                                .font(.subheadline.weight(isActive ? .semibold : .regular))
                                .foregroundStyle(theme.primaryText)
                                .lineLimit(1)

                            Text(capability)
                                .font(.system(size: 10, weight: .medium, design: .rounded))
                                .foregroundStyle(host.hasRelay ? theme.accent : theme.secondaryText)
                                .padding(.horizontal, 6)
                                .padding(.vertical, 2)
                                .background(theme.chipBackground)
                                .clipShape(RoundedRectangle(cornerRadius: 6))
                        }

                        if let address = host.primaryAddress {
                            Text(address)
                                .font(.system(size: 11, design: .monospaced))
                                .foregroundStyle(theme.secondaryText)
                                .lineLimit(1)
                                .truncationMode(.middle)
                        }
                    }

                    Spacer(minLength: 4)
                }
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)

            Button {
                renameDraft = host.name ?? host.displayName
                renamingHost = host
            } label: {
                Image(systemName: "pencil")
                    .font(.system(size: 13, weight: .medium))
                    .foregroundStyle(theme.secondaryText)
                    .frame(width: 28, height: 28)
            }
            .buttonStyle(.plain)
            .accessibilityLabel(strings.rename)

            Button {
                deletingHost = host
            } label: {
                Image(systemName: "trash")
                    .font(.system(size: 13, weight: .medium))
                    .foregroundStyle(theme.statusBarError)
                    .frame(width: 28, height: 28)
            }
            .buttonStyle(.plain)
            .accessibilityLabel(strings.delete)
        }
        .padding(.vertical, 4)
    }

    private var storageSection: some View {
        SettingsSectionCard(title: strings.sectionStorage, theme: theme) {
            VStack(alignment: .leading, spacing: 8) {
                HStack {
                    VStack(alignment: .leading, spacing: 2) {
                        Text(strings.storageCacheLabel)
                            .font(.subheadline)
                            .foregroundStyle(theme.primaryText)
                        Text(CacheStorageManager.formatBytes(cacheBytes))
                            .font(.system(size: 12, design: .monospaced))
                            .foregroundStyle(theme.secondaryText)
                    }
                    Spacer()
                    Button {
                        showClearCacheConfirm = true
                    } label: {
                        Text(strings.storageClearButton)
                            .font(.subheadline.weight(.medium))
                            .foregroundStyle(cacheBytes > 0 ? theme.statusBarError : theme.secondaryText.opacity(0.5))
                            .padding(.horizontal, 12)
                            .padding(.vertical, 6)
                            .background(theme.background)
                            .clipShape(RoundedRectangle(cornerRadius: 8, style: .continuous))
                            .overlay(
                                RoundedRectangle(cornerRadius: 8, style: .continuous)
                                    .stroke(theme.border, lineWidth: 1)
                            )
                    }
                    .buttonStyle(.plain)
                    .disabled(cacheBytes <= 0)
                }

                Text(strings.storageCacheHint)
                    .font(.caption)
                    .foregroundStyle(theme.secondaryText)
            }
            .padding(.horizontal, 14)
            .padding(.vertical, 12)
        }
    }

    private var aboutSection: some View {
        SettingsSectionCard(title: strings.sectionAbout, theme: theme) {
            Button {
                let diagnostic = "Airvoice v\(appVersion) · \(systemVersion)"
                UIPasteboard.general.string = diagnostic
                showLocalToast(strings.toastVersionCopied)
            } label: {
                VStack(spacing: 8) {
                    HStack {
                        Text(strings.appVersionLabel)
                            .font(.subheadline)
                            .foregroundStyle(theme.primaryText)
                        Spacer()
                        Text("v\(appVersion)")
                            .font(.system(size: 13, design: .monospaced))
                            .foregroundStyle(theme.secondaryText)
                    }

                    HStack {
                        Text(strings.systemVersionLabel)
                            .font(.subheadline)
                            .foregroundStyle(theme.primaryText)
                        Spacer()
                        Text(systemVersion)
                            .font(.system(size: 13, design: .monospaced))
                            .foregroundStyle(theme.secondaryText)
                    }

                    HStack(spacing: 4) {
                        Spacer()
                        Image(systemName: "doc.on.doc")
                            .font(.system(size: 11))
                        Text(strings.tapToCopyHint)
                            .font(.caption2)
                    }
                    .foregroundStyle(theme.secondaryText)
                }
                .padding(.horizontal, 14)
                .padding(.vertical, 12)
            }
            .buttonStyle(.plain)

            sectionDivider
            externalLinkRow(title: strings.privacyPolicyLabel, destination: strings.privacyPolicyURL)

            sectionDivider
            externalLinkRow(title: strings.termsOfUseLabel, destination: strings.termsOfUseURL)

            sectionDivider
            externalLinkRow(title: strings.supportLabel, destination: strings.supportURL)
        }
    }

    // MARK: - Helpers

    private func externalLinkRow(title: String, destination: URL) -> some View {
        Link(destination: destination) {
            HStack {
                Text(title)
                    .font(.subheadline)
                    .foregroundStyle(theme.primaryText)
                Spacer()
                Image(systemName: "arrow.up.right")
                    .font(.system(size: 12, weight: .semibold))
                    .foregroundStyle(theme.secondaryText)
            }
            .padding(.horizontal, 14)
            .padding(.vertical, 13)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
    }

    private func toggleRow(title: String, isOn: Binding<Bool>) -> some View {
        Toggle(isOn: isOn) {
            Text(title)
                .font(.subheadline)
                .foregroundStyle(theme.primaryText)
        }
        .tint(theme.accent)
        .padding(.horizontal, 14)
        .padding(.vertical, 10)
    }

    private var sectionDivider: some View {
        Rectangle()
            .fill(theme.border)
            .frame(height: 1)
            .padding(.horizontal, 14)
    }

    private func showLocalToast(_ message: String) {
        isToastError = false
        toastMessage = message
    }

    private func formatSeconds(_ ms: Int) -> String {
        String(format: "%.1fs", Double(ms) / 1000.0)
    }
}

// Reusable section card and segmented controls live in SettingsControls.swift.
