package cc.yuler.airvoice.services

import android.content.Context
import android.content.SharedPreferences
import android.content.res.Configuration
import android.provider.Settings
import cc.yuler.airvoice.models.VoiceCalibrationEntry
import cc.yuler.airvoice.models.VoiceCalibrationKey
import cc.yuler.airvoice.models.VoicePoint
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.serialization.builtins.MapSerializer
import kotlinx.serialization.builtins.serializer
import kotlinx.serialization.json.Json

interface ImeInfoProvider {
    fun currentKey(): VoiceCalibrationKey
}

class AndroidImeInfoProvider(private val context: Context) : ImeInfoProvider {
    override fun currentKey(): VoiceCalibrationKey {
        val imeId = try {
            Settings.Secure.getString(context.contentResolver, Settings.Secure.DEFAULT_INPUT_METHOD)
                ?.trim()
                ?.takeIf { it.isNotEmpty() }
                ?: VoiceCalibrationKey.DEFAULT_IME_ID
        } catch (_: Exception) {
            VoiceCalibrationKey.DEFAULT_IME_ID
        }
        val orientation = if (context.resources.configuration.orientation == Configuration.ORIENTATION_LANDSCAPE) {
            VoiceCalibrationKey.ORIENTATION_LANDSCAPE
        } else {
            VoiceCalibrationKey.ORIENTATION_PORTRAIT
        }
        return VoiceCalibrationKey(imeId = imeId, orientation = orientation)
    }
}

class VoiceCalibrationStore(
    private val prefs: SharedPreferences
) {
    constructor(context: Context) : this(
        context.getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)
    )

    private val json = Json { ignoreUnknownKeys = true }
    private val mapSerializer = MapSerializer(String.serializer(), VoiceCalibrationEntry.serializer())

    private val _calibrations = MutableStateFlow(loadAll())
    val calibrations: StateFlow<Map<String, VoiceCalibrationEntry>> = _calibrations.asStateFlow()

    fun get(key: VoiceCalibrationKey): VoiceCalibrationEntry? =
        _calibrations.value[key.storageKey]

    @Synchronized
    fun saveStart(key: VoiceCalibrationKey, point: VoicePoint) {
        val clamped = point.clamped()
        val next = _calibrations.value.toMutableMap()
        val existing = next[key.storageKey]
        next[key.storageKey] = existing?.copy(start = clamped) ?: VoiceCalibrationEntry(start = clamped)
        persistLocked(next)
    }

    @Synchronized
    fun saveStop(key: VoiceCalibrationKey, point: VoicePoint) {
        val clamped = point.clamped()
        val next = _calibrations.value.toMutableMap()
        val existing = next[key.storageKey]
        next[key.storageKey] = if (existing != null) {
            existing.copy(stop = clamped)
        } else {
            VoiceCalibrationEntry(start = clamped, stop = clamped)
        }
        persistLocked(next)
    }

    @Synchronized
    fun clear(key: VoiceCalibrationKey) {
        val next = _calibrations.value.toMutableMap()
        if (next.remove(key.storageKey) != null) {
            persistLocked(next)
        }
    }

    @Synchronized
    fun clearAll() {
        prefs.edit().remove(KEY_CALIBRATIONS).apply()
        _calibrations.value = emptyMap()
    }

    private fun persistLocked(map: Map<String, VoiceCalibrationEntry>) {
        val encoded = json.encodeToString(mapSerializer, map)
        prefs.edit().putString(KEY_CALIBRATIONS, encoded).apply()
        _calibrations.value = map
    }

    private fun loadAll(): Map<String, VoiceCalibrationEntry> {
        val raw = prefs.getString(KEY_CALIBRATIONS, null) ?: return emptyMap()
        return try {
            json.decodeFromString(mapSerializer, raw)
        } catch (_: Exception) {
            emptyMap()
        }
    }

    companion object {
        internal const val PREFS_NAME = "airvoice_voice_calibration"
        internal const val KEY_CALIBRATIONS = "calibrations_v1"
    }
}
