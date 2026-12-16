import SwiftUI

struct SettingsSectionCard<Content: View>: View {
    let title: String
    let theme: AppTheme
    @ViewBuilder let content: () -> Content

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(title)
                .font(.caption.weight(.medium))
                .foregroundStyle(theme.secondaryText)
                .padding(.horizontal, 4)

            VStack(spacing: 0) {
                content()
            }
            .background(theme.secondaryBackground)
            .clipShape(RoundedRectangle(cornerRadius: 12))
            .overlay(
                RoundedRectangle(cornerRadius: 12)
                    .stroke(theme.border, lineWidth: 1)
            )
        }
    }
}

struct SettingsLabelledControl<Content: View>: View {
    let label: String
    let theme: AppTheme
    @ViewBuilder let content: () -> Content

    var body: some View {
        HStack(alignment: .center, spacing: 10) {
            Text(label)
                .font(.subheadline)
                .foregroundStyle(theme.primaryText)
                .lineLimit(1)
                .minimumScaleFactor(0.85)

            Spacer(minLength: 4)

            content()
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 10)
    }
}

struct SettingsIconSegmentedControl<T: Equatable>: View {
    let options: [(T, String, String)]
    let selected: T
    let theme: AppTheme
    let onSelect: (T) -> Void

    var body: some View {
        HStack(spacing: 2) {
            ForEach(Array(options.enumerated()), id: \.offset) { _, item in
                let isSelected = item.0 == selected
                Button {
                    onSelect(item.0)
                } label: {
                    Image(systemName: item.1)
                        .font(.system(size: 13, weight: .semibold))
                        .foregroundStyle(isSelected ? Color.white : theme.primaryText)
                        .frame(width: 32, height: 26)
                        .background(isSelected ? theme.accent : Color.clear)
                        .clipShape(RoundedRectangle(cornerRadius: 6))
                }
                .buttonStyle(.plain)
                .accessibilityLabel(item.2)
                .accessibilityAddTraits(isSelected ? .isSelected : [])
            }
        }
        .padding(2)
        .background(theme.chipBackground)
        .clipShape(RoundedRectangle(cornerRadius: 8))
    }
}

struct SettingsSegmentedControl<T: Equatable>: View {
    let options: [(T, String)]
    let selected: T
    let theme: AppTheme
    let onSelect: (T) -> Void

    var body: some View {
        HStack(spacing: 2) {
            ForEach(Array(options.enumerated()), id: \.offset) { _, item in
                let isSelected = item.0 == selected
                Button {
                    onSelect(item.0)
                } label: {
                    Text(item.1)
                        .font(.system(size: 12, weight: isSelected ? .semibold : .regular))
                        .foregroundStyle(isSelected ? Color.white : theme.primaryText)
                        .lineLimit(1)
                        .minimumScaleFactor(0.85)
                        .padding(.horizontal, 9)
                        .padding(.vertical, 5)
                        .background(isSelected ? theme.accent : Color.clear)
                        .clipShape(RoundedRectangle(cornerRadius: 6))
                }
                .buttonStyle(.plain)
            }
        }
        .padding(2)
        .background(theme.chipBackground)
        .clipShape(RoundedRectangle(cornerRadius: 8))
    }
}
