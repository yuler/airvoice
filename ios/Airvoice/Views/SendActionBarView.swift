import SwiftUI
import UIKit

/// Bottom action row pairing a quick Auto-send toggle pill with the manual Send button.
struct SendActionBarView: View {
    let autoSendEnabled: Bool
    let remoteVoiceEnabled: Bool
    let isConnected: Bool
    let supportsKey: Bool
    let inFlight: Bool
    let isVoiceListening: Bool
    let hapticEnabled: Bool
    let theme: AppTheme
    let strings: AppStrings
    let onToggleAutoSend: () -> Void
    let onToggleRemoteVoice: () -> Void
    let onManualSend: () -> Void
    let onSendWithEnter: () -> Void
    let onStopVoice: () -> Void

    private var primaryEnabled: Bool {
        if isVoiceListening { return true }
        return isConnected && !inFlight
    }

    private var sendBackground: Color {
        if isVoiceListening {
            return theme.accent
        }
        if autoSendEnabled {
            return theme.sendButtonBackground.opacity(primaryEnabled ? 1 : 0.5)
        }
        return theme.accent.opacity(primaryEnabled ? 1 : 0.35)
    }

    private var sendForeground: Color {
        if isVoiceListening {
            return Color.white
        }
        if autoSendEnabled {
            return theme.primaryText
        }
        return Color.white.opacity(primaryEnabled ? 1 : 0.7)
    }

    private var sendDividerColor: Color {
        if autoSendEnabled {
            return theme.border
        }
        return Color.white.opacity(primaryEnabled ? 0.28 : 0.18)
    }

    var body: some View {
        HStack(spacing: 8) {
            Button {
                if hapticEnabled {
                    UIImpactFeedbackGenerator(style: .light).impactOccurred()
                }
                onToggleAutoSend()
            } label: {
                HStack(spacing: 5) {
                    Image(systemName: autoSendEnabled ? "bolt.fill" : "bolt.slash.fill")
                        .font(.system(size: 14, weight: .semibold))
                    Text(strings.autoSendShort)
                        .font(.subheadline.weight(.semibold))
                        .lineLimit(1)
                        .fixedSize(horizontal: true, vertical: false)
                }
                .foregroundColor(autoSendEnabled ? theme.accent : theme.secondaryText)
                .padding(.horizontal, 14)
                .frame(height: 44)
                .background(autoSendEnabled ? theme.accent.opacity(0.14) : theme.chipBackground)
                .clipShape(Capsule())
                .overlay(
                    Capsule()
                        .stroke(autoSendEnabled ? theme.accent.opacity(0.5) : theme.border, lineWidth: 1)
                )
            }
            .buttonStyle(.plain)
            .accessibilityLabel(strings.autoSendLabel)
            .accessibilityAddTraits(autoSendEnabled ? [.isSelected] : [])

            Button {
                if hapticEnabled {
                    UIImpactFeedbackGenerator(style: .light).impactOccurred()
                }
                onToggleRemoteVoice()
            } label: {
                HStack(spacing: 5) {
                    Image(systemName: remoteVoiceEnabled ? "mic.fill" : "mic.slash.fill")
                        .font(.system(size: 14, weight: .semibold))
                    Text(strings.remoteVoiceShort)
                        .font(.subheadline.weight(.semibold))
                        .lineLimit(1)
                        .fixedSize(horizontal: true, vertical: false)
                }
                .foregroundColor(remoteVoiceEnabled ? theme.accent : theme.secondaryText)
                .padding(.horizontal, 14)
                .frame(height: 44)
                .background(remoteVoiceEnabled ? theme.accent.opacity(0.14) : theme.chipBackground)
                .clipShape(Capsule())
                .overlay(
                    Capsule()
                        .stroke(remoteVoiceEnabled ? theme.accent.opacity(0.5) : theme.border, lineWidth: 1)
                )
            }
            .buttonStyle(.plain)
            .accessibilityLabel(strings.remoteVoiceLabel)
            .accessibilityAddTraits(remoteVoiceEnabled ? [.isSelected] : [])

            if isVoiceListening || !supportsKey {
                Button {
                    if isVoiceListening {
                        onStopVoice()
                    } else {
                        onManualSend()
                    }
                } label: {
                    HStack(spacing: 8) {
                        Image(systemName: isVoiceListening ? "stop.fill" : "paperplane.fill")
                        Text(isVoiceListening ? strings.voiceStop : strings.sendToPc)
                            .lineLimit(1)
                            .minimumScaleFactor(0.85)
                    }
                    .font(.subheadline.weight(.semibold))
                    .foregroundColor(sendForeground)
                    .frame(maxWidth: .infinity)
                    .frame(height: 44)
                    .background(sendBackground)
                    .clipShape(Capsule())
                }
                .disabled(!primaryEnabled)
                .accessibilityLabel(isVoiceListening ? strings.voiceStop : strings.sendToPc)
            } else {
                HStack(spacing: 0) {
                    Button {
                        onManualSend()
                    } label: {
                        HStack(spacing: 6) {
                            Image(systemName: "paperplane.fill")
                            Text(strings.sendShort)
                                .lineLimit(1)
                                .minimumScaleFactor(0.85)
                        }
                        .font(.subheadline.weight(.semibold))
                        .foregroundColor(sendForeground)
                        .frame(maxWidth: .infinity)
                        .frame(height: 44)
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .disabled(!primaryEnabled)
                    .accessibilityLabel(strings.sendToPc)

                    Rectangle()
                        .fill(sendDividerColor)
                        .frame(width: 1, height: 22)

                    Button {
                        if hapticEnabled {
                            UIImpactFeedbackGenerator(style: .light).impactOccurred()
                        }
                        onSendWithEnter()
                    } label: {
                        Image(systemName: "return")
                            .font(.system(size: 15, weight: .semibold))
                            .foregroundColor(sendForeground)
                            .frame(width: 46, height: 44)
                            .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .disabled(!primaryEnabled)
                    .accessibilityLabel(strings.sendAndEnter)
                }
                .background(sendBackground)
                .clipShape(Capsule())
            }
        }
        .animation(.easeInOut(duration: 0.18), value: autoSendEnabled)
        .animation(.easeInOut(duration: 0.18), value: remoteVoiceEnabled)
        .animation(.easeInOut(duration: 0.18), value: isVoiceListening)
    }
}
