import SwiftUI

struct CustomShortcutSheetView: View {
    let os: ShortcutOS
    let settings: AppSettings
    let theme: AppTheme
    let onAdd: (ShortcutKey) -> Void

    @Environment(\.dismiss) private var dismiss

    @State private var selectedModifiers: Set<ShortcutModifier> = []
    @State private var selectedCategory: ShortcutKeyCategory = .control
    @State private var selectedKey: String = "enter"
    @State private var customLabel: String = ""

    private var strings: AppStrings { settings.strings }

    private var previewShortcut: ShortcutKey {
        let orderedMods = ShortcutModifier.allCases
            .filter { selectedModifiers.contains($0) }
            .map(\.rawValue)
        return ShortcutKey(
            key: selectedKey,
            modifiers: orderedMods,
            customLabel: customLabel
        )
    }

    var body: some View {
        NavigationStack {
            ZStack {
                theme.background.ignoresSafeArea()

                ScrollView {
                    VStack(alignment: .leading, spacing: 20) {
                        previewSection
                        modifiersSection
                        primaryKeySection
                        customLabelSection
                    }
                    .padding(.horizontal, 20)
                    .padding(.top, 12)
                    .padding(.bottom, 28)
                }
            }
            .navigationTitle(strings.customShortcutTitle)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(strings.cancel) {
                        dismiss()
                    }
                    .foregroundStyle(theme.primaryText)
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button(strings.customShortcutAddAction) {
                        onAdd(previewShortcut)
                        dismiss()
                    }
                    .fontWeight(.semibold)
                    .foregroundStyle(theme.accent)
                }
            }
        }
        .preferredColorScheme(settings.themeMode.preferredColorScheme)
        .presentationDetents([.large])
        .presentationDragIndicator(.visible)
    }

    private var previewSection: some View {
        VStack(alignment: .leading, spacing: 8) {
            sectionTitle(strings.customShortcutPreviewLabel)

            HStack {
                Spacer()
                Text(previewShortcut.displayLabel(for: os))
                    .font(.system(size: 16, weight: .semibold, design: .monospaced))
                    .foregroundStyle(theme.primaryText)
                    .padding(.horizontal, 18)
                    .frame(minWidth: 56)
                    .frame(height: 40)
                    .background(theme.secondaryBackground)
                    .clipShape(RoundedRectangle(cornerRadius: 12))
                    .overlay(
                        RoundedRectangle(cornerRadius: 12)
                            .stroke(theme.accent, lineWidth: 1.5)
                    )
                Spacer()
            }
            .padding(.vertical, 12)
            .background(theme.secondaryBackground)
            .clipShape(RoundedRectangle(cornerRadius: 12))
            .overlay(
                RoundedRectangle(cornerRadius: 12)
                    .stroke(theme.border, lineWidth: 1)
            )
        }
    }

    private var modifiersSection: some View {
        VStack(alignment: .leading, spacing: 8) {
            sectionTitle(strings.customShortcutModifiersLabel)

            HStack(spacing: 8) {
                ForEach(ShortcutModifier.allCases) { modifier in
                    let isSelected = selectedModifiers.contains(modifier)
                    Button {
                        if isSelected {
                            selectedModifiers.remove(modifier)
                        } else {
                            selectedModifiers.insert(modifier)
                        }
                    } label: {
                        Text(modifier.pickerLabel(for: os))
                            .font(.system(size: 13, weight: .semibold, design: .monospaced))
                            .foregroundStyle(isSelected ? Color.white : theme.primaryText)
                            .lineLimit(1)
                            .minimumScaleFactor(0.8)
                            .frame(maxWidth: .infinity)
                            .frame(height: 36)
                            .background(isSelected ? theme.accent : theme.secondaryBackground)
                            .clipShape(RoundedRectangle(cornerRadius: 12))
                            .overlay(
                                RoundedRectangle(cornerRadius: 12)
                                    .stroke(isSelected ? theme.accent : theme.border, lineWidth: 1)
                            )
                    }
                    .buttonStyle(.plain)
                }
            }
        }
    }

    private var primaryKeySection: some View {
        VStack(alignment: .leading, spacing: 10) {
            sectionTitle(strings.customShortcutKeyLabel)

            HStack(spacing: 4) {
                ForEach(ShortcutKeyCategory.allCases) { category in
                    let isSelected = selectedCategory == category
                    Button {
                        selectedCategory = category
                    } label: {
                        Text(category.title(strings: strings))
                            .font(.footnote.weight(isSelected ? .semibold : .regular))
                            .foregroundStyle(isSelected ? Color.white : theme.primaryText)
                            .lineLimit(1)
                            .minimumScaleFactor(0.8)
                            .frame(maxWidth: .infinity)
                            .padding(.vertical, 7)
                            .background(isSelected ? theme.accent : Color.clear)
                            .clipShape(RoundedRectangle(cornerRadius: 6))
                    }
                    .buttonStyle(.plain)
                }
            }
            .padding(3)
            .background(theme.chipBackground)
            .clipShape(RoundedRectangle(cornerRadius: 12))

            let columns = [GridItem(.adaptive(minimum: 56), spacing: 8)]
            LazyVGrid(columns: columns, spacing: 8) {
                ForEach(selectedCategory.keys, id: \.self) { key in
                    let isSelected = selectedKey == key
                    let label = ShortcutKey.keyDisplayName(key, for: os, hasModifiers: false)
                    Button {
                        selectedKey = key
                    } label: {
                        Text(label)
                            .font(.system(size: 13, weight: .semibold, design: .monospaced))
                            .foregroundStyle(isSelected ? Color.white : theme.primaryText)
                            .lineLimit(1)
                            .frame(maxWidth: .infinity)
                            .frame(height: 36)
                            .background(isSelected ? theme.accent : theme.secondaryBackground)
                            .clipShape(RoundedRectangle(cornerRadius: 12))
                            .overlay(
                                RoundedRectangle(cornerRadius: 12)
                                    .stroke(isSelected ? theme.accent : theme.border, lineWidth: 1)
                            )
                    }
                    .buttonStyle(.plain)
                }
            }
        }
    }

    private var customLabelSection: some View {
        VStack(alignment: .leading, spacing: 8) {
            sectionTitle(strings.customShortcutCustomLabelTitle)

            TextField(strings.customShortcutCustomLabelPlaceholder, text: $customLabel)
                .font(.subheadline)
                .foregroundStyle(theme.primaryText)
                .padding(.horizontal, 14)
                .padding(.vertical, 12)
                .background(theme.secondaryBackground)
                .clipShape(RoundedRectangle(cornerRadius: 12))
                .overlay(
                    RoundedRectangle(cornerRadius: 12)
                        .stroke(theme.border, lineWidth: 1)
                )
        }
    }

    private func sectionTitle(_ title: String) -> some View {
        Text(title)
            .font(.caption.weight(.medium))
            .foregroundStyle(theme.secondaryText)
            .padding(.horizontal, 4)
    }
}
