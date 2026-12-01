package cc.yuler.airvoice.models

import java.util.UUID
import kotlinx.serialization.Serializable

enum class ShortcutOS(val storageValue: String, val displayName: String) {
    MACOS("macos", "macOS"),
    LINUX("linux", "Linux"),
    WINDOWS("windows", "Windows");

    companion object {
        fun fromWireOS(raw: String?): ShortcutOS? = when (raw?.trim()?.lowercase()) {
            "darwin" -> MACOS
            "linux" -> LINUX
            "windows" -> WINDOWS
            else -> null
        }

        fun fromStorage(value: String?): ShortcutOS =
            entries.firstOrNull { it.storageValue == value } ?: MACOS
    }
}

enum class ShortcutModifier(val wireValue: String) {
    CMD("cmd"),
    CTRL("ctrl"),
    ALT("alt"),
    SHIFT("shift");

    fun displayLabel(os: ShortcutOS): String = when (os) {
        ShortcutOS.MACOS -> when (this) {
            CMD -> "⌘"
            CTRL -> "⌃"
            ALT -> "⌥"
            SHIFT -> "⇧"
        }
        ShortcutOS.LINUX -> when (this) {
            CMD -> "Super"
            CTRL -> "Ctrl"
            ALT -> "Alt"
            SHIFT -> "Shift"
        }
        ShortcutOS.WINDOWS -> when (this) {
            CMD -> "Win"
            CTRL -> "Ctrl"
            ALT -> "Alt"
            SHIFT -> "Shift"
        }
    }

    companion object {
        fun fromWire(value: String): ShortcutModifier? =
            entries.firstOrNull { it.wireValue == value.lowercase() }
    }
}

enum class KeyCategory {
    CONTROL,
    LETTERS,
    DIGITS,
    FUNCTION,
    SYMBOLS
}

data class CanonicalKeySpec(
    val wireValue: String,
    val label: String,
    val category: KeyCategory
)

@Serializable
data class ShortcutKey(
    val id: String = UUID.randomUUID().toString(),
    val key: String,
    val modifiers: List<String> = emptyList(),
    val customLabel: String? = null
) {
    fun displayLabel(os: ShortcutOS): String {
        val custom = customLabel?.trim()
        if (!custom.isNullOrEmpty()) return custom
        return formatComboLabel(key, modifiers, os)
    }

    fun sameComboAs(other: ShortcutKey): Boolean =
        key.equals(other.key, ignoreCase = true) &&
            modifiers.map { it.lowercase() }.toSet() == other.modifiers.map { it.lowercase() }.toSet()

    companion object {
        private val MAC_MODIFIER_ORDER = listOf(
            ShortcutModifier.CMD,
            ShortcutModifier.CTRL,
            ShortcutModifier.ALT,
            ShortcutModifier.SHIFT
        )

        private val PC_MODIFIER_ORDER = listOf(
            ShortcutModifier.CTRL,
            ShortcutModifier.ALT,
            ShortcutModifier.SHIFT,
            ShortcutModifier.CMD
        )

        fun formatComboLabel(key: String, modifiers: List<String>, os: ShortcutOS): String {
            val normalizedMods = modifiers.mapNotNull { ShortcutModifier.fromWire(it) }.toSet()
            val normalizedKey = key.lowercase()

            if (normalizedMods.isEmpty()) {
                return ShortcutKeyCatalog.labelFor(normalizedKey)
            }

            return if (os == ShortcutOS.MACOS) {
                val modPrefix = MAC_MODIFIER_ORDER
                    .filter { it in normalizedMods }
                    .joinToString(separator = "") { it.displayLabel(os) }
                val keyPart = when (normalizedKey) {
                    "enter" -> "↵"
                    else -> ShortcutKeyCatalog.labelFor(normalizedKey)
                }
                "$modPrefix$keyPart"
            } else {
                val modPrefix = PC_MODIFIER_ORDER
                    .filter { it in normalizedMods }
                    .joinToString(separator = "+") { it.displayLabel(os) }
                val keyPart = ShortcutKeyCatalog.labelFor(normalizedKey)
                "$modPrefix+$keyPart"
            }
        }
    }
}

object ShortcutKeyCatalog {
    val controlKeys: List<CanonicalKeySpec> = listOf(
        CanonicalKeySpec("enter", "Enter", KeyCategory.CONTROL),
        CanonicalKeySpec("escape", "Esc", KeyCategory.CONTROL),
        CanonicalKeySpec("tab", "Tab", KeyCategory.CONTROL),
        CanonicalKeySpec("backspace", "⌫", KeyCategory.CONTROL),
        CanonicalKeySpec("delete", "Del", KeyCategory.CONTROL),
        CanonicalKeySpec("space", "Space", KeyCategory.CONTROL),
        CanonicalKeySpec("up", "↑", KeyCategory.CONTROL),
        CanonicalKeySpec("down", "↓", KeyCategory.CONTROL),
        CanonicalKeySpec("left", "←", KeyCategory.CONTROL),
        CanonicalKeySpec("right", "→", KeyCategory.CONTROL),
        CanonicalKeySpec("home", "Home", KeyCategory.CONTROL),
        CanonicalKeySpec("end", "End", KeyCategory.CONTROL),
        CanonicalKeySpec("pageup", "PgUp", KeyCategory.CONTROL),
        CanonicalKeySpec("pagedown", "PgDn", KeyCategory.CONTROL)
    )

    val letterKeys: List<CanonicalKeySpec> = ('a'..'z').map { ch ->
        CanonicalKeySpec(ch.toString(), ch.uppercaseChar().toString(), KeyCategory.LETTERS)
    }

