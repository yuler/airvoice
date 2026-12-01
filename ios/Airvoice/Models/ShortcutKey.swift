import Foundation

enum ShortcutOS: String, CaseIterable, Codable, Identifiable {
    case macos
    case linux
    case windows

    var id: String { rawValue }

    var displayName: String {
        switch self {
        case .macos: "macOS"
        case .linux: "Linux"
        case .windows: "Windows"
        }
    }

    static func fromProtocolOS(_ raw: String?) -> ShortcutOS? {
        guard let normalized = raw?.trimmingCharacters(in: .whitespacesAndNewlines).lowercased() else {
            return nil
        }
        switch normalized {
        case "darwin", "macos":
            return .macos
        case "linux":
            return .linux
        case "windows":
            return .windows
        default:
            return nil
        }
    }

    static func fromStorage(_ raw: String?) -> ShortcutOS {
        guard let raw, let os = ShortcutOS(rawValue: raw) else {
            return .macos
        }
        return os
    }
}

enum ShortcutModifier: String, CaseIterable, Codable, Identifiable {
    case cmd
    case ctrl
    case alt
    case shift

    var id: String { rawValue }

    func symbol(for os: ShortcutOS) -> String {
        switch (os, self) {
        case (.macos, .cmd): "⌘"
        case (.macos, .ctrl): "⌃"
        case (.macos, .alt): "⌥"
        case (.macos, .shift): "⇧"
        case (.linux, .cmd): "Super"
        case (.linux, .ctrl): "Ctrl"
        case (.linux, .alt): "Alt"
        case (.linux, .shift): "Shift"
        case (.windows, .cmd): "Win"
        case (.windows, .ctrl): "Ctrl"
        case (.windows, .alt): "Alt"
        case (.windows, .shift): "Shift"
        }
    }

    func pickerLabel(for os: ShortcutOS) -> String {
        switch (os, self) {
        case (.macos, .cmd): "⌘ Cmd"
        case (.macos, .ctrl): "⌃ Ctrl"
        case (.macos, .alt): "⌥ Opt"
        case (.macos, .shift): "⇧ Shift"
        default: symbol(for: os)
        }
    }

    static func canonicalOrder(_ modifiers: [String]) -> [String] {
        let lowerSet = Set(modifiers.map { $0.lowercased() })
        return allCases.compactMap { lowerSet.contains($0.rawValue) ? $0.rawValue : nil }
    }
}

enum ShortcutKeyCategory: String, CaseIterable, Identifiable {
    case control
    case letters
    case digits
    case function
    case symbols

    var id: String { rawValue }

    func title(strings: AppStrings) -> String {
        switch self {
        case .control: strings.keyCategoryControl
        case .letters: strings.keyCategoryLetters
        case .digits: strings.keyCategoryDigits
        case .function: strings.keyCategoryFunction
        case .symbols: strings.keyCategorySymbols
        }
    }

    var keys: [String] {
        switch self {
        case .control:
            return [
                "enter", "escape", "tab", "backspace", "delete", "space",
                "up", "down", "left", "right", "home", "end", "pageup", "pagedown",
            ]
        case .letters:
            return (UnicodeScalar("a").value...UnicodeScalar("z").value).compactMap {
                UnicodeScalar($0).map(String.init)
            }
        case .digits:
            return (0...9).map(String.init)
        case .function:
            return (1...12).map { "f\($0)" }
        case .symbols:
            return ["-", "=", "[", "]", "\\", ";", "'", ",", ".", "/", "`"]
        }
    }
}

struct ShortcutKey: Identifiable, Codable, Equatable {
    let id: String
    let key: String
    let modifiers: [String]
    var customLabel: String?

    init(
        id: String = UUID().uuidString,
        key: String,
        modifiers: [String] = [],
        customLabel: String? = nil
    ) {
        self.id = id
        self.key = key.lowercased()
        self.modifiers = ShortcutModifier.canonicalOrder(modifiers)
        let trimmed = customLabel?.trimmingCharacters(in: .whitespacesAndNewlines)
        self.customLabel = (trimmed?.isEmpty == false) ? trimmed : nil
    }

    func matchesCombo(_ other: ShortcutKey) -> Bool {
        key.lowercased() == other.key.lowercased()
            && ShortcutModifier.canonicalOrder(modifiers) == ShortcutModifier.canonicalOrder(other.modifiers)
    }

    func displayLabel(for os: ShortcutOS) -> String {
        if let custom = customLabel?.trimmingCharacters(in: .whitespacesAndNewlines), !custom.isEmpty {
            return custom
        }
        let orderedMods = ShortcutModifier.canonicalOrder(modifiers).compactMap(ShortcutModifier.init(rawValue:))
        let hasModifiers = !orderedMods.isEmpty
        let keyLabel = Self.keyDisplayName(key, for: os, hasModifiers: hasModifiers)

        guard hasModifiers else {
            return keyLabel
        }

        if os == .macos {
            let modString = orderedMods.map { $0.symbol(for: .macos) }.joined()
            return modString + keyLabel
        } else {
            let parts = orderedMods.map { $0.symbol(for: os) } + [keyLabel]
            return parts.joined(separator: "+")
        }
    }

    static func keyDisplayName(_ rawKey: String, for os: ShortcutOS, hasModifiers: Bool = false) -> String {
        let k = rawKey.lowercased()
        switch k {
        case "enter": return (os == .macos && hasModifiers) ? "↵" : "Enter"
        case "escape": return "Esc"
        case "tab": return "Tab"
        case "backspace": return "⌫"
        case "delete": return "Del"
        case "space": return "Space"
        case "up": return "↑"
        case "down": return "↓"
        case "left": return "←"
        case "right": return "→"
        case "home": return "Home"
        case "end": return "End"
        case "pageup": return "PgUp"
        case "pagedown": return "PgDn"
        default:
            if k.count == 1, let first = k.first, first.isLetter {
                return k.uppercased()
            }
            if k.hasPrefix("f"), k.count <= 3, Int(k.dropFirst()) != nil {
                return k.uppercased()
            }
            return k
        }
    }
}
