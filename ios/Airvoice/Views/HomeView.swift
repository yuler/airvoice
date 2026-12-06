import SwiftUI
import Combine

struct HomeView: View {
    @Binding var incomingURL: URL?

    @ObservedObject private var settings = AppSettings.shared
    @ObservedObject private var shortcutStore = ShortcutStore.shared
    @Environment(\.colorScheme) private var systemColorScheme
    @Environment(\.scenePhase) private var scenePhase

    @StateObject private var connection = ConnectionManager()
    @StateObject private var autoSend = AutoSendController()
    @StateObject private var viewModel = HomeViewModel()

    @FocusState private var isEditorFocused: Bool

    @State private var showScanner = false
    @State private var showSettings = false
    @State private var showShortcutEditor = false
    @State private var pendingRemotePairing: ValidatedPairing?
    @State private var isBreathing = false

    init(incomingURL: Binding<URL?> = .constant(nil)) {
        self._incomingURL = incomingURL
    }

    private var theme: AppTheme {
        AppTheme.resolved(mode: settings.themeMode, colorScheme: systemColorScheme)
    }

    private var strings: AppStrings {
        settings.strings
    }

    private var activeShortcutOS: ShortcutOS {
        connection.hostOS ?? settings.defaultShortcutOS
    }

    private var hasActiveSheet: Bool {
        showScanner || showSettings || showShortcutEditor
    }

