package cc.yuler.airvoice.services

import android.content.ComponentName
import cc.yuler.airvoice.ui.components.shouldShowAccessibilityRecoveryBanner
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class AccessibilityRecoveryTest {

    private val expected = ComponentName(
        "cc.yuler.airvoice",
        "cc.yuler.airvoice.services.AirvoiceAccessibilityService"
    )

    @Test
    fun isComponentEnabledInSettingMatchesFullAndShortComponentNames() {
        assertTrue(
            AirvoiceAccessibilityService.isComponentEnabledInSetting(
                "cc.yuler.airvoice/cc.yuler.airvoice.services.AirvoiceAccessibilityService",
                expected
            )
        )
        assertTrue(
            AirvoiceAccessibilityService.isComponentEnabledInSetting(
                "com.other.app/.SomeService:cc.yuler.airvoice/.services.AirvoiceAccessibilityService",
                expected
            )
        )
    }

    @Test
    fun isComponentEnabledInSettingRejectsMissingOrDifferentServices() {
        assertFalse(AirvoiceAccessibilityService.isComponentEnabledInSetting(null, expected))
        assertFalse(AirvoiceAccessibilityService.isComponentEnabledInSetting("", expected))
        assertFalse(
            AirvoiceAccessibilityService.isComponentEnabledInSetting(
                "com.other.app/.SomeService",
                expected
            )
        )
    }

    @Test
    fun resolveStatusDistinguishesConnectedUnboundAndDisabled() {
        assertEquals(
            AccessibilityServiceStatus.CONNECTED,
            AirvoiceAccessibilityService.resolveStatus(isConnected = true, isEnabledInSystem = false)
        )
        assertEquals(
            AccessibilityServiceStatus.ENABLED_BUT_UNBOUND,
            AirvoiceAccessibilityService.resolveStatus(isConnected = false, isEnabledInSystem = true)
        )
        assertEquals(
            AccessibilityServiceStatus.DISABLED,
            AirvoiceAccessibilityService.resolveStatus(isConnected = false, isEnabledInSystem = false)
        )
    }

    @Test
    fun bannerShowsOnlyWhenRemoteVoiceEnabledAndDisconnectedAndNotDismissed() {
        assertFalse(
            shouldShowAccessibilityRecoveryBanner(
                remoteVoiceEnabled = false,
                status = AccessibilityServiceStatus.DISABLED,
                dismissedForSession = false
            )
        )
        assertFalse(
            shouldShowAccessibilityRecoveryBanner(
                remoteVoiceEnabled = true,
                status = AccessibilityServiceStatus.CONNECTED,
                dismissedForSession = false
            )
        )
        assertFalse(
            shouldShowAccessibilityRecoveryBanner(
                remoteVoiceEnabled = true,
                status = AccessibilityServiceStatus.DISABLED,
                dismissedForSession = true
            )
        )
        assertTrue(
            shouldShowAccessibilityRecoveryBanner(
                remoteVoiceEnabled = true,
                status = AccessibilityServiceStatus.DISABLED,
                dismissedForSession = false
            )
        )
        assertTrue(
            shouldShowAccessibilityRecoveryBanner(
                remoteVoiceEnabled = true,
                status = AccessibilityServiceStatus.ENABLED_BUT_UNBOUND,
                dismissedForSession = false
            )
        )
    }
}