    val digitKeys: List<CanonicalKeySpec> = ('0'..'9').map { ch ->
        CanonicalKeySpec(ch.toString(), ch.toString(), KeyCategory.DIGITS)
    }

    val functionKeys: List<CanonicalKeySpec> = (1..12).map { n ->
        CanonicalKeySpec("f$n", "F$n", KeyCategory.FUNCTION)
    }

    val symbolKeys: List<CanonicalKeySpec> = listOf(
        "-", "=", "[", "]", "\\", ";", "'", ",", ".", "/", "`"
    ).map { sym ->
        CanonicalKeySpec(sym, sym, KeyCategory.SYMBOLS)
    }

    val allKeys: List<CanonicalKeySpec> =
        controlKeys + letterKeys + digitKeys + functionKeys + symbolKeys

    private val labelsByWire: Map<String, String> = allKeys.associate { it.wireValue to it.label }

    fun keysForCategory(category: KeyCategory): List<CanonicalKeySpec> = when (category) {
        KeyCategory.CONTROL -> controlKeys
        KeyCategory.LETTERS -> letterKeys
        KeyCategory.DIGITS -> digitKeys
        KeyCategory.FUNCTION -> functionKeys
        KeyCategory.SYMBOLS -> symbolKeys
    }

    fun labelFor(wireValue: String): String {
        val lower = wireValue.lowercase()
        return labelsByWire[lower] ?: wireValue.uppercase()
    }
}

object ShortcutPresets {
    private fun preset(id: String, key: String, vararg modifiers: String): ShortcutKey =
        ShortcutKey(id = id, key = key, modifiers = modifiers.toList())

    fun defaultsFor(os: ShortcutOS): List<ShortcutKey> = when (os) {
        ShortcutOS.MACOS -> listOf(
            preset("mac-enter", "enter"),
            preset("mac-esc", "escape"),
            preset("mac-tab", "tab"),
            preset("mac-cmd-c", "c", "cmd"),
            preset("mac-cmd-v", "v", "cmd"),
            preset("mac-cmd-z", "z", "cmd"),
            preset("mac-cmd-a", "a", "cmd"),
            preset("mac-ctrl-c", "c", "ctrl")
        )
        ShortcutOS.LINUX -> listOf(
            preset("linux-enter", "enter"),
            preset("linux-esc", "escape"),
            preset("linux-tab", "tab"),
            preset("linux-ctrl-c", "c", "ctrl"),
            preset("linux-ctrl-d", "d", "ctrl"),
            preset("linux-ctrl-v", "v", "ctrl"),
            preset("linux-ctrl-z", "z", "ctrl"),
            preset("linux-ctrl-l", "l", "ctrl")
        )
        ShortcutOS.WINDOWS -> listOf(
            preset("win-enter", "enter"),
            preset("win-esc", "escape"),
            preset("win-tab", "tab"),
            preset("win-ctrl-c", "c", "ctrl"),
            preset("win-ctrl-v", "v", "ctrl"),
            preset("win-ctrl-z", "z", "ctrl"),
            preset("win-ctrl-a", "a", "ctrl"),
            preset("win-alt-tab", "tab", "alt")
        )
    }

    fun recommendedFor(os: ShortcutOS): List<ShortcutKey> = when (os) {
        ShortcutOS.MACOS -> listOf(
            preset("rec-mac-cmd-d", "d", "cmd"),
            preset("rec-mac-cmd-s", "s", "cmd"),
            preset("rec-mac-cmd-w", "w", "cmd"),
            preset("rec-mac-cmd-shift-z", "z", "cmd", "shift"),
            preset("rec-mac-cmd-enter", "enter", "cmd"),
            preset("rec-mac-shift-tab", "tab", "shift"),
            preset("rec-mac-ctrl-d", "d", "ctrl"),
            preset("rec-mac-ctrl-l", "l", "ctrl"),
            preset("rec-mac-backspace", "backspace"),
            preset("rec-mac-space", "space"),
            preset("rec-mac-up", "up"),
            preset("rec-mac-down", "down"),
            preset("rec-mac-left", "left"),
            preset("rec-mac-right", "right")
        )
        ShortcutOS.LINUX -> listOf(
            preset("rec-linux-ctrl-a", "a", "ctrl"),
            preset("rec-linux-ctrl-s", "s", "ctrl"),
            preset("rec-linux-ctrl-r", "r", "ctrl"),
            preset("rec-linux-ctrl-shift-c", "c", "ctrl", "shift"),
            preset("rec-linux-ctrl-shift-v", "v", "ctrl", "shift"),
            preset("rec-linux-shift-tab", "tab", "shift"),
            preset("rec-linux-backspace", "backspace"),
            preset("rec-linux-space", "space"),
            preset("rec-linux-up", "up"),
            preset("rec-linux-down", "down"),
            preset("rec-linux-left", "left"),
            preset("rec-linux-right", "right")
        )
        ShortcutOS.WINDOWS -> listOf(
            preset("rec-win-ctrl-s", "s", "ctrl"),
            preset("rec-win-ctrl-y", "y", "ctrl"),
            preset("rec-win-ctrl-w", "w", "ctrl"),
            preset("rec-win-ctrl-enter", "enter", "ctrl"),
            preset("rec-win-win-d", "d", "cmd"),
            preset("rec-win-win-tab", "tab", "cmd"),
            preset("rec-win-shift-tab", "tab", "shift"),
            preset("rec-win-backspace", "backspace"),
            preset("rec-win-space", "space"),
            preset("rec-win-up", "up"),
            preset("rec-win-down", "down"),
            preset("rec-win-left", "left"),
            preset("rec-win-right", "right")
        )
    }
}
