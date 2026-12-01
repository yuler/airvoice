import Foundation
import SwiftUI

@MainActor
final class ShortcutStore: ObservableObject {
    static let shared = ShortcutStore()

    private static let keyPrefix = "shortcutBar.keys."

    private let userDefaults: UserDefaults
    @Published private var keysByOS: [ShortcutOS: [ShortcutKey]] = [:]

    init(userDefaults: UserDefaults = .standard) {
        self.userDefaults = userDefaults
        for os in ShortcutOS.allCases {
            keysByOS[os] = Self.load(for: os, from: userDefaults) ?? Self.defaultKeys(for: os)
        }
    }

    func keys(for os: ShortcutOS) -> [ShortcutKey] {
        keysByOS[os] ?? Self.defaultKeys(for: os)
    }

    func move(for os: ShortcutOS, fromOffsets source: IndexSet, toOffset destination: Int) {
        var list = keys(for: os)
        list.move(fromOffsets: source, toOffset: destination)
        update(list, for: os)
    }

    func remove(for os: ShortcutOS, id: String) {
        var list = keys(for: os)
        list.removeAll { $0.id == id }
        update(list, for: os)
    }

    func remove(for os: ShortcutOS, atOffsets offsets: IndexSet) {
        var list = keys(for: os)
        list.remove(atOffsets: offsets)
        update(list, for: os)
    }

    func add(for os: ShortcutOS, shortcut: ShortcutKey) {
        var list = keys(for: os)
        list.append(shortcut)
        update(list, for: os)
    }

    func reset(for os: ShortcutOS) {
        let defaults = Self.defaultKeys(for: os)
        keysByOS[os] = defaults
        userDefaults.removeObject(forKey: Self.storageKey(for: os))
    }

    func recommendedAvailable(for os: ShortcutOS) -> [ShortcutKey] {
        let current = keys(for: os)
        return Self.recommendedKeys(for: os).filter { candidate in
            !current.contains { $0.matchesCombo(candidate) }
        }
    }

    // MARK: - Persistence

    private func update(_ list: [ShortcutKey], for os: ShortcutOS) {
        keysByOS[os] = list
        if let data = try? JSONEncoder().encode(list) {
            userDefaults.set(data, forKey: Self.storageKey(for: os))
        }
    }

    static func storageKey(for os: ShortcutOS) -> String {
        "\(keyPrefix)\(os.rawValue)"
    }

    private static func load(for os: ShortcutOS, from defaults: UserDefaults) -> [ShortcutKey]? {
        guard let data = defaults.data(forKey: storageKey(for: os)) else { return nil }
        return try? JSONDecoder().decode([ShortcutKey].self, from: data)
    }

    // MARK: - Curated Presets

    static func defaultKeys(for os: ShortcutOS) -> [ShortcutKey] {
        switch os {
        case .macos:
            return [
                ShortcutKey(id: "macos-enter", key: "enter"),
                ShortcutKey(id: "macos-escape", key: "escape"),
                ShortcutKey(id: "macos-tab", key: "tab"),
                ShortcutKey(id: "macos-cmd-c", key: "c", modifiers: ["cmd"]),
                ShortcutKey(id: "macos-cmd-v", key: "v", modifiers: ["cmd"]),
                ShortcutKey(id: "macos-cmd-z", key: "z", modifiers: ["cmd"]),
                ShortcutKey(id: "macos-cmd-a", key: "a", modifiers: ["cmd"]),
                ShortcutKey(id: "macos-ctrl-c", key: "c", modifiers: ["ctrl"]),
            ]
        case .linux:
            return [
                ShortcutKey(id: "linux-enter", key: "enter"),
                ShortcutKey(id: "linux-escape", key: "escape"),
                ShortcutKey(id: "linux-tab", key: "tab"),
                ShortcutKey(id: "linux-ctrl-c", key: "c", modifiers: ["ctrl"]),
                ShortcutKey(id: "linux-ctrl-d", key: "d", modifiers: ["ctrl"]),
                ShortcutKey(id: "linux-ctrl-v", key: "v", modifiers: ["ctrl"]),
                ShortcutKey(id: "linux-ctrl-z", key: "z", modifiers: ["ctrl"]),
                ShortcutKey(id: "linux-ctrl-l", key: "l", modifiers: ["ctrl"]),
            ]
        case .windows:
            return [
                ShortcutKey(id: "windows-enter", key: "enter"),
                ShortcutKey(id: "windows-escape", key: "escape"),
                ShortcutKey(id: "windows-tab", key: "tab"),
                ShortcutKey(id: "windows-ctrl-c", key: "c", modifiers: ["ctrl"]),
                ShortcutKey(id: "windows-ctrl-v", key: "v", modifiers: ["ctrl"]),
                ShortcutKey(id: "windows-ctrl-z", key: "z", modifiers: ["ctrl"]),
                ShortcutKey(id: "windows-ctrl-a", key: "a", modifiers: ["ctrl"]),
                ShortcutKey(id: "windows-alt-tab", key: "tab", modifiers: ["alt"]),
            ]
        }
    }