    var body: some View {
        ZStack(alignment: .top) {
            theme.background.ignoresSafeArea()

            VStack(spacing: 0) {
                // — Status bar (narrow, full width, at the very top of safe area)
                statusBar

                // — Countdown bar (full width, no spacing, directly below status bar)
                AutoSendCountdownBar(
                    active: settings.autoSendEnabled && autoSend.countdownActive,
                    token: autoSend.countdownToken,
                    duration: settings.autoSendDelaySeconds,
                    theme: theme
                )

                // — Main content
                VStack(spacing: 12) {
                    editorSection
                    if settings.showShortcutBar {
                        ShortcutBarView(
                            keys: shortcutStore.keys(for: activeShortcutOS),
                            os: activeShortcutOS,
                            isConnected: connection.state == .connected,
                            hapticEnabled: settings.hapticFeedbackEnabled,
                            theme: theme,
                            onTapKey: { shortcut in
                                viewModel.sendKey(shortcut, connection: connection)
                            },
                            onEdit: {
                                showShortcutEditor = true
                            }
                        )
                    }
                    bottomControls
                }
                .padding(.top, 12)
            }
        }
        .preferredColorScheme(settings.themeMode.preferredColorScheme)
        .toast(message: $viewModel.toastMessage, isError: $viewModel.isToastError, theme: theme)
        .sheet(isPresented: $showScanner) {
            scannerSheetView
        }
        .sheet(isPresented: $showSettings) {
            SettingsSheetView(
                settings: settings,
                connection: connection,
                shortcutStore: shortcutStore,
                speech: viewModel.speech,
                theme: theme,
                onSwitchHost: { hostId in
                    switchToHost(hostId)
                },
                onRemoveHost: { hostId in
                    removePairedHost(hostId)
                },
                onSettingsReset: {
                    syncSettingsToControllers()
                }
            )
        }
        .sheet(isPresented: $showShortcutEditor) {
            ShortcutEditorSheetView(
                store: shortcutStore,
                initialOS: activeShortcutOS,
                settings: settings,
                theme: theme
            )
        }
        .alert(
            pendingRemotePairing?.isCustomRelay == true ? strings.customRelayAlertTitle : strings.remoteAlertTitle,
            isPresented: Binding(
                get: { pendingRemotePairing != nil },
                set: { if !$0 { pendingRemotePairing = nil } }
            ),
            presenting: pendingRemotePairing
        ) { pending in
            Button(strings.cancel, role: .cancel) {
                pendingRemotePairing = nil
            }
            Button(pending.isCustomRelay ? strings.customRelayAlertConfirm : strings.remoteAlertConfirm) {
                autoSend.resetLastAcked()
                connection.connect(payload: pending.payload, allowRemote: true)
                pendingRemotePairing = nil
            }
        } message: { pending in
            if pending.isCustomRelay {
                Text(strings.customRelayAlertBody(pending.confirmationHost))
            } else {
                Text(strings.remoteAlertBody(pending.confirmationHost))
            }
        }
        .onAppear {
            viewModel.handleScenePhaseChange(isActive: scenePhase == .active)
            viewModel.wire(connection: connection, autoSend: autoSend)
            syncSettingsToControllers()
            if let url = incomingURL {
                incomingURL = nil
                handlePairingInput(url.absoluteString)
            } else {
                connection.connectSavedIfAvailable()
            }
            focusEditorForKeyboard()
        }
        .onChange(of: incomingURL) { _, newURL in
            guard let url = newURL else { return }
            incomingURL = nil
            handlePairingInput(url.absoluteString)
        }
        .onChange(of: settings.autoSendEnabled) { _, enabled in
            autoSend.setAutoSendEnabled(enabled)
        }
        .onChange(of: settings.autoSendDelayMs) { _, _ in
            autoSend.autoSendDelay = settings.autoSendDelaySeconds
        }
        .onChange(of: settings.keepScreenAwake) { _, _ in
            syncIdleTimer()
        }
        .onChange(of: showScanner) { _, isShowing in
            if isShowing {
                isEditorFocused = false
            } else if !hasActiveSheet {
                focusEditorForKeyboard()
            }
        }
        .onChange(of: showSettings) { _, isShowing in
            if isShowing {
                isEditorFocused = false
            } else if !hasActiveSheet {
                focusEditorForKeyboard()
            }
        }
        .onChange(of: showShortcutEditor) { _, isShowing in
            if isShowing {
                isEditorFocused = false
            } else if !hasActiveSheet {
                focusEditorForKeyboard()
            }
        }
        .onChange(of: connection.state) { _, newValue in
            syncIdleTimer()
            if newValue == .connected {
                viewModel.flushPendingAutoSend(connection: connection, autoSend: autoSend)
            }
        }
        .onChange(of: scenePhase) { _, newPhase in
            viewModel.handleScenePhaseChange(isActive: newPhase == .active)
            switch newPhase {
            case .active:
                if !hasActiveSheet {
                    focusEditorForKeyboard()
                }
                connection.resumeReconnect()
            case .background:
                connection.pauseReconnect()
            default:
                break
            }
        }
    }

    private var appVersion: String {
        Bundle.main.infoDictionary?["CFBundleShortVersionString"] as? String ?? "0.0.0"
    }

    // MARK: - Status Bar

