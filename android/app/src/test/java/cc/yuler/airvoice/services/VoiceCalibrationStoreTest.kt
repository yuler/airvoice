package cc.yuler.airvoice.services

import android.content.Context
import androidx.test.core.app.ApplicationProvider
import cc.yuler.airvoice.models.VoiceCalibrationKey
import cc.yuler.airvoice.models.VoicePoint
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class VoiceCalibrationStoreTest {

    private lateinit var context: Context
    private lateinit var store: VoiceCalibrationStore

    @Before
    fun setUp() {
        context = ApplicationProvider.getApplicationContext()
        context.getSharedPreferences(VoiceCalibrationStore.PREFS_NAME, Context.MODE_PRIVATE)
            .edit()
            .clear()
            .commit()
        store = VoiceCalibrationStore(context)
    }

    @Test
    fun saveAndReloadPerImeAndOrientation() {
        val doubaoPortrait = VoiceCalibrationKey("com.bytedance.ime/.DoubaoIme", VoiceCalibrationKey.ORIENTATION_PORTRAIT)
        val doubaoLandscape = VoiceCalibrationKey("com.bytedance.ime/.DoubaoIme", VoiceCalibrationKey.ORIENTATION_LANDSCAPE)
        val gboardPortrait = VoiceCalibrationKey("com.google.android.inputmethod.latin/.LatinIME", VoiceCalibrationKey.ORIENTATION_PORTRAIT)

        store.saveStart(doubaoPortrait, VoicePoint(0.5f, 0.88f))
        store.saveStart(gboardPortrait, VoicePoint(0.9f, 0.72f))

        assertNull(store.get(doubaoLandscape))
        assertEquals(VoicePoint(0.5f, 0.88f), store.get(doubaoPortrait)?.start)
        assertEquals(VoicePoint(0.5f, 0.88f), store.get(doubaoPortrait)?.effectiveStop)
        assertEquals(VoicePoint(0.9f, 0.72f), store.get(gboardPortrait)?.start)

        // Reload from SharedPreferences
        val reloaded = VoiceCalibrationStore(context)
        assertEquals(VoicePoint(0.5f, 0.88f), reloaded.get(doubaoPortrait)?.start)
        assertEquals(VoicePoint(0.9f, 0.72f), reloaded.get(gboardPortrait)?.start)
        assertNull(reloaded.get(doubaoLandscape))
    }

    @Test
    fun separateStopPointOverridesFallbackAndSurvivesStartUpdate() {
        val key = VoiceCalibrationKey("com.tencent.wetype/.WeTypeIme", VoiceCalibrationKey.ORIENTATION_PORTRAIT)
        store.saveStart(key, VoicePoint(0.5f, 0.85f))
        assertEquals(VoicePoint(0.5f, 0.85f), store.get(key)?.effectiveStop)

        store.saveStop(key, VoicePoint(0.8f, 0.92f))
        val afterStop = store.get(key)!!
        assertEquals(VoicePoint(0.5f, 0.85f), afterStop.start)
        assertEquals(VoicePoint(0.8f, 0.92f), afterStop.stop)
        assertEquals(VoicePoint(0.8f, 0.92f), afterStop.effectiveStop)

        store.saveStart(key, VoicePoint(0.45f, 0.86f))
        val afterStartUpdate = store.get(key)!!
        assertEquals(VoicePoint(0.45f, 0.86f), afterStartUpdate.start)
        assertEquals(VoicePoint(0.8f, 0.92f), afterStartUpdate.effectiveStop)
    }

    @Test
    fun clampsOutOfBoundsCoordinatesAndClearsEntries() {
        val keyA = VoiceCalibrationKey("ime.a", VoiceCalibrationKey.ORIENTATION_PORTRAIT)
        val keyB = VoiceCalibrationKey("ime.b", VoiceCalibrationKey.ORIENTATION_PORTRAIT)

        store.saveStart(keyA, VoicePoint(-0.2f, 1.5f))
        store.saveStart(keyB, VoicePoint(0.3f, 0.7f))

        assertEquals(VoicePoint(0f, 1f), store.get(keyA)?.start)

        store.clear(keyA)
        assertNull(store.get(keyA))
        assertEquals(VoicePoint(0.3f, 0.7f), store.get(keyB)?.start)

        store.clearAll()
        assertNull(store.get(keyB))
    }
}
