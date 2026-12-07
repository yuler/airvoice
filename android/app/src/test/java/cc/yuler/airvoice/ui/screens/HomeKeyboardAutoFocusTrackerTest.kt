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
}
