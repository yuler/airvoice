import SwiftUI
import UIKit

/// Bottom action row pairing a quick Auto-send toggle pill with the manual Send button.
struct SendActionBarView: View {
    let autoSendEnabled: Bool
    let isConnected: Bool
    let inFlight: Bool
    let hapticEnabled: Bool
    let theme: AppTheme
    let strings: AppStrings
    let onToggleAutoSend: () -> Void
    let onManualSend: () -> Void

    private var sendEnabled: Bool {
        isConnected && !inFlight
    }

    private var sendBackground: Color {
        if autoSendEnabled {
            return theme.sendButtonBackground.opacity(sendEnabled ? 1 : 0.5)
        }
        return theme.accent.opacity(sendEnabled ? 1 : 0.35)
    }

    private var sendForeground: Color {
        if autoSendEnabled {
            return theme.primaryText
        }
        return Color.white.opacity(sendEnabled ? 1 : 0.7)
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

            Button(action: onManualSend) {
                HStack(spacing: 8) {
                    Image(systemName: "paperplane.fill")
                    Text(strings.sendToPc)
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
            .disabled(!sendEnabled)
        }
        .animation(.easeInOut(duration: 0.18), value: autoSendEnabled)
    }
}
