package cc.yuler.airvoice.services

import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.PackageInstaller
import android.net.Uri
import android.os.Build
import android.provider.Settings
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.asSharedFlow
import java.io.File
import java.io.IOException

sealed interface InstallSessionEvent {
    val sessionId: Int

    data class PendingUserAction(
        override val sessionId: Int,
        val confirmIntent: Intent
    ) : InstallSessionEvent

    data class Succeeded(override val sessionId: Int) : InstallSessionEvent

    data class Aborted(override val sessionId: Int) : InstallSessionEvent

    data class Failed(
        override val sessionId: Int,
        val status: Int,
        val message: String?
    ) : InstallSessionEvent
}

object AppUpdateInstaller {
    private const val UPDATE_DIR = "updates"
    private const val APK_NAME = "airvoice-update.apk"
    private const val SESSION_ENTRY_NAME = "base.apk"
    internal const val ACTION_INSTALL_RESULT = "cc.yuler.airvoice.action.INSTALL_UPDATE_RESULT"

    private val _sessionEvents = MutableSharedFlow<InstallSessionEvent>(
        replay = 0,
        extraBufferCapacity = 4
    )
    val sessionEvents: SharedFlow<InstallSessionEvent> = _sessionEvents.asSharedFlow()

    fun updateApkFile(context: Context): File =
        File(File(context.cacheDir, UPDATE_DIR), APK_NAME)

    fun clearUpdateCache(context: Context) {
        val dir = File(context.cacheDir, UPDATE_DIR)
        if (!dir.exists()) return
        dir.listFiles()?.forEach { it.delete() }
    }

    fun canInstallPackages(context: Context): Boolean =
        context.packageManager.canRequestPackageInstalls()

    fun installPermissionSettingsIntent(context: Context): Intent =
        Intent(
            Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,
            Uri.parse("package:${context.packageName}")
        )

    fun browserDownloadIntent(): Intent =
        Intent(Intent.ACTION_VIEW, Uri.parse(AppUpdate.BROWSER_DOWNLOAD_URL))

    internal fun buildSessionParams(
        packageName: String,
        apkSizeBytes: Long,
        sdkInt: Int = Build.VERSION.SDK_INT
    ): PackageInstaller.SessionParams =
        PackageInstaller.SessionParams(PackageInstaller.SessionParams.MODE_FULL_INSTALL).apply {
            setAppPackageName(packageName)
            if (apkSizeBytes > 0L) {
                setSize(apkSizeBytes)
            }
            if (sdkInt >= Build.VERSION_CODES.S) {
                setRequireUserAction(PackageInstaller.SessionParams.USER_ACTION_NOT_REQUIRED)
            }
            if (sdkInt >= Build.VERSION_CODES.TIRAMISU) {
                setPackageSource(PackageInstaller.PACKAGE_SOURCE_STORE)
            }
        }