    static func recommendedKeys(for os: ShortcutOS) -> [ShortcutKey] {
        let sharedTail: [ShortcutKey] = [
            ShortcutKey(id: "\(os.rawValue)-rec-shift-tab", key: "tab", modifiers: ["shift"]),
            ShortcutKey(id: "\(os.rawValue)-rec-backspace", key: "backspace"),
            ShortcutKey(id: "\(os.rawValue)-rec-space", key: "space"),
            ShortcutKey(id: "\(os.rawValue)-rec-up", key: "up"),
            ShortcutKey(id: "\(os.rawValue)-rec-down", key: "down"),
            ShortcutKey(id: "\(os.rawValue)-rec-left", key: "left"),
            ShortcutKey(id: "\(os.rawValue)-rec-right", key: "right"),
        ]

        switch os {
        case .macos:
            return [
                ShortcutKey(id: "macos-rec-cmd-d", key: "d", modifiers: ["cmd"]),
                ShortcutKey(id: "macos-rec-cmd-s", key: "s", modifiers: ["cmd"]),
                ShortcutKey(id: "macos-rec-cmd-w", key: "w", modifiers: ["cmd"]),
                ShortcutKey(id: "macos-rec-cmd-shift-z", key: "z", modifiers: ["cmd", "shift"]),
                ShortcutKey(id: "macos-rec-cmd-enter", key: "enter", modifiers: ["cmd"]),
                ShortcutKey(id: "macos-rec-ctrl-d", key: "d", modifiers: ["ctrl"]),
                ShortcutKey(id: "macos-rec-ctrl-l", key: "l", modifiers: ["ctrl"]),
            ] + sharedTail
        case .linux:
            return [
                ShortcutKey(id: "linux-rec-ctrl-a", key: "a", modifiers: ["ctrl"]),
                ShortcutKey(id: "linux-rec-ctrl-s", key: "s", modifiers: ["ctrl"]),
                ShortcutKey(id: "linux-rec-ctrl-r", key: "r", modifiers: ["ctrl"]),
                ShortcutKey(id: "linux-rec-ctrl-shift-c", key: "c", modifiers: ["ctrl", "shift"]),
                ShortcutKey(id: "linux-rec-ctrl-shift-v", key: "v", modifiers: ["ctrl", "shift"]),
            ] + sharedTail
        case .windows:
            return [
                ShortcutKey(id: "windows-rec-ctrl-s", key: "s", modifiers: ["ctrl"]),
                ShortcutKey(id: "windows-rec-ctrl-y", key: "y", modifiers: ["ctrl"]),
                ShortcutKey(id: "windows-rec-ctrl-w", key: "w", modifiers: ["ctrl"]),
                ShortcutKey(id: "windows-rec-ctrl-enter", key: "enter", modifiers: ["ctrl"]),
                ShortcutKey(id: "windows-rec-win-d", key: "d", modifiers: ["cmd"]),
                ShortcutKey(id: "windows-rec-win-tab", key: "tab", modifiers: ["cmd"]),
            ] + sharedTail
        }
    }
}
