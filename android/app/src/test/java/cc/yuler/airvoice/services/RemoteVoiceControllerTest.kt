package cc.yuler.airvoice.services

import android.content.Context
import androidx.test.core.app.ApplicationProvider
import cc.yuler.airvoice.models.ProtocolMessage
import cc.yuler.airvoice.models.VoiceCalibrationKey
import cc.yuler.airvoice.models.VoicePoint
import cc.yuler.airvoice.ui.i18n.EnStrings
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class RemoteVoiceControllerTest {

    private class FakeTapDispatcher(
        override var isAvailable: Boolean = true,
        var nextTapResult: Boolean = true
    ) : TapDispatcher {
        val taps = mutableListOf<Pair<Float, Float>>()

        override suspend fun tap(xRatio: Float, yRatio: Float): Boolean {
            if (!isAvailable) return false
            taps.add(xRatio to yRatio)
            return nextTapResult
        }
    }

    private lateinit var store: VoiceCalibrationStore
    private lateinit var tapDispatcher: FakeTapDispatcher
    private lateinit var scope: CoroutineScope
    private val defaultKey = VoiceCalibrationKey("com.example.ime/.VoiceIme", VoiceCalibrationKey.ORIENTATION_PORTRAIT)

    private var inForeground = true
    private var imeVisible = true
    private var programmaticShowsIme = true
    private var editorTapPoint: VoicePoint? = VoicePoint(0.5f, 0.3f)
    private var editorText = ""
    private var focusRequests = 0
    private var hapticCount = 0
    private val sentAcks = mutableListOf<ProtocolMessage>()
    private val sentTexts = mutableListOf<String>()

    @Before
    fun setUp() {
        val context: Context = ApplicationProvider.getApplicationContext()
        context.getSharedPreferences(VoiceCalibrationStore.PREFS_NAME, Context.MODE_PRIVATE)
            .edit()
            .clear()
            .commit()
        store = VoiceCalibrationStore(context)
        tapDispatcher = FakeTapDispatcher()
        scope = CoroutineScope(Dispatchers.Unconfined + SupervisorJob())
        inForeground = true
        imeVisible = true
        programmaticShowsIme = true
        editorTapPoint = VoicePoint(0.5f, 0.3f)
        editorText = ""
        focusRequests = 0
        hapticCount = 0
        sentAcks.clear()
        sentTexts.clear()
    }

    @After
    fun tearDown() {
        scope.cancel()
    }

    private fun createController(
        keyboardWaitTimeoutMs: Long = 50L,
        keyboardFallbackWaitTimeoutMs: Long = 50L,
        keyboardSettleDelayMs: Long = 0L,
        stopFlushDelayMs: Long = 10L
    ): RemoteVoiceController = RemoteVoiceController(
        scope = scope,
        calibrationStore = store,
        imeInfoProvider = object : ImeInfoProvider {
            override fun currentKey(): VoiceCalibrationKey = defaultKey
        },
        tapDispatcher = tapDispatcher,
        sendAck = { msg ->
            sentAcks.add(msg)
            true
        },
        isAppInForeground = { inForeground },
        isImeVisible = { imeVisible },
        requestEditorFocusAndKeyboard = {
            focusRequests += 1
            if (programmaticShowsIme) {
                imeVisible = true
            }
        },
        getEditorTapPoint = { editorTapPoint },
        getEditorText = { editorText },
        sendEditorTextImmediately = { sentTexts.add(it) },
        onHapticFeedback = { hapticCount += 1 },
        stringsProvider = { EnStrings },
        nowEpochSeconds = { 1733060000L },
        keyboardWaitTimeoutMs = keyboardWaitTimeoutMs,
        keyboardFallbackWaitTimeoutMs = keyboardFallbackWaitTimeoutMs,
        keyboardSettleDelayMs = keyboardSettleDelayMs,
        stopFlushDelayMs = stopFlushDelayMs
    )

    @Test
    fun rejectsWhenAppNotInForeground() = runBlocking {
        inForeground = false
        store.saveStart(defaultKey, VoicePoint(0.5f, 0.85f))
        val controller = createController()

        controller.processVoiceCommand("cmd-1", "toggle")

        assertEquals(RemoteVoiceState.IDLE, controller.state.value)
        assertEquals(1, sentAcks.size)
        assertEquals(false, sentAcks[0].ok)
        assertEquals(RemoteVoiceError.APP_NOT_IN_FOREGROUND, sentAcks[0].code)
        assertTrue(tapDispatcher.taps.isEmpty())
    }

    @Test
    fun rejectsWhenAccessibilityDisabled() = runBlocking {
        tapDispatcher.isAvailable = false
        store.saveStart(defaultKey, VoicePoint(0.5f, 0.85f))
        val controller = createController()

        controller.processVoiceCommand("cmd-2", "start")

        assertEquals(RemoteVoiceState.IDLE, controller.state.value)
        assertEquals(1, sentAcks.size)
        assertEquals(false, sentAcks[0].ok)
        assertEquals(RemoteVoiceError.ACCESSIBILITY_DISABLED, sentAcks[0].code)
    }

    @Test
    fun rejectsWhenNotCalibrated() = runBlocking {
        val controller = createController()

        controller.processVoiceCommand("cmd-3", "start")

        assertEquals(RemoteVoiceState.IDLE, controller.state.value)
        assertEquals(1, sentAcks.size)
        assertEquals(false, sentAcks[0].ok)
        assertEquals(RemoteVoiceError.NOT_CALIBRATED, sentAcks[0].code)
    }

    @Test
    fun rejectsUnsupportedAction() = runBlocking {
        store.saveStart(defaultKey, VoicePoint(0.5f, 0.85f))
        val controller = createController()

        controller.processVoiceCommand("cmd-4", "pause")

        assertEquals(RemoteVoiceState.IDLE, controller.state.value)
        assertEquals(1, sentAcks.size)
        assertEquals(false, sentAcks[0].ok)
        assertEquals(RemoteVoiceError.UNSUPPORTED, sentAcks[0].code)
    }

    @Test
    fun toggleStartAndStopWithSinglePointAndImmediateSend() = runBlocking {
        imeVisible = false
        store.saveStart(defaultKey, VoicePoint(0.5f, 0.88f))
        val controller = createController()

        // First toggle starts listening
        controller.processVoiceCommand("cmd-start", "toggle")

        assertEquals(RemoteVoiceState.LISTENING, controller.state.value)
        assertEquals(1, focusRequests)
        assertEquals(1, hapticCount)
        assertEquals(listOf(0.5f to 0.88f), tapDispatcher.taps)
        assertEquals(1, sentAcks.size)
        assertEquals(true, sentAcks[0].ok)
        assertEquals("listening", sentAcks[0].state)
        assertEquals("cmd-start", sentAcks[0].id)

        // Simulate IME dictating text into editor
        editorText = "hello from remote voice"

        // Second toggle stops listening and flushes text
        controller.processVoiceCommand("cmd-stop", "toggle")

        assertEquals(RemoteVoiceState.IDLE, controller.state.value)
        assertEquals(2, hapticCount)
        assertEquals(listOf(0.5f to 0.88f, 0.5f to 0.88f), tapDispatcher.taps)
        assertEquals(listOf("hello from remote voice"), sentTexts)
        assertEquals(2, sentAcks.size)
        assertEquals(true, sentAcks[1].ok)
        assertEquals("stopped", sentAcks[1].state)
        assertEquals("cmd-stop", sentAcks[1].id)
    }

    @Test
    fun stopUsesSeparateStopPointWhenCalibratedAndSkipsSendWhenEmpty() = runBlocking {
        store.saveStart(defaultKey, VoicePoint(0.5f, 0.88f))
        store.saveStop(defaultKey, VoicePoint(0.82f, 0.91f))
        val controller = createController()

        controller.processVoiceCommand("cmd-1", "start")
        editorText = "   "
        controller.processVoiceCommand("cmd-2", "stop")

        assertEquals(listOf(0.5f to 0.88f, 0.82f to 0.91f), tapDispatcher.taps)
        assertTrue(sentTexts.isEmpty())
        assertEquals(RemoteVoiceState.IDLE, controller.state.value)
        assertEquals("stopped", sentAcks.last().state)
    }

    @Test
    fun autoSendCompletionResetsStateToIdleForNextToggle() = runBlocking {
        store.saveStart(defaultKey, VoicePoint(0.5f, 0.88f))
        val controller = createController()

        controller.processVoiceCommand("cmd-1", "toggle")
        assertEquals(RemoteVoiceState.LISTENING, controller.state.value)

        // Auto-Send commits text while listening
        controller.onTextSent()
        assertEquals(RemoteVoiceState.IDLE, controller.state.value)

        // Next toggle should start listening again (not stop)
        controller.processVoiceCommand("cmd-2", "toggle")
        assertEquals(RemoteVoiceState.LISTENING, controller.state.value)
        assertEquals("listening", sentAcks.last().state)
    }

    @Test
    fun explicitStartWhileListeningAndStopWhileIdleAreIdempotent() = runBlocking {
        store.saveStart(defaultKey, VoicePoint(0.5f, 0.88f))
        val controller = createController()

        // Explicit stop when already idle should not tap
        controller.processVoiceCommand("cmd-0", "stop")
        assertTrue(tapDispatcher.taps.isEmpty())
        assertEquals(true, sentAcks.last().ok)
        assertEquals("stopped", sentAcks.last().state)

        // Explicit start twice should only tap once
        controller.processVoiceCommand("cmd-1", "start")
        controller.processVoiceCommand("cmd-2", "start")
        assertEquals(1, tapDispatcher.taps.size)
        assertEquals("listening", sentAcks.last().state)
        assertFalse(sentAcks.any { it.ok == false })
    }

    @Test
    fun fallsBackToAccessibilityTapOnEditorWhenProgrammaticKeyboardFails() = runBlocking {
        imeVisible = false
        programmaticShowsIme = false
        store.saveStart(defaultKey, VoicePoint(0.5f, 0.88f))

        val fallbackDispatcher = object : TapDispatcher {
            override val isAvailable: Boolean = true
            val taps = mutableListOf<Pair<Float, Float>>()
            override suspend fun tap(xRatio: Float, yRatio: Float): Boolean {
                taps.add(xRatio to yRatio)
                if (xRatio == 0.5f && yRatio == 0.3f) {
                    imeVisible = true
                }
                return true
            }
        }
        val controller = RemoteVoiceController(
            scope = scope,
            calibrationStore = store,
            imeInfoProvider = object : ImeInfoProvider {
                override fun currentKey(): VoiceCalibrationKey = defaultKey
            },
            tapDispatcher = fallbackDispatcher,
            sendAck = { sentAcks.add(it); true },
            isAppInForeground = { true },
            isImeVisible = { imeVisible },
            requestEditorFocusAndKeyboard = { focusRequests += 1 },
            getEditorTapPoint = { VoicePoint(0.5f, 0.3f) },
            getEditorText = { editorText },
            sendEditorTextImmediately = { sentTexts.add(it) },
            onHapticFeedback = { hapticCount += 1 },
            stringsProvider = { EnStrings },
            nowEpochSeconds = { 1733060000L },
            keyboardWaitTimeoutMs = 25L,
            keyboardFallbackWaitTimeoutMs = 50L,
            keyboardSettleDelayMs = 0L,
            stopFlushDelayMs = 10L
        )

        controller.processVoiceCommand("cmd-1", "toggle")

        assertEquals(1, focusRequests)
        assertEquals(listOf(0.5f to 0.3f, 0.5f to 0.88f), fallbackDispatcher.taps)
        assertEquals(RemoteVoiceState.LISTENING, controller.state.value)
        assertEquals(true, sentAcks.last().ok)
        assertEquals("listening", sentAcks.last().state)
    }

    @Test
    fun returnsKeyboardNotVisibleErrorInsteadOfBlindTappingWhenKeyboardNeverOpens() = runBlocking {
        imeVisible = false
        programmaticShowsIme = false
        store.saveStart(defaultKey, VoicePoint(0.5f, 0.88f))
        val controller = createController(keyboardWaitTimeoutMs = 25L, keyboardFallbackWaitTimeoutMs = 25L)

        controller.processVoiceCommand("cmd-1", "toggle")

        // Only the fallback editor tap should occur; voice button must NOT be tapped blindly.
        assertEquals(listOf(0.5f to 0.3f), tapDispatcher.taps)
        assertEquals(RemoteVoiceState.IDLE, controller.state.value)
        assertEquals(false, sentAcks.last().ok)
        assertEquals(RemoteVoiceError.KEYBOARD_NOT_VISIBLE, sentAcks.last().code)
    }

    @Test
    fun stopListeningLocallyWhileListeningTapsStopAndFlushesText() = runBlocking {
        store.saveStart(defaultKey, VoicePoint(0.5f, 0.88f))
        store.saveStop(defaultKey, VoicePoint(0.82f, 0.91f))
        val controller = createController()

        controller.processVoiceCommand("cmd-start", "start")
        assertEquals(RemoteVoiceState.LISTENING, controller.state.value)
        assertEquals(listOf(0.5f to 0.88f), tapDispatcher.taps)
        sentAcks.clear()

        editorText = "dictated while listening"
        controller.stopListeningLocallySuspended()

        assertEquals(RemoteVoiceState.IDLE, controller.state.value)
        assertEquals(listOf(0.5f to 0.88f, 0.82f to 0.91f), tapDispatcher.taps)
        assertEquals(listOf("dictated while listening"), sentTexts)
        assertEquals(2, hapticCount)
        // Local disable must not send a host ack.
        assertTrue(sentAcks.isEmpty())
    }

    @Test
    fun stopListeningLocallyWhenIdleIsNoOp() = runBlocking {
        store.saveStart(defaultKey, VoicePoint(0.5f, 0.88f))
        val controller = createController()

        controller.stopListeningLocallySuspended()

        assertEquals(RemoteVoiceState.IDLE, controller.state.value)
        assertTrue(tapDispatcher.taps.isEmpty())
        assertTrue(sentTexts.isEmpty())
        assertEquals(0, hapticCount)
        assertTrue(sentAcks.isEmpty())
    }

    @Test
    fun rejectsStartWhenRemoteVoiceTriggerDisabled() = runBlocking {
        store.saveStart(defaultKey, VoicePoint(0.5f, 0.88f))
        val controller = RemoteVoiceController(
            scope = scope,
            calibrationStore = store,
            imeInfoProvider = object : ImeInfoProvider {
                override fun currentKey(): VoiceCalibrationKey = defaultKey
            },
            tapDispatcher = tapDispatcher,
            sendAck = { sentAcks.add(it); true },
            isAppInForeground = { true },
            isImeVisible = { true },
            requestEditorFocusAndKeyboard = { focusRequests += 1 },
            getEditorTapPoint = { VoicePoint(0.5f, 0.3f) },
            getEditorText = { editorText },
            sendEditorTextImmediately = { sentTexts.add(it) },
            onHapticFeedback = { hapticCount += 1 },
            stringsProvider = { EnStrings },
            isEnabled = { false },
            nowEpochSeconds = { 1733060000L }
        )

        controller.processVoiceCommand("cmd-1", "toggle")

        assertTrue(tapDispatcher.taps.isEmpty())
        assertEquals(RemoteVoiceState.IDLE, controller.state.value)
        assertEquals(false, sentAcks.last().ok)
        assertEquals(RemoteVoiceError.UNSUPPORTED, sentAcks.last().code)
    }
}
