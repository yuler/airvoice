import SwiftUI
import UIKit

/// Bottom floating 3-pill toolbar above the keyboard:
/// [Left: Clear input] [Middle: Scrollable PC shortcuts] [Right: Edit shortcuts]
struct ShortcutBarView: View {
    let keys: [ShortcutKey]
    let os: ShortcutOS
    let showShortcuts: Bool
    let isConnected: Bool
    let canClear: Bool
    let hapticEnabled: Bool
    let theme: AppTheme
    let strings: AppStrings
    let onClear: () -> Void
    let onTapKey: (ShortcutKey) -> Void
    let onEdit: () -> Void

    private let barHeight: CGFloat = 40

    var body: some View {
        HStack(spacing: 8) {
            clearPill

            if showShortcuts {
                shortcutsPill
                editPill
            } else {
                Spacer(minLength: 0)
            }
        }
        .padding(.horizontal, 20)
    }

    private var clearPill: some View {
        HStack(spacing: 0) {
            Button {
                if hapticEnabled {
                    UIImpactFeedbackGenerator(style: .light).impactOccurred()
                }
                onClear()
            } label: {
                Image(systemName: "trash")
                    .font(.system(size: 15, weight: .semibold))
                    .foregroundStyle(theme.primaryText)
                    .frame(width: barHeight, height: barHeight)
                    .contentShape(Capsule())
            }
            .buttonStyle(ShortcutCapsuleKeyButtonStyle(highlightColor: theme.chipBackground))
            .disabled(!canClear)
            .opacity(canClear ? 1.0 : 0.30)
            .accessibilityLabel(strings.clearInputLabel)
        }
        .frame(height: barHeight)
        .background(theme.secondaryBackground)
        .clipShape(Capsule())
        .overlay(
            Capsule()
                .stroke(theme.border, lineWidth: 1)
        )
    }

    private var shortcutsPill: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: 2) {
                ForEach(keys) { shortcut in
                    Button {
                        if hapticEnabled {
                            UIImpactFeedbackGenerator(style: .light).impactOccurred()
                        }
                        onTapKey(shortcut)
                    } label: {
                        Text(shortcut.displayLabel(for: os))
                            .font(.system(size: 13, weight: .semibold, design: .monospaced))
                            .foregroundStyle(theme.primaryText)
                            .lineLimit(1)
                            .padding(.horizontal, 10)
                            .frame(minWidth: 36)
                            .frame(height: 32)
                            .contentShape(Capsule())
                    }
                    .buttonStyle(ShortcutCapsuleKeyButtonStyle(highlightColor: theme.chipBackground))
                    .disabled(!isConnected)
                }
            }
            .padding(.horizontal, 6)
        }
        .opacity(isConnected ? 1.0 : 0.30)
        .frame(maxWidth: .infinity)
        .frame(height: barHeight)
        .background(theme.secondaryBackground)
        .clipShape(Capsule())
        .overlay(
            Capsule()
                .stroke(theme.border, lineWidth: 1)
        )
    }

    private var editPill: some View {
        Button {
            onEdit()
        } label: {
            Image(systemName: "slider.horizontal.3")
                .font(.system(size: 15, weight: .semibold))
                .foregroundStyle(theme.primaryText)
                .frame(width: barHeight, height: barHeight)
                .contentShape(Capsule())
        }
        .buttonStyle(ShortcutCapsuleKeyButtonStyle(highlightColor: theme.chipBackground))
        .background(theme.secondaryBackground)
        .clipShape(Capsule())
        .overlay(
            Capsule()
                .stroke(theme.border, lineWidth: 1)
        )
        .accessibilityLabel(strings.editShortcutsLabel)
    }
}

private struct ShortcutCapsuleKeyButtonStyle: ButtonStyle {
    let highlightColor: Color

    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .background(
                Capsule()
                    .fill(configuration.isPressed ? highlightColor : Color.clear)
            )
            .animation(.easeOut(duration: 0.12), value: configuration.isPressed)
    }
}
