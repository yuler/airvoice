import SwiftUI
import UIKit

struct ShortcutBarView: View {
    let keys: [ShortcutKey]
    let os: ShortcutOS
    let isConnected: Bool
    let hapticEnabled: Bool
    let theme: AppTheme
    let onTapKey: (ShortcutKey) -> Void
    let onEdit: () -> Void

    var body: some View {
        HStack(spacing: 8) {
            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: 8) {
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
                                .padding(.horizontal, 12)
                                .frame(minWidth: 40)
                                .frame(height: 34)
                                .background(theme.secondaryBackground)
                                .clipShape(RoundedRectangle(cornerRadius: 12))
                                .overlay(
                                    RoundedRectangle(cornerRadius: 12)
                                        .stroke(theme.border, lineWidth: 1)
                                )
                        }
                        .buttonStyle(.plain)
                        .disabled(!isConnected)
                        .opacity(isConnected ? 1.0 : 0.30)
                    }
                }
                .padding(.vertical, 1)
            }

            Button {
                onEdit()
            } label: {
                Image(systemName: "slider.horizontal.3")
                    .font(.system(size: 13, weight: .semibold))
                    .foregroundStyle(theme.primaryText)
                    .frame(width: 34, height: 34)
                    .background(theme.secondaryBackground)
                    .clipShape(RoundedRectangle(cornerRadius: 12))
                    .overlay(
                        RoundedRectangle(cornerRadius: 12)
                            .stroke(theme.border, lineWidth: 1)
                    )
            }
            .buttonStyle(.plain)
        }
        .padding(.horizontal, 20)
    }
}
