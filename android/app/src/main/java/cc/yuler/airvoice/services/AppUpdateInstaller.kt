package cc.yuler.airvoice.services

import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.provider.Settings
import androidx.core.content.FileProvider
import java.io.File

object AppUpdateInstaller {
    private const val UPDATE_DIR = "updates"
    private const val APK_NAME = "airvoice-update.apk"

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

    fun apkContentUri(context: Context, apkFile: File): Uri =
        FileProvider.getUriForFile(
            context,
            "${context.packageName}.update",
            apkFile
        )

    fun installApkIntent(context: Context, apkFile: File): Intent {
        val uri = apkContentUri(context, apkFile)
        return Intent(Intent.ACTION_VIEW).apply {
            setDataAndType(uri, "application/vnd.android.package-archive")
            addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
            addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        }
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
