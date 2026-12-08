package cc.yuler.airvoice.services

import android.content.Context
import android.content.Intent
import android.content.pm.PackageInstaller
import android.os.Build
import androidx.test.core.app.ApplicationProvider
import kotlinx.coroutines.async
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.io.File
import java.io.IOException

@RunWith(RobolectricTestRunner::class)
class AppUpdateInstallerTest {

    private val context: Context
        get() = ApplicationProvider.getApplicationContext()

    @Test
    fun buildSessionParamsSetsStoreSourceAndNoUserActionOnApi33Plus() {
        val params = AppUpdateInstaller.buildSessionParams(
            packageName = AppUpdate.ANDROID_APPLICATION_ID,
            apkSizeBytes = 12_345L,
            sdkInt = Build.VERSION_CODES.TIRAMISU
        )
        // Verify params is accepted by PackageInstaller without error.
        val sessionId = context.packageManager.packageInstaller.createSession(params)
        assertTrue(sessionId > 0)
        val info = context.packageManager.packageInstaller.getSessionInfo(sessionId)
        assertEquals(AppUpdate.ANDROID_APPLICATION_ID, info?.appPackageName)
        context.packageManager.packageInstaller.abandonSession(sessionId)
    }

    @Test
    fun installWithSessionRejectsMissingOrEmptyFile() {
        val missing = File(context.cacheDir, "does-not-exist.apk")
        try {
            AppUpdateInstaller.installWithSession(context, missing)
            fail("expected IOException for missing file")
        } catch (_: IOException) {
            // expected
        }

        val empty = File.createTempFile("airvoice-empty", ".apk", context.cacheDir)
        empty.deleteOnExit()
        try {
            AppUpdateInstaller.installWithSession(context, empty)
            fail("expected IOException for empty file")
        } catch (_: IOException) {
            // expected
        }
    }

    @Test
    fun installWithSessionCommitsApkIntoPackageInstaller() {
        val apkFile = AppUpdateInstaller.updateApkFile(context)
        apkFile.parentFile?.mkdirs()
        apkFile.writeBytes("fake-apk-payload".toByteArray())

        val sessionId = AppUpdateInstaller.installWithSession(context, apkFile)
        assertTrue(sessionId > 0)
    }

    @Test
    fun handleInstallBroadcastEmitsPendingUserAction() = runTest {
        val confirm = Intent("android.content.pm.action.CONFIRM_INSTALL")
        val broadcast = Intent(AppUpdateInstaller.ACTION_INSTALL_RESULT).apply {
            putExtra(PackageInstaller.EXTRA_SESSION_ID, 42)
            putExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_PENDING_USER_ACTION)
            putExtra(Intent.EXTRA_INTENT, confirm)
        }

        val deferred = async { AppUpdateInstaller.sessionEvents.first() }
        testScheduler.runCurrent()

        val returned = AppUpdateInstaller.handleInstallBroadcast(context, broadcast)
        val emitted = deferred.await()
        assertTrue(returned is InstallSessionEvent.PendingUserAction)
        assertEquals(returned, emitted)
        val pending = emitted as InstallSessionEvent.PendingUserAction
        assertEquals(42, pending.sessionId)
        assertEquals(confirm.action, pending.confirmIntent.action)
    }

    @Test
    fun handleInstallBroadcastEmitsSucceededAndClearsCache() = runTest {
        val cachedApk = AppUpdateInstaller.updateApkFile(context)
        cachedApk.parentFile?.mkdirs()
        cachedApk.writeText("cached")
        assertTrue(cachedApk.exists())

        val broadcast = Intent(AppUpdateInstaller.ACTION_INSTALL_RESULT).apply {
            putExtra(PackageInstaller.EXTRA_SESSION_ID, 7)
            putExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_SUCCESS)
        }

        val deferred = async { AppUpdateInstaller.sessionEvents.first() }
        testScheduler.runCurrent()

        val returned = AppUpdateInstaller.handleInstallBroadcast(context, broadcast)
        val emitted = deferred.await()
        assertEquals(InstallSessionEvent.Succeeded(7), returned)
        assertEquals(returned, emitted)
        assertFalse(cachedApk.exists())
    }

    @Test
    fun handleInstallBroadcastEmitsAbortedOnUserCancel() = runTest {
        val broadcast = Intent(AppUpdateInstaller.ACTION_INSTALL_RESULT).apply {
            putExtra(PackageInstaller.EXTRA_SESSION_ID, 9)
            putExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE_ABORTED)
        }

        val deferred = async { AppUpdateInstaller.sessionEvents.first() }
        testScheduler.runCurrent()

        val returned = AppUpdateInstaller.handleInstallBroadcast(context, broadcast)
        val emitted = deferred.await()
        assertEquals(InstallSessionEvent.Aborted(9), returned)
        assertEquals(returned, emitted)
    }

    @Test
    fun handleInstallBroadcastEmitsFailedOnErrorStatus() = runTest {
        val broadcast = Intent(AppUpdateInstaller.ACTION_INSTALL_RESULT).apply {
            putExtra(PackageInstaller.EXTRA_SESSION_ID, 11)
            putExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE_INVALID)
            putExtra(PackageInstaller.EXTRA_STATUS_MESSAGE, "bad apk")
        }

        val deferred = async { AppUpdateInstaller.sessionEvents.first() }
        testScheduler.runCurrent()

        val returned = AppUpdateInstaller.handleInstallBroadcast(context, broadcast)
        val emitted = deferred.await()
        assertEquals(
            InstallSessionEvent.Failed(11, PackageInstaller.STATUS_FAILURE_INVALID, "bad apk"),
            returned
        )
        assertEquals(returned, emitted)
    }

    @Test
    fun handleInstallBroadcastIgnoresUnrelatedAction() {
        val broadcast = Intent("cc.yuler.airvoice.action.OTHER")
        assertNull(AppUpdateInstaller.handleInstallBroadcast(context, broadcast))
    }
}
