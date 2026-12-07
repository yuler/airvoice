package cc.yuler.airvoice.services

import cc.yuler.airvoice.models.ProtocolMessage
import cc.yuler.airvoice.models.VoicePoint
import cc.yuler.airvoice.ui.i18n.AppStrings
import cc.yuler.airvoice.ui.i18n.remoteVoice
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

enum class RemoteVoiceState {
    IDLE,
    LISTENING
}

object RemoteVoiceError {
    const val APP_NOT_IN_FOREGROUND = "app_not_in_foreground"
    const val ACCESSIBILITY_DISABLED = "accessibility_disabled"
    const val NOT_CALIBRATED = "not_calibrated"
    const val KEYBOARD_NOT_VISIBLE = "keyboard_not_visible"
    const val UNSUPPORTED = "unsupported"
}

class RemoteVoiceController(
    private val scope: CoroutineScope,
    private val calibrationStore: VoiceCalibrationStore,
    private val imeInfoProvider: ImeInfoProvider,
    private val tapDispatcher: TapDispatcher,
    private val sendAck: (ProtocolMessage) -> Boolean,
    private val isAppInForeground: () -> Boolean,
    private val isImeVisible: () -> Boolean,
    private val requestEditorFocusAndKeyboard: () -> Unit,
    private val getEditorTapPoint: () -> VoicePoint? = { null },
    private val getEditorText: () -> String,
    private val sendEditorTextImmediately: (String) -> Unit,
    private val onHapticFeedback: () -> Unit,
    private val stringsProvider: () -> AppStrings,
    private val isEnabled: () -> Boolean = { true },
    private val nowEpochSeconds: () -> Long = { System.currentTimeMillis() / 1000L },
    private val keyboardWaitTimeoutMs: Long = DEFAULT_KEYBOARD_WAIT_TIMEOUT_MS,
    private val keyboardFallbackWaitTimeoutMs: Long = DEFAULT_KEYBOARD_FALLBACK_WAIT_TIMEOUT_MS,
    private val keyboardSettleDelayMs: Long = DEFAULT_KEYBOARD_SETTLE_DELAY_MS,
    private val stopFlushDelayMs: Long = DEFAULT_STOP_FLUSH_DELAY_MS
) {
    private val mutex = Mutex()
    private val _state = MutableStateFlow(RemoteVoiceState.IDLE)
    val state: StateFlow<RemoteVoiceState> = _state.asStateFlow()

    fun handleVoiceCommand(message: ProtocolMessage) {
        if (message.type != "voice") return
        val id = message.id?.takeIf { it.isNotBlank() } ?: return
        scope.launch {
            processVoiceCommand(id, message.action)
        }
    }

    internal suspend fun processVoiceCommand(id: String, action: String?) {
        mutex.withLock {
            val voiceStrings = stringsProvider().remoteVoice
            val effectiveAction = when (action) {
                ACTION_TOGGLE -> if (_state.value == RemoteVoiceState.LISTENING) ACTION_STOP else ACTION_START
                ACTION_START -> ACTION_START
                ACTION_STOP -> ACTION_STOP
                else -> {
                    sendAck(
                        ProtocolMessage.voiceAckError(
                            id = id,
                            code = RemoteVoiceError.UNSUPPORTED,
                            message = voiceStrings.errUnsupported,
                            ts = nowEpochSeconds()
                        )
                    )
                    return
                }
            }

            when (effectiveAction) {
                ACTION_START -> handleStartLocked(id)
                ACTION_STOP -> handleStopLocked(id)
            }
        }
    }

    private suspend fun handleStartLocked(id: String) {
        val voiceStrings = stringsProvider().remoteVoice
        if (!isEnabled()) {
            sendAck(
                ProtocolMessage.voiceAckError(
                    id = id,
                    code = RemoteVoiceError.UNSUPPORTED,
                    message = voiceStrings.errDisabled,
                    ts = nowEpochSeconds()
                )
            )
            return
        }
        if (!isAppInForeground()) {
            sendAck(
                ProtocolMessage.voiceAckError(
                    id = id,
                    code = RemoteVoiceError.APP_NOT_IN_FOREGROUND,
                    message = voiceStrings.errNotInForeground,
                    ts = nowEpochSeconds()
                )
            )
            return
        }
        if (!tapDispatcher.isAvailable) {
            sendAck(
                ProtocolMessage.voiceAckError(
                    id = id,
                    code = RemoteVoiceError.ACCESSIBILITY_DISABLED,
                    message = voiceStrings.errAccessibilityDisabled,
                    ts = nowEpochSeconds()
                )
            )
            return
        }
        val entry = calibrationStore.get(imeInfoProvider.currentKey())
        if (entry == null) {
            sendAck(
                ProtocolMessage.voiceAckError(
                    id = id,
                    code = RemoteVoiceError.NOT_CALIBRATED,
                    message = voiceStrings.errNotCalibrated,
                    ts = nowEpochSeconds()
                )
            )
            return
        }

        if (_state.value == RemoteVoiceState.LISTENING) {
            sendAck(
                ProtocolMessage.voiceAckOk(
                    id = id,
                    state = STATE_LISTENING,
                    ts = nowEpochSeconds()
                )
            )
            return
        }

        if (!isImeVisible()) {
            requestEditorFocusAndKeyboard()
            waitForKeyboard(keyboardWaitTimeoutMs)

            if (!isImeVisible()) {
                val editorPoint = getEditorTapPoint()
                if (editorPoint != null && tapDispatcher.tap(editorPoint.xRatio, editorPoint.yRatio)) {
                    waitForKeyboard(keyboardFallbackWaitTimeoutMs)
                }
            }

            if (!isImeVisible()) {
                sendAck(
                    ProtocolMessage.voiceAckError(
                        id = id,
                        code = RemoteVoiceError.KEYBOARD_NOT_VISIBLE,
                        message = voiceStrings.errKeyboardNotVisible,
                        ts = nowEpochSeconds()
                    )
                )
                return
            }

            if (keyboardSettleDelayMs > 0L) {
                delay(keyboardSettleDelayMs)
            }
        }

        val tapped = tapDispatcher.tap(entry.start.xRatio, entry.start.yRatio)
        if (!tapped) {
            sendAck(
                ProtocolMessage.voiceAckError(
                    id = id,
                    code = RemoteVoiceError.ACCESSIBILITY_DISABLED,
                    message = voiceStrings.errAccessibilityDisabled,
                    ts = nowEpochSeconds()
                )
            )
            return
        }

        onHapticFeedback()
        _state.value = RemoteVoiceState.LISTENING
        sendAck(
            ProtocolMessage.voiceAckOk(
                id = id,
                state = STATE_LISTENING,
                ts = nowEpochSeconds()
            )
        )
    }

    private suspend fun handleStopLocked(id: String) {
        val voiceStrings = stringsProvider().remoteVoice
        when (stopActiveSessionLocked()) {
            StopOutcome.AlreadyIdle, StopOutcome.Stopped -> {
                sendAck(
                    ProtocolMessage.voiceAckOk(
                        id = id,
                        state = STATE_STOPPED,
                        ts = nowEpochSeconds()
                    )
                )
            }
            StopOutcome.AppNotInForeground -> {
                sendAck(
                    ProtocolMessage.voiceAckError(
                        id = id,
                        code = RemoteVoiceError.APP_NOT_IN_FOREGROUND,
                        message = voiceStrings.errNotInForeground,
                        ts = nowEpochSeconds()
                    )
                )
            }
            StopOutcome.AccessibilityDisabled -> {
                sendAck(
                    ProtocolMessage.voiceAckError(
                        id = id,
                        code = RemoteVoiceError.ACCESSIBILITY_DISABLED,
                        message = voiceStrings.errAccessibilityDisabled,
                        ts = nowEpochSeconds()
                    )
                )
            }
            StopOutcome.NotCalibrated -> {
                sendAck(
                    ProtocolMessage.voiceAckError(
                        id = id,
                        code = RemoteVoiceError.NOT_CALIBRATED,
                        message = voiceStrings.errNotCalibrated,
                        ts = nowEpochSeconds()
                    )
                )
            }
        }
    }

    /**
     * Stops an in-progress IME dictation session without sending a host ack.
     * Used when the user disables remote voice trigger while listening.
     */
    fun stopListeningLocally() {
        scope.launch {
            stopListeningLocallySuspended()
        }
    }

    internal suspend fun stopListeningLocallySuspended() {
        mutex.withLock {
            stopActiveSessionLocked()
        }
    }

    private suspend fun stopActiveSessionLocked(): StopOutcome {
        if (_state.value == RemoteVoiceState.IDLE) {
            return StopOutcome.AlreadyIdle
        }

        if (!isAppInForeground()) {
            _state.value = RemoteVoiceState.IDLE
            return StopOutcome.AppNotInForeground
        }
        if (!tapDispatcher.isAvailable) {
            _state.value = RemoteVoiceState.IDLE
            return StopOutcome.AccessibilityDisabled
        }
        val entry = calibrationStore.get(imeInfoProvider.currentKey())
        if (entry == null) {
            _state.value = RemoteVoiceState.IDLE
            return StopOutcome.NotCalibrated
        }

        val stopPoint = entry.effectiveStop
        val tapped = tapDispatcher.tap(stopPoint.xRatio, stopPoint.yRatio)
        if (!tapped) {
            _state.value = RemoteVoiceState.IDLE
            return StopOutcome.AccessibilityDisabled
        }

        onHapticFeedback()
        if (stopFlushDelayMs > 0L) {
            delay(stopFlushDelayMs)
        }

        val text = getEditorText()
        if (text.trim().isNotEmpty()) {
            sendEditorTextImmediately(text)
        }

        _state.value = RemoteVoiceState.IDLE
        return StopOutcome.Stopped
    }

    private suspend fun waitForKeyboard(timeoutMs: Long) {
        if (isImeVisible() || timeoutMs <= 0L) return
        var elapsed = 0L
        while (!isImeVisible() && elapsed < timeoutMs) {
            val step = minOf(KEYBOARD_POLL_INTERVAL_MS, timeoutMs - elapsed)
            delay(step)
            elapsed += step
        }
    }

    fun onTextSent() {
        if (_state.value == RemoteVoiceState.LISTENING) {
            _state.value = RemoteVoiceState.IDLE
        }
    }

    fun resetToIdle() {
        _state.value = RemoteVoiceState.IDLE
    }

    private enum class StopOutcome {
        AlreadyIdle,
        Stopped,
        AppNotInForeground,
        AccessibilityDisabled,
        NotCalibrated
    }

    companion object {
        const val ACTION_TOGGLE = "toggle"
        const val ACTION_START = "start"
        const val ACTION_STOP = "stop"
        const val STATE_LISTENING = "listening"
        const val STATE_STOPPED = "stopped"
        const val DEFAULT_KEYBOARD_WAIT_TIMEOUT_MS = 250L
        const val DEFAULT_KEYBOARD_FALLBACK_WAIT_TIMEOUT_MS = 500L
        const val DEFAULT_KEYBOARD_SETTLE_DELAY_MS = 100L
        const val DEFAULT_STOP_FLUSH_DELAY_MS = 300L
        private const val KEYBOARD_POLL_INTERVAL_MS = 25L
    }
}
