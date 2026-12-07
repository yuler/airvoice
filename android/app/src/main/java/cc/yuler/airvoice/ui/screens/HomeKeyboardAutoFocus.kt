package cc.yuler.airvoice.ui.screens

import android.app.Activity
import android.content.Context
import android.content.ContextWrapper
import android.view.View
import android.view.Window
import android.view.inputmethod.InputMethodManager
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.focus.FocusManager
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.platform.SoftwareKeyboardController
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import kotlinx.coroutines.delay
import kotlin.math.min

/**
 * Pure state machine deciding when HomeScreen should clear editor focus or request
 * a fresh editor focus + soft keyboard show.
 *
 * Triggers on:
 * - Cold start / entering HomeScreen composition (initial pending request = true)
 * - Returning from background (ON_PAUSE -> ON_RESUME)
 * - Closing any overlay (Settings, ShortcutEditor, pairing confirmation dialog)
 *
 * Waits until the Activity is resumed, no overlay is open, and the window has focus
 * (avoiding Android's silent IME drop when `isWindowFocused == false`). Does NOT
 * re-open the keyboard when the user manually dismisses it while staying on Home.
 */
internal class HomeKeyboardAutoFocusTracker {
    data class Transition(
        val shouldClearFocus: Boolean = false,
        val shouldRequestFocusAndIme: Boolean = false
    )

    private var pendingFocusRequest = true
    private var prevResumed: Boolean? = null
    private var prevOverlayOpen: Boolean? = null

    fun onStateChanged(
        isResumed: Boolean,
        isOverlayOpen: Boolean,
        isWindowFocused: Boolean
    ): Transition {
        val leftForeground = prevResumed == true && !isResumed
        val openedOverlay = prevOverlayOpen == false && isOverlayOpen
        val enteredWithOverlay = prevOverlayOpen == null && isOverlayOpen

        prevResumed = isResumed
        prevOverlayOpen = isOverlayOpen

        var shouldClearFocus = false
        if (leftForeground || openedOverlay || enteredWithOverlay) {
            pendingFocusRequest = true
            shouldClearFocus = true
        }

        val canFocusNow = isResumed && !isOverlayOpen && isWindowFocused
        val shouldRequestFocusAndIme = if (canFocusNow && pendingFocusRequest) {
            pendingFocusRequest = false
            true
        } else {
            false
        }

        return Transition(
            shouldClearFocus = shouldClearFocus,
            shouldRequestFocusAndIme = shouldRequestFocusAndIme
        )
    }
}

/**
 * Whether an IME hide should flush the draft via Auto-Send.
 *
 * Programmatic hides (pause / overlay / chrome buttons) must suppress the send.
 * Also require the Activity to still be resumed so a backgrounding-driven IME
 * collapse cannot race into [cc.yuler.airvoice.ui.viewmodel.AirvoiceViewModel.triggerImmediateSend].
 */
internal fun shouldSendDraftOnImeHide(
    suppressNextImeSend: Boolean,
    isOverlayOpen: Boolean,
    isResumed: Boolean
): Boolean = !suppressNextImeSend && !isOverlayOpen && isResumed

internal enum class ImeShowAttemptDecision {
    SUCCESS,
    STOP_USER_HIDDEN,
    CONTINUE
}

/**
 * Tracks IME visibility across one [focusEditorAndShowKeyboard] attempt.
 * Once the keyboard has been observed visible, a later hide is treated as the
 * user dismissing it — retries must stop instead of forcing the IME back.
 */
internal class ImeShowAttemptMonitor {
    private var sawVisible = false

    fun onVisibility(visible: Boolean): ImeShowAttemptDecision {
        if (visible) {
            sawVisible = true
            return ImeShowAttemptDecision.SUCCESS
        }
        if (sawVisible) {
            return ImeShowAttemptDecision.STOP_USER_HIDDEN
        }
        return ImeShowAttemptDecision.CONTINUE
    }
}

private val IME_RETRY_DELAYS_MS = longArrayOf(0L, 140L, 260L)
private const val IME_SETTLE_CHECK_DELAY_MS = 120L
private const val IME_VISIBILITY_POLL_MS = 40L

/**
 * Reliably focuses the Compose editor and pops up the Android IME across OEMs and
 * third-party keyboards without requiring Accessibility permissions.
 *
 * Combines FocusRequester, Compose SoftwareKeyboardController, WindowInsetsControllerCompat,
 * and InputMethodManager with a bounded retry loop that stops as soon as the IME is visible,
 * or once the user hides it after it was shown.
 */
internal suspend fun focusEditorAndShowKeyboard(
    focusManager: FocusManager,
    focusRequester: FocusRequester,
    keyboardController: SoftwareKeyboardController?,
    hostView: View,
    isImeVisible: () -> Boolean,
    canStillShow: () -> Boolean
) {
    withFrameNanos { }
    if (!canStillShow()) return

    val monitor = ImeShowAttemptMonitor()

    suspend fun shouldStopForImeVisibility(): Boolean {
        return when (monitor.onVisibility(isImeVisible())) {
            ImeShowAttemptDecision.SUCCESS,
            ImeShowAttemptDecision.STOP_USER_HIDDEN -> true
            ImeShowAttemptDecision.CONTINUE -> false
        }
    }

    suspend fun delayObservingIme(totalDelayMs: Long): Boolean {
        var remaining = totalDelayMs
        while (remaining > 0L) {
            val slice = min(IME_VISIBILITY_POLL_MS, remaining)
            delay(slice)
            remaining -= slice
            if (!canStillShow() || shouldStopForImeVisibility()) return true
        }
        return false
    }

    for ((attempt, delayMs) in IME_RETRY_DELAYS_MS.withIndex()) {
        if (delayMs > 0L && delayObservingIme(delayMs)) return
        if (!canStillShow() || shouldStopForImeVisibility()) return

        if (attempt > 0) {
            focusManager.clearFocus(force = true)
            withFrameNanos { }
            if (!canStillShow() || shouldStopForImeVisibility()) return
        }

        runCatching { focusRequester.requestFocus() }
        withFrameNanos { }
        if (!canStillShow()) return

        keyboardController?.show()
        showSoftInputNative(hostView)

        if (delayObservingIme(IME_SETTLE_CHECK_DELAY_MS)) return
    }
}

private fun showSoftInputNative(view: View) {
    findWindow(view)?.let { window ->
        WindowCompat.getInsetsController(window, view).show(WindowInsetsCompat.Type.ime())
    }
    val imm = view.context.getSystemService(Context.INPUT_METHOD_SERVICE) as? InputMethodManager
        ?: return
    val target = view.findFocus() ?: view
    imm.showSoftInput(target, InputMethodManager.SHOW_IMPLICIT)
}

private fun findWindow(view: View): Window? {
    var ctx: Context? = view.context
    while (ctx is ContextWrapper) {
        if (ctx is Activity) return ctx.window
        ctx = ctx.baseContext
    }
    return null
}
