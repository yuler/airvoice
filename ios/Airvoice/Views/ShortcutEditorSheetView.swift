import SwiftUI

struct ShortcutEditorSheetView: View {
    @ObservedObject var store: ShortcutStore
    @ObservedObject var settings: AppSettings
    let theme: AppTheme

    @Environment(\.dismiss) private var dismiss

    @State private var selectedOS: ShortcutOS
    @State private var showCustomBuilder = false
    @State private var showResetConfirm = false

    init(
        store: ShortcutStore,
        initialOS: ShortcutOS,
        settings: AppSettings,
        theme: AppTheme
    ) {
        self.store = store
        self.settings = settings
        self.theme = theme
        self._selectedOS = State(initialValue: initialOS)
    }

    private var strings: AppStrings { settings.strings }
    private var currentKeys: [ShortcutKey] { store.keys(for: selectedOS) }
    private var recommendedKeys: [ShortcutKey] { store.recommendedAvailable(for: selectedOS) }

    var body: some View {
        NavigationStack {
            VStack(spacing: 0) {
                osSegmentedPicker
                    .padding(.horizontal, 20)
                    .padding(.vertical, 12)
                    .background(theme.background)

                List {
                    currentKeysSection
                    if !recommendedKeys.isEmpty {
                        recommendedSection
                    }
                    actionsSection
                }
                .listStyle(.insetGrouped)
                .scrollContentBackground(.hidden)
                .background(theme.background)
                .environment(\.editMode, .constant(.active))
            }
            .background(theme.background.ignoresSafeArea())
            .navigationTitle(strings.shortcutEditorTitle)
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
            .sheet(isPresented: $showCustomBuilder) {
                CustomShortcutSheetView(
                    os: selectedOS,
                    settings: settings,
                    theme: theme
                ) { shortcut in
                    store.add(for: selectedOS, shortcut: shortcut)
                }
            }
            .alert(strings.shortcutResetConfirmTitle, isPresented: $showResetConfirm) {
                Button(strings.cancel, role: .cancel) {}
                Button(strings.shortcutResetConfirmAction, role: .destructive) {
                    store.reset(for: selectedOS)
                }
            } message: {
                Text(strings.shortcutResetConfirmBody)
            }
        }
        .preferredColorScheme(settings.themeMode.preferredColorScheme)
        .presentationDetents([.large])
        .presentationDragIndicator(.visible)
    }

    // MARK: - OS Picker

    private var osSegmentedPicker: some View {
        HStack(spacing: 4) {
            ForEach(ShortcutOS.allCases) { os in
                let isSelected = selectedOS == os
                Button {
                    selectedOS = os
                } label: {
                    Text(os.displayName)
                        .font(.footnote.weight(isSelected ? .semibold : .regular))
                        .foregroundStyle(isSelected ? Color.white : theme.primaryText)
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
    }

    // MARK: - List Sections

    private var currentKeysSection: some View {
        Section {
            if currentKeys.isEmpty {
                Text(strings.shortcutCurrentKeysEmpty)
                    .font(.footnote)
                    .foregroundStyle(theme.secondaryText)
                    .listRowBackground(theme.secondaryBackground)
            } else {
                ForEach(currentKeys) { shortcut in
                    HStack(spacing: 12) {
                        Text(shortcut.displayLabel(for: selectedOS))
                            .font(.system(size: 13, weight: .semibold, design: .monospaced))
                            .foregroundStyle(theme.primaryText)
                            .padding(.horizontal, 10)
                            .frame(minWidth: 44)
                            .frame(height: 30)
                            .background(theme.chipBackground)
                            .clipShape(RoundedRectangle(cornerRadius: 8))

                        if let detail = comboDetail(for: shortcut) {
                            Text(detail)
                                .font(.system(size: 12, design: .monospaced))
                                .foregroundStyle(theme.secondaryText)
                                .lineLimit(1)
                        }

                        Spacer()
                    }
                    .listRowBackground(theme.secondaryBackground)
                }
                .onMove { source, destination in
                    store.move(for: selectedOS, fromOffsets: source, toOffset: destination)
                }
                .onDelete { offsets in
                    store.remove(for: selectedOS, atOffsets: offsets)
                }
            }
        } header: {
            Text(strings.shortcutCurrentKeysHeader)
                .foregroundStyle(theme.secondaryText)
        }
    }

    private var recommendedSection: some View {
        Section {
            let columns = [GridItem(.adaptive(minimum: 84), spacing: 8)]
            LazyVGrid(columns: columns, alignment: .leading, spacing: 8) {
                ForEach(recommendedKeys) { candidate in
                    Button {
                        let newKey = ShortcutKey(
                            key: candidate.key,
                            modifiers: candidate.modifiers,
                            customLabel: candidate.customLabel
                        )
                        store.add(for: selectedOS, shortcut: newKey)
                    } label: {
                        HStack(spacing: 4) {
                            Image(systemName: "plus")
                                .font(.system(size: 11, weight: .bold))
                                .foregroundStyle(theme.accent)
                            Text(candidate.displayLabel(for: selectedOS))
                                .font(.system(size: 13, weight: .semibold, design: .monospaced))
                                .foregroundStyle(theme.primaryText)
                                .lineLimit(1)
                                .minimumScaleFactor(0.8)
                        }
                        .padding(.horizontal, 10)
                        .frame(maxWidth: .infinity)
                        .frame(height: 34)
                        .background(theme.background)
                        .clipShape(RoundedRectangle(cornerRadius: 12))
                        .overlay(
                            RoundedRectangle(cornerRadius: 12)
                                .stroke(theme.border, lineWidth: 1)
                        )
                    }
                    .buttonStyle(.borderless)
                }
            }
            .padding(.vertical, 6)
            .listRowBackground(theme.secondaryBackground)
        } header: {
            Text(strings.shortcutRecommendedHeader)
                .foregroundStyle(theme.secondaryText)
        }
    }

    private var actionsSection: some View {
        Section {
            Button {
                showCustomBuilder = true
            } label: {
                HStack(spacing: 8) {
                    Image(systemName: "plus.circle.fill")
                        .foregroundStyle(theme.accent)
                    Text(strings.shortcutAddCustom)
                        .font(.subheadline.weight(.medium))
                        .foregroundStyle(theme.accent)
                }
            }
            .buttonStyle(.borderless)
            .listRowBackground(theme.secondaryBackground)

            Button {
                showResetConfirm = true
            } label: {
                Text(strings.shortcutResetDefaults)
                    .font(.subheadline.weight(.medium))
                    .foregroundStyle(theme.statusBarError)
            }
            .buttonStyle(.borderless)
            .listRowBackground(theme.secondaryBackground)
        }
    }

    private func comboDetail(for shortcut: ShortcutKey) -> String? {
        let parts = shortcut.modifiers + [shortcut.key]
        let canonical = parts.joined(separator: "+")
        let label = shortcut.displayLabel(for: selectedOS)
        return canonical.lowercased() == label.lowercased() ? nil : canonical
    }
}
