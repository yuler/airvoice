package cc.yuler.airvoice.services

import android.content.Context
import androidx.datastore.preferences.core.edit
import androidx.test.core.app.ApplicationProvider
import cc.yuler.airvoice.models.AppLanguage
import cc.yuler.airvoice.models.AppSettings
import cc.yuler.airvoice.models.LanChannel
import cc.yuler.airvoice.models.PairedHost
import cc.yuler.airvoice.models.PairedHostRegistry
import cc.yuler.airvoice.models.RelayChannel
import cc.yuler.airvoice.models.ThemeMode
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import javax.crypto.KeyGenerator

@RunWith(RobolectricTestRunner::class)
class StorageManagerTest {
    private lateinit var context: Context
    private lateinit var storageManager: StorageManager
    private lateinit var testCipher: TokenCipher

    @Before
    fun setUp() {
        runBlocking {
            context = ApplicationProvider.getApplicationContext()
            val key = KeyGenerator.getInstance("AES").apply { init(256) }.generateKey()
            testCipher = AesGcmTokenCipher { key }
            storageManager = StorageManager(context, testCipher)
            context.dataStore.edit { it.clear() }
        }
    }

    @After
    fun tearDown() {
        runBlocking {
            context.dataStore.edit { it.clear() }
        }
    }

    @Test
    fun testSaveEncryptsTokenAndClearRemovesAll() = runBlocking {
        var info = storageManager.connectionInfoFlow.first()
        assertNull(info.wsUrl)
        assertNull(info.token)
        assertFalse(info.allowRemote)

        storageManager.saveConnection("ws://192.168.1.5:7655/ws", "super-secret-token", allowRemote = true)

        // Raw DataStore must hold ciphertext, never plaintext token.
        val rawPrefs = context.dataStore.data.first()
        assertNull(rawPrefs[StorageManager.KEY_LEGACY_TOKEN])
        val storedCiphertext = rawPrefs[StorageManager.KEY_ENCRYPTED_TOKEN]
        assertNotNull(storedCiphertext)
        assertTrue(storedCiphertext!!.startsWith("v1:"))
        assertFalse(storedCiphertext.contains("super-secret-token"))

        info = storageManager.connectionInfoFlow.first()
        assertEquals("ws://192.168.1.5:7655/ws", info.wsUrl)
        assertEquals("super-secret-token", info.token)
        assertTrue(info.allowRemote)

        storageManager.clearConnection()
        info = storageManager.connectionInfoFlow.first()
        assertNull(info.wsUrl)
        assertNull(info.token)
        assertFalse(info.allowRemote)
    }

    @Test
    fun testLegacyPlaintextTokenMigratesToEncryptedStorage() = runBlocking {
        context.dataStore.edit { prefs ->
            prefs[StorageManager.KEY_WS] = "ws://192.168.1.10:7655/ws"
            prefs[StorageManager.KEY_LEGACY_TOKEN] = "legacy-plain-token"
        }

        val migrated = storageManager.readConnectionAndMigrateLegacy()
        assertEquals("ws://192.168.1.10:7655/ws", migrated.wsUrl)
        assertEquals("legacy-plain-token", migrated.token)

        val rawPrefs = context.dataStore.data.first()
        assertNull(rawPrefs[StorageManager.KEY_LEGACY_TOKEN])
        val encrypted = rawPrefs[StorageManager.KEY_ENCRYPTED_TOKEN]
        assertNotNull(encrypted)
        assertFalse(encrypted!!.contains("legacy-plain-token"))
        assertEquals("legacy-plain-token", storageManager.connectionInfoFlow.first().token)
    }

    @Test
    fun testCorruptedCiphertextReturnsNullToken() = runBlocking {
        context.dataStore.edit { prefs ->
            prefs[StorageManager.KEY_WS] = "ws://192.168.1.10:7655/ws"
            prefs[StorageManager.KEY_ENCRYPTED_TOKEN] = "v1:not-valid-ciphertext"
        }

        val info = storageManager.connectionInfoFlow.first()
        assertEquals("ws://192.168.1.10:7655/ws", info.wsUrl)
        assertNull(info.token)
    }

    @Test
    fun testLegacyThemeKeyReadsCleanlyViaSettingsFlow() = runBlocking {
        assertEquals(ThemeMode.SYSTEM, storageManager.settingsFlow.first().themeMode)
        context.dataStore.edit { prefs -> prefs[StorageManager.KEY_THEME] = "dark" }
        assertEquals(ThemeMode.DARK, storageManager.settingsFlow.first().themeMode)
    }

