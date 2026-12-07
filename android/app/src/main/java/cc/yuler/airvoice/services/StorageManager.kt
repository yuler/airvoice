package cc.yuler.airvoice.services

import android.content.Context
import androidx.datastore.preferences.core.MutablePreferences
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.booleanPreferencesKey
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.emptyPreferences
import androidx.datastore.preferences.core.longPreferencesKey
import androidx.datastore.preferences.core.stringPreferencesKey
import androidx.datastore.preferences.preferencesDataStore
import cc.yuler.airvoice.models.AppLanguage
import cc.yuler.airvoice.models.AppSettings
import cc.yuler.airvoice.models.LanChannel
import cc.yuler.airvoice.models.PairedHost
import cc.yuler.airvoice.models.PairedHostRegistry
import cc.yuler.airvoice.models.ShortcutOS
import cc.yuler.airvoice.models.ThemeMode
import java.io.IOException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.Json

internal val Context.dataStore by preferencesDataStore(name = "airvoice_prefs")

private fun Flow<Preferences>.handleIOException(): Flow<Preferences> =
    catch { e -> if (e is IOException) emit(emptyPreferences()) else throw e }

data class ConnectionInfo(
    val wsUrl: String?,
    val token: String?,
    val allowRemote: Boolean = false
)

class StorageManager(
    private val context: Context,
    private val tokenCipher: TokenCipher = AndroidKeystoreTokenCipher()
) {
    private val lenientJson = Json { ignoreUnknownKeys = true }

    companion object {
        internal val KEY_WS = stringPreferencesKey("ws_url")
        internal val KEY_LEGACY_TOKEN = stringPreferencesKey("token")
        internal val KEY_ENCRYPTED_TOKEN = stringPreferencesKey("token_enc")
        internal val KEY_ALLOW_REMOTE = booleanPreferencesKey("allow_remote")
        internal val KEY_PAIRED_HOST_ENC = stringPreferencesKey("paired_host_enc")
        internal val KEY_PAIRED_HOSTS_ENC = stringPreferencesKey("paired_hosts_enc")
        internal val KEY_THEME = stringPreferencesKey("app_theme")
        internal val KEY_LANGUAGE = stringPreferencesKey("app_language")
        internal val KEY_AUTO_SEND_ENABLED = booleanPreferencesKey("auto_send_enabled")
        internal val KEY_AUTO_SEND_DELAY_MS = longPreferencesKey("auto_send_delay_ms")
        internal val KEY_HAPTIC_FEEDBACK = booleanPreferencesKey("haptic_feedback_enabled")
        internal val KEY_KEEP_SCREEN_AWAKE = booleanPreferencesKey("keep_screen_awake")
        internal val KEY_SHOW_INPUT_TIPS = booleanPreferencesKey("show_input_tips")
        internal val KEY_SEND_TIMEOUT_MS = longPreferencesKey("send_timeout_ms")
        internal val KEY_SHOW_SHORTCUT_BAR = booleanPreferencesKey("show_shortcut_bar")
        internal val KEY_DEFAULT_SHORTCUT_OS = stringPreferencesKey("default_shortcut_os")
        internal val KEY_REMOTE_VOICE_ENABLED = booleanPreferencesKey("remote_voice_trigger_enabled")
    }

    val connectionInfoFlow: Flow<ConnectionInfo> = context.dataStore.data
        .handleIOException()
        .map { prefs -> decodeConnectionInfo(prefs) }

    val pairedHostRegistryFlow: Flow<PairedHostRegistry> = context.dataStore.data
        .handleIOException()
        .map { prefs -> decodePairedHostRegistry(prefs) }

    val pairedHostFlow: Flow<PairedHost?> = pairedHostRegistryFlow
        .map { registry -> registry.activeHost }

    val settingsFlow: Flow<AppSettings> = context.dataStore.data
        .handleIOException()
        .map { prefs -> decodeSettings(prefs) }

    private fun decodeSettings(prefs: Preferences): AppSettings = AppSettings(
        themeMode = ThemeMode.fromStorage(prefs[KEY_THEME]),
        language = AppLanguage.fromStorage(prefs[KEY_LANGUAGE]),
        autoSendEnabled = prefs[KEY_AUTO_SEND_ENABLED] ?: true,
        autoSendDelayMs = AppSettings.sanitizeDelayMs(prefs[KEY_AUTO_SEND_DELAY_MS]),
        hapticFeedbackEnabled = prefs[KEY_HAPTIC_FEEDBACK] ?: true,
        keepScreenAwake = prefs[KEY_KEEP_SCREEN_AWAKE] ?: true,
        showInputTips = prefs[KEY_SHOW_INPUT_TIPS] ?: true,
        sendTimeoutMs = AppSettings.sanitizeTimeoutMs(prefs[KEY_SEND_TIMEOUT_MS]),
        showShortcutBar = prefs[KEY_SHOW_SHORTCUT_BAR] ?: true,
        defaultShortcutOS = ShortcutOS.fromStorage(prefs[KEY_DEFAULT_SHORTCUT_OS]),
        remoteVoiceTriggerEnabled = prefs[KEY_REMOTE_VOICE_ENABLED] ?: false
    )

    private fun decodeConnectionInfo(prefs: Preferences): ConnectionInfo {
        val wsUrl = prefs[KEY_WS]
        val encrypted = prefs[KEY_ENCRYPTED_TOKEN]
        val token = when {
            !encrypted.isNullOrEmpty() -> tokenCipher.decrypt(encrypted)
            else -> prefs[KEY_LEGACY_TOKEN]
        }
        val allowRemote = prefs[KEY_ALLOW_REMOTE] ?: false
        return ConnectionInfo(wsUrl = wsUrl, token = token, allowRemote = allowRemote)
    }

    private fun decodePairedHostRegistry(prefs: Preferences): PairedHostRegistry {
        val encryptedRegistry = prefs[KEY_PAIRED_HOSTS_ENC]
        if (!encryptedRegistry.isNullOrEmpty()) {
            val plaintext = tokenCipher.decrypt(encryptedRegistry) ?: return PairedHostRegistry()
            return try {
                val decoded = lenientJson.decodeFromString<PairedHostRegistry>(plaintext)
                val validHosts = decoded.hosts.filter { it.hasAnyChannel }
                val activeId = decoded.activeHostId?.takeIf { id -> validHosts.any { it.id == id } }
                PairedHostRegistry(hosts = validHosts, activeHostId = activeId)
            } catch (_: Exception) {
                PairedHostRegistry()
            }
        }
        val legacyHost = decodePairedHost(prefs)
        if (legacyHost != null && legacyHost.hasAnyChannel) {
            return PairedHostRegistry(hosts = listOf(legacyHost), activeHostId = legacyHost.id)
        }
        return PairedHostRegistry()
    }

    private fun decodePairedHost(prefs: Preferences): PairedHost? {
        val encryptedHost = prefs[KEY_PAIRED_HOST_ENC]
        if (!encryptedHost.isNullOrEmpty()) {
            val plaintext = tokenCipher.decrypt(encryptedHost) ?: return null
            return try {
                lenientJson.decodeFromString<PairedHost>(plaintext).takeIf { it.hasAnyChannel }
            } catch (_: Exception) {
                null
            }
        }
        val legacy = decodeConnectionInfo(prefs)
        if (!legacy.wsUrl.isNullOrEmpty() && !legacy.token.isNullOrEmpty()) {
            return PairedHost(
                lan = LanChannel(
                    ws = legacy.wsUrl,
                    token = legacy.token,
                    allowRemote = legacy.allowRemote
                )
            )
        }
        return null
    }

    private suspend fun editPrefs(block: (MutablePreferences) -> Unit) {
        withContext(Dispatchers.IO) {
            context.dataStore.edit(block)
        }
    }

    /**
     * Reads stored connection credentials and migrates any legacy plaintext token
     * into Keystore-encrypted storage, purging the plaintext preference key.
     */
    suspend fun readConnectionAndMigrateLegacy(): ConnectionInfo = withContext(Dispatchers.IO) {
        val prefs = context.dataStore.data.handleIOException().first()
        val legacyToken = prefs[KEY_LEGACY_TOKEN]
        val encryptedToken = prefs[KEY_ENCRYPTED_TOKEN]

        if (!legacyToken.isNullOrEmpty() && encryptedToken.isNullOrEmpty()) {
            val encrypted = tokenCipher.encrypt(legacyToken)
            context.dataStore.edit { editable ->
                editable[KEY_ENCRYPTED_TOKEN] = encrypted
                editable.remove(KEY_LEGACY_TOKEN)
            }
            return@withContext ConnectionInfo(
                wsUrl = prefs[KEY_WS],
                token = legacyToken,
                allowRemote = prefs[KEY_ALLOW_REMOTE] ?: false
            )
        } else if (legacyToken != null) {
            context.dataStore.edit { editable ->
                editable.remove(KEY_LEGACY_TOKEN)
            }
        }

        decodeConnectionInfo(prefs)
    }

    /**
     * Reads the persisted PairedHostRegistry, migrating any legacy single-host
     * or LAN-only connection record into multi-host encrypted storage if needed.
     */
    suspend fun readPairedHostRegistryAndMigrateLegacy(): PairedHostRegistry = withContext(Dispatchers.IO) {
        val prefs = context.dataStore.data.handleIOException().first()
        if (!prefs[KEY_PAIRED_HOSTS_ENC].isNullOrEmpty()) {
            return@withContext decodePairedHostRegistry(prefs)
        }
        val legacyHost = readPairedHostAndMigrateLegacy()
        if (legacyHost != null && legacyHost.hasAnyChannel) {
            val registry = PairedHostRegistry(hosts = listOf(legacyHost), activeHostId = legacyHost.id)
            savePairedHostRegistry(registry)
            return@withContext registry
        }
        PairedHostRegistry()
    }

    suspend fun savePairedHostRegistry(registry: PairedHostRegistry) {
        val validHosts = registry.hosts.filter { it.hasAnyChannel }
        val activeId = registry.activeHostId?.takeIf { id -> validHosts.any { it.id == id } }
        val normalized = PairedHostRegistry(hosts = validHosts, activeHostId = activeId)
        val encoded = lenientJson.encodeToString(PairedHostRegistry.serializer(), normalized)
        val encryptedRegistry = tokenCipher.encrypt(encoded)
        val activeHost = normalized.activeHost
        editPrefs { prefs ->
            prefs[KEY_PAIRED_HOSTS_ENC] = encryptedRegistry
            if (activeHost != null) {
                val singleEncoded = lenientJson.encodeToString(PairedHost.serializer(), activeHost)
                prefs[KEY_PAIRED_HOST_ENC] = tokenCipher.encrypt(singleEncoded)
                val lan = activeHost.lan
                if (lan != null) {
                    prefs[KEY_WS] = lan.ws
                    prefs[KEY_ENCRYPTED_TOKEN] = tokenCipher.encrypt(lan.token)
                    prefs[KEY_ALLOW_REMOTE] = lan.allowRemote
                } else {
                    prefs.remove(KEY_WS)
                    prefs.remove(KEY_ENCRYPTED_TOKEN)
                    prefs.remove(KEY_ALLOW_REMOTE)
                }
            } else {
                prefs.remove(KEY_PAIRED_HOST_ENC)
                prefs.remove(KEY_WS)
                prefs.remove(KEY_ENCRYPTED_TOKEN)
                prefs.remove(KEY_ALLOW_REMOTE)
            }
            prefs.remove(KEY_LEGACY_TOKEN)
        }
    }

    /**
     * Reads the persisted PairedHost (migrating any legacy LAN-only connection record
     * into encrypted PairedHost storage if needed).
     */
    suspend fun readPairedHostAndMigrateLegacy(): PairedHost? = withContext(Dispatchers.IO) {
        val prefs = context.dataStore.data.handleIOException().first()
        if (!prefs[KEY_PAIRED_HOSTS_ENC].isNullOrEmpty()) {
            return@withContext decodePairedHostRegistry(prefs).activeHost
        }
        if (!prefs[KEY_PAIRED_HOST_ENC].isNullOrEmpty()) {
            return@withContext decodePairedHost(prefs)
        }
        val legacy = readConnectionAndMigrateLegacy()
        if (!legacy.wsUrl.isNullOrEmpty() && !legacy.token.isNullOrEmpty()) {
            val host = PairedHost(
                lan = LanChannel(
                    ws = legacy.wsUrl,
                    token = legacy.token,
                    allowRemote = legacy.allowRemote
                )
            )
            savePairedHost(host)
            return@withContext host
        }
        null
    }

    suspend fun savePairedHost(host: PairedHost) {
        savePairedHostRegistry(PairedHostRegistry(hosts = listOf(host), activeHostId = host.id))
    }

    suspend fun saveConnection(wsUrl: String, token: String, allowRemote: Boolean = false) {
        val host = PairedHost(
            lan = LanChannel(ws = wsUrl, token = token, allowRemote = allowRemote)
        )
        savePairedHost(host)
    }

    suspend fun clearConnection() {
        editPrefs { prefs ->
            prefs.remove(KEY_PAIRED_HOSTS_ENC)
            prefs.remove(KEY_PAIRED_HOST_ENC)
            prefs.remove(KEY_WS)
            prefs.remove(KEY_ENCRYPTED_TOKEN)
            prefs.remove(KEY_LEGACY_TOKEN)
            prefs.remove(KEY_ALLOW_REMOTE)
        }
    }

    suspend fun saveSettings(settings: AppSettings) {
        editPrefs { prefs ->
            prefs[KEY_THEME] = settings.themeMode.storageValue
            prefs[KEY_LANGUAGE] = settings.language.storageValue
            prefs[KEY_AUTO_SEND_ENABLED] = settings.autoSendEnabled
            prefs[KEY_AUTO_SEND_DELAY_MS] = AppSettings.sanitizeDelayMs(settings.autoSendDelayMs)
            prefs[KEY_HAPTIC_FEEDBACK] = settings.hapticFeedbackEnabled
            prefs[KEY_KEEP_SCREEN_AWAKE] = settings.keepScreenAwake
            prefs[KEY_SHOW_INPUT_TIPS] = settings.showInputTips
            prefs[KEY_SEND_TIMEOUT_MS] = AppSettings.sanitizeTimeoutMs(settings.sendTimeoutMs)
            prefs[KEY_SHOW_SHORTCUT_BAR] = settings.showShortcutBar
            prefs[KEY_DEFAULT_SHORTCUT_OS] = settings.defaultShortcutOS.storageValue
            prefs[KEY_REMOTE_VOICE_ENABLED] = settings.remoteVoiceTriggerEnabled
        }
    }

    /**
     * One-time migration for existing users who calibrated remote voice before
     * the explicit enable/disable toggle existed.
     */
    suspend fun migrateRemoteVoiceIfCalibrated(hasCalibrations: Boolean) {
        if (!hasCalibrations) return
        editPrefs { prefs ->
            if (prefs[KEY_REMOTE_VOICE_ENABLED] == null) {
                prefs[KEY_REMOTE_VOICE_ENABLED] = true
            }
        }
    }

    /**
     * Resets all user preferences back to defaults while preserving paired connection credentials.
     */
    suspend fun resetSettings() {
        editPrefs { prefs ->
            prefs.remove(KEY_THEME)
            prefs.remove(KEY_LANGUAGE)
            prefs.remove(KEY_AUTO_SEND_ENABLED)
            prefs.remove(KEY_AUTO_SEND_DELAY_MS)
            prefs.remove(KEY_HAPTIC_FEEDBACK)
            prefs.remove(KEY_KEEP_SCREEN_AWAKE)
            prefs.remove(KEY_SHOW_INPUT_TIPS)
            prefs.remove(KEY_SEND_TIMEOUT_MS)
            prefs.remove(KEY_SHOW_SHORTCUT_BAR)
            prefs.remove(KEY_DEFAULT_SHORTCUT_OS)
            prefs.remove(KEY_REMOTE_VOICE_ENABLED)
        }
    }
}
