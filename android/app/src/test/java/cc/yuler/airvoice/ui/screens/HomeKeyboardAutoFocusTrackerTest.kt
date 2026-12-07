package cc.yuler.airvoice.ui.screens

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class HomeKeyboardAutoFocusTrackerTest {

    @Test
    fun coldStartWaitsForWindowFocusBeforeRequestingIme() {
        val tracker = HomeKeyboardAutoFocusTracker()

        val beforeWindowFocus = tracker.onStateChanged(
            isResumed = true,
            isOverlayOpen = false,
            isWindowFocused = false
        )
        assertFalse(beforeWindowFocus.shouldClearFocus)
        assertFalse(beforeWindowFocus.shouldRequestFocusAndIme)

        val afterWindowFocus = tracker.onStateChanged(
            isResumed = true,
            isOverlayOpen = false,
            isWindowFocused = true
        )
        assertFalse(afterWindowFocus.shouldClearFocus)
        assertTrue(afterWindowFocus.shouldRequestFocusAndIme)

        // Staying on Home should not re-trigger (e.g. if user manually hides keyboard).
        val steadyState = tracker.onStateChanged(
            isResumed = true,
            isOverlayOpen = false,
            isWindowFocused = true
        )
        assertEquals(HomeKeyboardAutoFocusTracker.Transition(), steadyState)
    }

    @Test
    fun returningFromBackgroundClearsOnPauseAndRefocusesAfterWindowFocus() {
        val tracker = HomeKeyboardAutoFocusTracker()
        assertTrue(
            tracker.onStateChanged(
                isResumed = true,
                isOverlayOpen = false,
                isWindowFocused = true
            ).shouldRequestFocusAndIme
        )

        val paused = tracker.onStateChanged(
            isResumed = false,
            isOverlayOpen = false,
            isWindowFocused = false
        )
        assertTrue(paused.shouldClearFocus)
        assertFalse(paused.shouldRequestFocusAndIme)

        // ON_RESUME often fires slightly before window focus returns.
        val resumedWithoutWindowFocus = tracker.onStateChanged(
            isResumed = true,
            isOverlayOpen = false,
            isWindowFocused = false
        )
        assertFalse(resumedWithoutWindowFocus.shouldClearFocus)
        assertFalse(resumedWithoutWindowFocus.shouldRequestFocusAndIme)

        val resumedWithWindowFocus = tracker.onStateChanged(
            isResumed = true,
            isOverlayOpen = false,
            isWindowFocused = true
        )
        assertFalse(resumedWithWindowFocus.shouldClearFocus)
        assertTrue(resumedWithWindowFocus.shouldRequestFocusAndIme)
    }

    @Test
    fun openingAndClosingOverlayClearsThenRefocuses() {
        val tracker = HomeKeyboardAutoFocusTracker()
        assertTrue(
            tracker.onStateChanged(
                isResumed = true,
                isOverlayOpen = false,
                isWindowFocused = true
            ).shouldRequestFocusAndIme
        )

        val openedSettings = tracker.onStateChanged(
            isResumed = true,
            isOverlayOpen = true,
            isWindowFocused = true
        )
        assertTrue(openedSettings.shouldClearFocus)
        assertFalse(openedSettings.shouldRequestFocusAndIme)

        val closedSettings = tracker.onStateChanged(
            isResumed = true,
            isOverlayOpen = false,
            isWindowFocused = true
        )
        assertFalse(closedSettings.shouldClearFocus)
        assertTrue(closedSettings.shouldRequestFocusAndIme)
    }

    @Test
    fun transientWindowFocusLossWithoutPauseOrOverlayDoesNotForceKeyboardBack() {
        val tracker = HomeKeyboardAutoFocusTracker()
        assertTrue(
            tracker.onStateChanged(
                isResumed = true,
                isOverlayOpen = false,
                isWindowFocused = true
            ).shouldRequestFocusAndIme
        )

        // e.g. user pulled down notification shade while keyboard was manually dismissed.
        val shadeOpened = tracker.onStateChanged(
            isResumed = true,
            isOverlayOpen = false,
            isWindowFocused = false
        )
        assertEquals(HomeKeyboardAutoFocusTracker.Transition(), shadeOpened)

        val shadeClosed = tracker.onStateChanged(
            isResumed = true,
            isOverlayOpen = false,
            isWindowFocused = true
        )
        assertEquals(HomeKeyboardAutoFocusTracker.Transition(), shadeClosed)
    }

    @Test
    fun pauseWhileKeyboardVisibleSuppressesDraftSendEvenWithAutoSendOn() {
        val tracker = HomeKeyboardAutoFocusTracker()
        assertTrue(
            tracker.onStateChanged(
                isResumed = true,
                isOverlayOpen = false,
                isWindowFocused = true
            ).shouldRequestFocusAndIme
        )

        // ON_PAUSE: tracker asks HomeScreen to clear focus (dismisses IME).
        val paused = tracker.onStateChanged(
            isResumed = false,
            isOverlayOpen = false,
            isWindowFocused = false
        )
        assertTrue(paused.shouldClearFocus)

        // HomeScreen sets suppressNextImeSend=true for that clear. Even if the
        // IME-hide event races after resume flags flip, !isResumed alone blocks send;
        // with suppress set (the production pause path), send stays blocked too.
        assertFalse(
            shouldSendDraftOnImeHide(
                suppressNextImeSend = true,
                isOverlayOpen = false,
                isResumed = false
            )
        )
        assertFalse(
            shouldSendDraftOnImeHide(
                suppressNextImeSend = false,
                isOverlayOpen = false,
                isResumed = false
            )
        )
        // Contrast: a real user hide while still on Home with Auto-Send on must send.
        assertTrue(
            shouldSendDraftOnImeHide(
                suppressNextImeSend = false,
                isOverlayOpen = false,
                isResumed = true
            )
        )
    }

    @Test
    fun shouldSendDraftOnImeHideRequiresResumedHomeWithoutSuppressOrOverlay() {
        assertTrue(
            shouldSendDraftOnImeHide(
                suppressNextImeSend = false,
                isOverlayOpen = false,
                isResumed = true
            )
        )
        assertFalse(
            shouldSendDraftOnImeHide(
                suppressNextImeSend = true,
                isOverlayOpen = false,
                isResumed = true
            )
        )
        assertFalse(
            shouldSendDraftOnImeHide(
                suppressNextImeSend = false,
                isOverlayOpen = true,
                isResumed = true
            )
        )
        assertFalse(
            shouldSendDraftOnImeHide(
                suppressNextImeSend = false,
                isOverlayOpen = false,
                isResumed = false
            )
        )
    }

    @Test
    fun imeShowAttemptStopsAfterUserHidesKeyboardThatWasSeenVisible() {
        val monitor = ImeShowAttemptMonitor()

        assertEquals(ImeShowAttemptDecision.CONTINUE, monitor.onVisibility(false))
        assertEquals(ImeShowAttemptDecision.SUCCESS, monitor.onVisibility(true))
        // User dismissed during a later retry delay — do not force the IME back.
        assertEquals(ImeShowAttemptDecision.STOP_USER_HIDDEN, monitor.onVisibility(false))
        assertEquals(ImeShowAttemptDecision.STOP_USER_HIDDEN, monitor.onVisibility(false))
    }

    @Test
    fun imeShowAttemptKeepsRetryingUntilFirstVisibleObservation() {
        val monitor = ImeShowAttemptMonitor()

        assertEquals(ImeShowAttemptDecision.CONTINUE, monitor.onVisibility(false))
        assertEquals(ImeShowAttemptDecision.CONTINUE, monitor.onVisibility(false))
        assertEquals(ImeShowAttemptDecision.SUCCESS, monitor.onVisibility(true))
    }
}