    @Test
    fun testSettingsPersistenceAndResetPreservesConnection() = runBlocking {
        assertEquals(AppSettings(), storageManager.settingsFlow.first())

        storageManager.saveConnection("ws://192.168.1.5:7655/ws", "keep-token", allowRemote = false)
        val updated = AppSettings(
            themeMode = ThemeMode.DARK,
            language = AppLanguage.EN,
            autoSendEnabled = false,
            autoSendDelayMs = 2500L,
            hapticFeedbackEnabled = false,
            keepScreenAwake = false,
            showInputTips = false,
            sendTimeoutMs = 10000L
        )
        storageManager.saveSettings(updated)

        val saved = storageManager.settingsFlow.first()
        assertEquals(updated, saved)

        storageManager.resetSettings()
        assertEquals(AppSettings(), storageManager.settingsFlow.first())

        val conn = storageManager.connectionInfoFlow.first()
        assertEquals("ws://192.168.1.5:7655/ws", conn.wsUrl)
        assertEquals("keep-token", conn.token)
    }

    @Test
    fun testHybridPairedHostEncryptsAllSecretsAndMigratesLegacy() = runBlocking {
        val relayKey = "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA"
        val host = PairedHost(
            lan = LanChannel(ws = "ws://192.168.1.5:7654/ws", token = "lan-secret-tok"),
            relay = RelayChannel(
                ws = "wss://relay-airvoice.yuler.cc/ws",
                relayKey = relayKey,
                authKey = "custom-auth-secret",
                allowCustomHost = false
            )
        )
        storageManager.savePairedHost(host)

        val rawPrefs = context.dataStore.data.first()
        val encHost = rawPrefs[StorageManager.KEY_PAIRED_HOST_ENC]
        assertNotNull(encHost)
        assertFalse(encHost!!.contains("lan-secret-tok"))
        assertFalse(encHost.contains(relayKey))
        assertFalse(encHost.contains("custom-auth-secret"))

        val loaded = storageManager.pairedHostFlow.first()
        assertEquals(host, loaded)

        storageManager.clearConnection()
        assertNull(storageManager.pairedHostFlow.first())

        // Legacy LAN record migrates cleanly via readPairedHostAndMigrateLegacy
        context.dataStore.edit { prefs ->
            prefs[StorageManager.KEY_WS] = "ws://192.168.1.8:7654/ws"
            prefs[StorageManager.KEY_LEGACY_TOKEN] = "legacy-tok"
        }
        val migrated = storageManager.readPairedHostAndMigrateLegacy()
        assertEquals("ws://192.168.1.8:7654/ws", migrated?.lan?.ws)
        assertEquals("legacy-tok", migrated?.lan?.token)
        assertNull(migrated?.relay)
    }

    @Test
    fun testMultiHostRegistryUpsertSwitchRenameRemoveAndPersistence() = runBlocking {
        val relayKey = "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA"
        val pc1Lan = PairedHost(
            id = "pc-1",
            name = "Work Mac",
            lan = LanChannel(ws = "ws://192.168.1.10:7654/ws", token = "tok-1")
        )
        val pc2Lan = PairedHost(
            id = "pc-2",
            name = "Home PC",
            lan = LanChannel(ws = "ws://192.168.1.20:7654/ws", token = "tok-2")
        )

        var registry = PairedHostRegistry()
            .upsert(pc1Lan, hasExplicitId = true)
            .upsert(pc2Lan, hasExplicitId = true)

        assertEquals(2, registry.hosts.size)
        assertEquals("pc-2", registry.activeHostId)

        // Rename pc-1 and upgrade it to LAN+Relay; custom name must be preserved.
        registry = registry
            .select("pc-1")
            .rename("pc-1", "Studio Mac")
            .upsert(
                PairedHost(
                    id = "pc-1",
                    name = "Work Mac",
                    lan = LanChannel(ws = "ws://192.168.1.10:7654/ws", token = "tok-1-new"),
                    relay = RelayChannel(ws = "wss://relay-airvoice.yuler.cc/ws", relayKey = relayKey)
                ),
                hasExplicitId = true
            )

        assertEquals(2, registry.hosts.size)
        assertEquals("pc-1", registry.activeHostId)
        assertEquals("Studio Mac", registry.activeHost?.displayName)
        assertEquals(true, registry.activeHost?.hasRelay)
        assertEquals(true, registry.activeHost?.hasLan)

        storageManager.savePairedHostRegistry(registry)
        val loaded = storageManager.readPairedHostRegistryAndMigrateLegacy()
        assertEquals(registry, loaded)

        val afterRemove = loaded.remove("pc-1")
        assertEquals(1, afterRemove.hosts.size)
        assertNull(afterRemove.activeHostId)
        assertEquals("pc-2", afterRemove.hosts.first().id)
    }
}