    /**
     * Stages and commits [apkFile] via [PackageInstaller.Session] so Android 13+ treats the
     * self-update as a session-based install instead of a legacy ACTION_VIEW sideload.
     * Results are delivered asynchronously to [AppUpdateInstallReceiver] / [sessionEvents].
     */
    fun installWithSession(context: Context, apkFile: File): Int {
        if (!apkFile.isFile || apkFile.length() <= 0L) {
            throw IOException("update APK missing or empty: ${apkFile.absolutePath}")
        }
        val installer = context.packageManager.packageInstaller
        abandonStaleSessions(installer)

        val params = buildSessionParams(
            packageName = context.packageName,
            apkSizeBytes = apkFile.length()
        )
        val sessionId = installer.createSession(params)
        var committed = false
        try {
            installer.openSession(sessionId).use { session ->
                apkFile.inputStream().use { input ->
                    session.openWrite(SESSION_ENTRY_NAME, 0L, apkFile.length()).use { output ->
                        input.copyTo(output)
                        session.fsync(output)
                    }
                }
                val callbackIntent = Intent(context, AppUpdateInstallReceiver::class.java).apply {
                    action = ACTION_INSTALL_RESULT
                }
                val flags = PendingIntent.FLAG_UPDATE_CURRENT or
                    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) PendingIntent.FLAG_MUTABLE else 0
                val pendingIntent = PendingIntent.getBroadcast(
                    context,
                    sessionId,
                    callbackIntent,
                    flags
                )
                session.commit(pendingIntent.intentSender)
                committed = true
            }
            return sessionId
        } finally {
            if (!committed) {
                runCatching { installer.abandonSession(sessionId) }
            }
        }
    }

    internal fun handleInstallBroadcast(context: Context, intent: Intent): InstallSessionEvent? {
        if (intent.action != ACTION_INSTALL_RESULT) return null
        val sessionId = intent.getIntExtra(PackageInstaller.EXTRA_SESSION_ID, -1)
        val status = intent.getIntExtra(
            PackageInstaller.EXTRA_STATUS,
            PackageInstaller.STATUS_FAILURE
        )
        val message = intent.getStringExtra(PackageInstaller.EXTRA_STATUS_MESSAGE)

        val event = when (status) {
            PackageInstaller.STATUS_PENDING_USER_ACTION -> {
                val confirmIntent = extractConfirmIntent(intent)
                if (confirmIntent != null) {
                    InstallSessionEvent.PendingUserAction(sessionId, confirmIntent)
                } else {
                    InstallSessionEvent.Failed(sessionId, status, "missing confirmation intent")
                }
            }
            PackageInstaller.STATUS_SUCCESS -> {
                clearUpdateCache(context)
                InstallSessionEvent.Succeeded(sessionId)
            }
            PackageInstaller.STATUS_FAILURE_ABORTED -> {
                InstallSessionEvent.Aborted(sessionId)
            }
            else -> {
                InstallSessionEvent.Failed(sessionId, status, message)
            }
        }

        val hasSubscribers = _sessionEvents.subscriptionCount.value > 0
        _sessionEvents.tryEmit(event)
        if (!hasSubscribers && event is InstallSessionEvent.PendingUserAction) {
            runCatching {
                val launch = Intent(event.confirmIntent).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                context.startActivity(launch)
            }
        }
        return event
    }

    private fun abandonStaleSessions(installer: PackageInstaller) {
        val sessions = runCatching { installer.mySessions }.getOrDefault(emptyList())
        for (info in sessions) {
            runCatching { installer.abandonSession(info.sessionId) }
        }
    }

    private fun extractConfirmIntent(intent: Intent): Intent? =
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            intent.getParcelableExtra(Intent.EXTRA_INTENT, Intent::class.java)
        } else {
            @Suppress("DEPRECATION")
            intent.getParcelableExtra(Intent.EXTRA_INTENT)
        }

    fun readApkArchiveIdentity(context: Context, apkFile: File): AppUpdate.ApkArchiveIdentity? {
        @Suppress("DEPRECATION")
        val packageInfo = context.packageManager.getPackageArchiveInfo(apkFile.absolutePath, 0)
            ?: return null
        val versionCode = if (Build.VERSION.SDK_INT >= 28) {
            packageInfo.longVersionCode
        } else {
            @Suppress("DEPRECATION")
            packageInfo.versionCode.toLong()
        }
        return AppUpdate.ApkArchiveIdentity(
            packageName = packageInfo.packageName,
            versionCode = versionCode
        )
    }

    /**
     * Confirms [apkFile] is the Airvoice package at [expectedVersionCode].
     * Deletes [apkFile] and returns false when verification fails.
     */
    fun verifyDownloadedApk(
        context: Context,
        apkFile: File,
        expectedVersionCode: Int
    ): Boolean = AppUpdate.verifyDownloadedApk(
        apkFile = apkFile,
        expectedVersionCode = expectedVersionCode,
        readArchive = { file -> readApkArchiveIdentity(context, file) }
    )
}