    private var statusBar: some View {
        HStack(spacing: 8) {
            Menu {
                ForEach(connection.pairedHosts) { host in
                    let isSelected = (host.id == connection.activeHostId)
                    let capability = strings.capabilityLabel(hasLAN: host.hasLAN, hasRelay: host.hasRelay)
                    Button {
                        switchToHost(host.id)
                    } label: {
                        HStack(spacing: 8) {
                            if isSelected {
                                Image(systemName: "checkmark")
                            }
                            Text(host.displayName)
                                .lineLimit(1)
                            Spacer(minLength: 8)
                            Text(capability)
                                .font(.system(size: 11, weight: .medium, design: .rounded))
                                .foregroundColor(theme.secondaryText)
                                .lineLimit(1)
                                .fixedSize(horizontal: true, vertical: false)
                        }
                    }
                }

                if !connection.pairedHosts.isEmpty {
                    Divider()
                }

                Button {
                    showScanner = true
                } label: {
                    Label(strings.scanNewDevice, systemImage: "qrcode.viewfinder")
                }
            } label: {
                HStack(spacing: 6) {
                    Image(systemName: "arrow.left.arrow.right")
                        .font(.system(size: 13, weight: .semibold))
                        .foregroundColor(theme.secondaryText)

                    statusIndicator

                    Text(statusText)
                        .font(.system(size: 15, weight: .medium, design: .rounded))
                        .foregroundColor(theme.primaryText.opacity(0.85))
                        .lineLimit(1)
                        .truncationMode(.tail)
                        .layoutPriority(0)

                    if let badgeText = transportBadgeText {
                        Text(badgeText)
                            .font(.system(size: 11, weight: .semibold, design: .rounded))
                            .foregroundColor(isRelayTransport ? theme.accent : theme.secondaryText)
                            .padding(.horizontal, 6)
                            .padding(.vertical, 2)
                            .background(theme.chipBackground)
                            .clipShape(RoundedRectangle(cornerRadius: 6))
                            .fixedSize(horizontal: true, vertical: false)
                            .layoutPriority(1)
                    }
                }
                .padding(.vertical, 4)
                .contentShape(Rectangle())
            }
            .accessibilityLabel(strings.switchDeviceHint)
            .frame(maxWidth: .infinity, alignment: .leading)

            HStack(spacing: 8) {
                Button {
                    showScanner = true
                } label: {
                    Image(systemName: "qrcode.viewfinder")
                        .font(.system(size: 17, weight: .bold))
                        .foregroundColor(theme.primaryText)
                        .frame(width: 36, height: 36)
                        .background(theme.chipBackground)
                        .clipShape(Circle())
                }

                Button {
                    showSettings = true
                } label: {
                    Image(systemName: "gearshape.fill")
                        .font(.system(size: 17, weight: .bold))
                        .foregroundColor(theme.primaryText)
                        .frame(width: 36, height: 36)
                        .background(theme.chipBackground)
                        .clipShape(Circle())
                }
            }
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 8)
        .background(theme.background)
        .animation(.easeInOut(duration: 0.3), value: connection.state)
    }

    @ViewBuilder
    private var statusIndicator: some View {
        Circle()
            .fill(statusDotColor)
            .frame(width: 8, height: 8)
            .scaleEffect(shouldBlinkStatusDot && isBreathing ? 1.25 : 1.0)
            .opacity(shouldBlinkStatusDot && isBreathing ? 0.4 : 1.0)
            .onAppear {
                syncStatusDotAnimation()
            }
            .onChange(of: connection.state) { _, _ in
                syncStatusDotAnimation()
            }
            .onChange(of: viewModel.sendTimedOut) { _, _ in
                syncStatusDotAnimation()
            }
    }

    /// Gray when offline, green blink when connected, yellow when connecting/waiting/timed out, red on error.
    private var statusDotColor: Color {
        switch connection.state {
        case .disconnected:
            return theme.statusBarDisconnected
        case .connected where !viewModel.sendTimedOut:
            return theme.statusBarConnected
        case .connecting, .waitingForHost, .connected:
            return theme.statusBarConnecting
        case .error:
            return theme.statusBarError
        }
    }

    private var isRelayTransport: Bool {
        if case .relay = connection.activeTransport {
            return true
        }
        return false
    }

    private var transportBadgeText: String? {
        switch connection.activeTransport {
        case .none:
            return nil
        case .lan:
            return strings.transportLAN
        case .relay:
            return strings.transportRelayBadge
        }
    }

    private var shouldBlinkStatusDot: Bool {
        connection.state == .connected && !viewModel.sendTimedOut
    }

    private func syncStatusDotAnimation() {
        if shouldBlinkStatusDot {
            startBreathingAnimation()
        } else {
            isBreathing = false
        }
    }

    private func startBreathingAnimation() {
        withAnimation(
            .easeInOut(duration: 1.0)
            .repeatForever(autoreverses: true)
        ) {
            isBreathing = true
        }
    }

