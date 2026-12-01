package cc.yuler.airvoice.services

import android.content.Context
import android.content.SharedPreferences
import cc.yuler.airvoice.models.ShortcutKey
import cc.yuler.airvoice.models.ShortcutOS
import cc.yuler.airvoice.models.ShortcutPresets
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.json.Json

class ShortcutStore(
    private val prefs: SharedPreferences
) {
    constructor(context: Context) : this(
        context.getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)
    )

    private val json = Json { ignoreUnknownKeys = true }
    private val listSerializer = ListSerializer(ShortcutKey.serializer())

    private val _shortcuts = MutableStateFlow(loadAll())
    val shortcuts: StateFlow<Map<ShortcutOS, List<ShortcutKey>>> = _shortcuts.asStateFlow()

    fun keysFor(os: ShortcutOS): List<ShortcutKey> =
        _shortcuts.value[os] ?: ShortcutPresets.defaultsFor(os)

    @Synchronized
    fun add(os: ShortcutOS, shortcut: ShortcutKey) {
        val current = keysFor(os)
        updateGroupLocked(os, current + shortcut)
    }

    @Synchronized
    fun remove(os: ShortcutOS, id: String) {
        val current = keysFor(os)
        val next = current.filterNot { it.id == id }
        if (next.size != current.size) {
            updateGroupLocked(os, next)
        }
    }

    @Synchronized
    fun moveUp(os: ShortcutOS, index: Int) {
        if (index <= 0) return
        reorder(os, index, index - 1)
    }

    @Synchronized
    fun moveDown(os: ShortcutOS, index: Int) {
        val current = keysFor(os)
        if (index < 0 || index >= current.lastIndex) return
        reorder(os, index, index + 1)
    }

    @Synchronized
    fun reorder(os: ShortcutOS, fromIndex: Int, toIndex: Int) {
        val current = keysFor(os)
        if (fromIndex !in current.indices || toIndex !in current.indices || fromIndex == toIndex) {
            return
        }
        val mutable = current.toMutableList()
        val item = mutable.removeAt(fromIndex)
        mutable.add(toIndex, item)
        updateGroupLocked(os, mutable)
    }

    @Synchronized
    fun reset(os: ShortcutOS) {
        val defaults = ShortcutPresets.defaultsFor(os)
        prefs.edit().remove(prefKeyFor(os)).apply()
        val nextMap = _shortcuts.value.toMutableMap()
        nextMap[os] = defaults
        _shortcuts.value = nextMap
    }

    private fun updateGroupLocked(os: ShortcutOS, list: List<ShortcutKey>) {
        val encoded = json.encodeToString(listSerializer, list)
        prefs.edit().putString(prefKeyFor(os), encoded).apply()
        val nextMap = _shortcuts.value.toMutableMap()
        nextMap[os] = list
        _shortcuts.value = nextMap
    }

    private fun loadAll(): Map<ShortcutOS, List<ShortcutKey>> =
        ShortcutOS.entries.associateWith { os -> loadGroup(os) }

    private fun loadGroup(os: ShortcutOS): List<ShortcutKey> {
        val raw = prefs.getString(prefKeyFor(os), null) ?: return ShortcutPresets.defaultsFor(os)
        return try {
            json.decodeFromString(listSerializer, raw)
        } catch (_: Exception) {
            ShortcutPresets.defaultsFor(os)
        }
    }

    companion object {
        internal const val PREFS_NAME = "airvoice_shortcuts"

        internal fun prefKeyFor(os: ShortcutOS): String = "shortcuts_${os.storageValue}"
    }
}