    private var statusText: String {
        switch connection.state {
        case .disconnected: return strings.statusDisconnected
        case .connecting: return strings.statusConnecting
        case .waitingForHost: return strings.statusWaitingForHost
        case .connected:
            let customName = connection.pairedHost?.name?.trimmingCharacters(in: .whitespacesAndNewlines)
            if let customName, !customName.isEmpty { return customName }
            if let hostName = connection.hostName?.trimmingCharacters(in: .whitespacesAndNewlines),
               !hostName.isEmpty {
                return hostName
            }
            return strings.defaultHostName
        case .error: return strings.statusError
        }
    }

    // MARK: - Editor

    private var editorSection: some View {
        ZStack(alignment: .topLeading) {
            if viewModel.text.isEmpty {
                Text(strings.editorPlaceholder)
                    .foregroundColor(theme.placeholderText)
                    .padding(.horizontal, 16)
                    .padding(.vertical, 12)
                    .allowsHitTesting(false)
            }

            TextEditor(text: $viewModel.text)
                .focused($isEditorFocused)
                .scrollContentBackground(.hidden)
                .foregroundColor(theme.primaryText)
                .font(.body)
                .padding(8)
                .onChange(of: viewModel.text) { _, newValue in
                    autoSend.textDidChange(newValue)
                    if newValue.isEmpty, !hasActiveSheet {
                        isEditorFocused = true
                    }
                }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(theme.secondaryBackground)
        .clipShape(RoundedRectangle(cornerRadius: 16))
        .overlay(
            RoundedRectangle(cornerRadius: 16)
                .stroke(
                    viewModel.isVoiceListening ? theme.accent : theme.border,
                    lineWidth: viewModel.isVoiceListening ? 2 : 1
                )
        )
        .padding(.horizontal, 20)
    }

    // MARK: - Bottom Controls

    private var bottomControls: some View {
        VStack(spacing: 12) {
            if viewModel.isVoiceListening {
                HStack(spacing: 6) {
                    Circle()
                        .fill(theme.accent)
                        .frame(width: 7, height: 7)
                    Text(strings.voiceListening)
                        .font(.caption.weight(.medium))
                        .foregroundStyle(theme.primaryText)
                    Button {
                        viewModel.stopVoiceDictationLocally(autoSend: autoSend)
                    } label: {
                        Text(strings.voiceStop)
                            .font(.caption.weight(.semibold))
                            .foregroundStyle(theme.accent)
                    }
                }
                .padding(.horizontal, 12)
                .padding(.vertical, 6)
                .background(theme.chipBackground)
                .clipShape(Capsule())
            } else if autoSend.inFlight {
                HStack(spacing: 6) {
                    ProgressView()
                        .controlSize(.small)
                        .tint(theme.secondaryText)
                    Text(strings.sending)
                        .font(.caption)
                        .foregroundColor(theme.secondaryText)
                    Button {
                        viewModel.cancelSend(autoSend: autoSend)
                    } label: {
                        Text(strings.cancel)
                            .font(.caption.weight(.semibold))
                            .foregroundColor(theme.accent)
                    }
                }
                .padding(.horizontal, 12)
                .padding(.vertical, 6)
                .background(theme.chipBackground)
                .cornerRadius(14)
            } else if connection.state != .connected {
                let promptText: String = {
                    if connection.state == .waitingForHost {
                        return strings.promptWaitingForHost
                    }
                    return connection.canReconnect ? strings.promptReconnect : strings.promptScanQr
                }()
                Text(promptText)
                    .font(.caption)
                    .foregroundColor(theme.secondaryText)
            }

            // Send action bar (Auto-send toggle + Send button) lives in SendActionBarView.swift.
            SendActionBarView(
                autoSendEnabled: settings.autoSendEnabled,
                isConnected: connection.state == .connected,
                inFlight: autoSend.inFlight,
                hapticEnabled: settings.hapticFeedbackEnabled,
                theme: theme,
                strings: strings,
                onToggleAutoSend: {
                    settings.autoSendEnabled.toggle()
                },
                onManualSend: {
                    viewModel.manualSend(connection: connection, autoSend: autoSend)
                }
            )

            if settings.showInputTips {
                InputMethodTipsView(theme: theme, strings: strings)
            }

            Text("v\(appVersion)")
                .font(.system(size: 11, weight: .medium, design: .rounded))
                .foregroundColor(theme.secondaryText.opacity(0.7))
                .frame(maxWidth: .infinity)
        }
        .padding(.horizontal, 20)
        .padding(.bottom, 20)
    }

    // MARK: - Helpers

    private func switchToHost(_ hostId: String) {
        viewModel.switchToHost(hostId, connection: connection, autoSend: autoSend)
    }

    private func removePairedHost(_ hostId: String) {
        if connection.activeHostId == hostId {
            viewModel.clearSendStateOnHostChange(autoSend: autoSend, resetLastAcked: false)
        }
        connection.removeHost(id: hostId)
    }

    private func syncSettingsToControllers() {
        autoSend.setAutoSendEnabled(settings.autoSendEnabled)
        autoSend.autoSendDelay = settings.autoSendDelaySeconds
        syncIdleTimer()
    }

    private func syncIdleTimer() {
        UIApplication.shared.isIdleTimerDisabled = (connection.state == .connected && settings.keepScreenAwake)
    }

    private func focusEditorForKeyboard() {
        DispatchQueue.main.asyncAfter(deadline: .now() + 0.35) {
            if !hasActiveSheet {
                isEditorFocused = true
            }
        }
    }

    private func handlePairingInput(_ rawPayload: String) {
        do {
            let payload = try PairingPayload.decode(from: rawPayload)
            let validated = try payload.validate()
            if !validated.needsConfirmation {
                autoSend.resetLastAcked()
                connection.connect(payload: validated.payload)
                showScanner = false
            } else {
                pendingRemotePairing = validated
                showScanner = false
            }
        } catch let error as PairingValidationError {
            viewModel.showToast(error.localizedMessage(strings), isError: true)
        } catch {
            let isLink = rawPayload.trimmingCharacters(in: .whitespacesAndNewlines)
                .lowercased()
                .hasPrefix("airvoice://")
            viewModel.showToast(isLink ? strings.invalidPairingLink : strings.invalidQrCode, isError: true)
        }
    }

    private var scannerSheetView: some View {
        NavigationStack {
            QRScannerView(
                strings: strings,
                theme: theme,
                onScan: { rawPayload in
                    handlePairingInput(rawPayload)
                },
                onError: { error in
                    viewModel.showToast(strings.cameraError(error.localizedDescription), isError: true)
                }
            )
            .navigationTitle(strings.scannerTitle)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(strings.cancel) {
                        showScanner = false
                    }
                }
            }
            .ignoresSafeArea(edges: .bottom)
        }
    }
}

/// Thin bar that drains from full width to empty over `duration`, signalling
/// the idle countdown before an automatic send. Restarts whenever `token` changes.
private struct AutoSendCountdownBar: View {
    let active: Bool
    let token: Int
    let duration: Double
    let theme: AppTheme

    @State private var progress: CGFloat = 0

    var body: some View {
        Rectangle()
            .fill(theme.countdownBar)
            .frame(height: 3)
            .scaleEffect(x: min(max(progress, 0), 1), y: 1, anchor: .leading)
            .frame(maxWidth: .infinity, alignment: .leading)
            .opacity(active ? 1 : 0)
            .animation(.easeOut(duration: 0.15), value: active)
            .onChange(of: token) { _, _ in
                progress = 1
                withAnimation(.linear(duration: duration)) {
                    progress = 0
                }
            }
    }
}
