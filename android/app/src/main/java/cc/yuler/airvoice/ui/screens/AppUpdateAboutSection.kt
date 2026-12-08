package cc.yuler.airvoice.ui.screens

import android.content.Intent
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import cc.yuler.airvoice.services.AppUpdate
import cc.yuler.airvoice.services.AppUpdateInstaller
import cc.yuler.airvoice.services.InstallSessionEvent
import cc.yuler.airvoice.services.UpdateCheckResult
import cc.yuler.airvoice.services.checkForAppUpdate
import cc.yuler.airvoice.ui.i18n.LocalAppStrings
import cc.yuler.airvoice.ui.theme.AppColors
import cc.yuler.airvoice.ui.theme.primaryTextColor
import cc.yuler.airvoice.ui.theme.secondaryBackgroundColor
import cc.yuler.airvoice.ui.theme.secondaryTextColor
import java.io.File
import java.io.IOException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

private sealed interface UpdateFlowState {
    data object Idle : UpdateFlowState
    data object Checking : UpdateFlowState
    data class Available(val current: String, val latest: String, val apkUrl: String) : UpdateFlowState
    data class Downloading(val latest: String, val progress: Float?) : UpdateFlowState
    data object Installing : UpdateFlowState
    data class NeedInstallPermission(val apkFile: File, val expectedVersionCode: Int) : UpdateFlowState
    data object Failed : UpdateFlowState
}

@Composable
internal fun AppUpdateAboutRows(
    onToast: (String) -> Unit
) {
    val strings = LocalAppStrings.current
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var flow by remember { mutableStateOf<UpdateFlowState>(UpdateFlowState.Idle) }

    LaunchedEffect(Unit) {
        AppUpdateInstaller.sessionEvents.collect { event ->
            when (event) {
                is InstallSessionEvent.PendingUserAction -> {
                    val started = runCatching {
                        val launch = Intent(event.confirmIntent).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                        context.startActivity(launch)
                        true
                    }.getOrDefault(false)
                    if (!started) {
                        flow = UpdateFlowState.Failed
                    }
                }
                is InstallSessionEvent.Succeeded,
                is InstallSessionEvent.Aborted -> {
                    flow = UpdateFlowState.Idle
                }
                is InstallSessionEvent.Failed -> {
                    flow = UpdateFlowState.Failed
                }
            }
        }
    }

    fun commitSessionInstall(apkFile: File) {
        flow = UpdateFlowState.Installing
        scope.launch {
            val committed = withContext(Dispatchers.IO) {
                runCatching { AppUpdateInstaller.installWithSession(context, apkFile) }
            }
            if (committed.isFailure) {
                flow = UpdateFlowState.Failed
            }
        }
    }

    val permissionLauncher = rememberLauncherForActivityResult(
        ActivityResultContracts.StartActivityForResult()
    ) {
        val pending = flow as? UpdateFlowState.NeedInstallPermission
            ?: return@rememberLauncherForActivityResult
        if (AppUpdateInstaller.canInstallPackages(context) && pending.apkFile.exists()) {
            val verified = AppUpdateInstaller.verifyDownloadedApk(
                context,
                pending.apkFile,
                pending.expectedVersionCode
            )
            if (verified) {
                commitSessionInstall(pending.apkFile)
            } else {
                flow = UpdateFlowState.Failed
            }
        }
    }

    fun openBrowser() {
        runCatching { context.startActivity(AppUpdateInstaller.browserDownloadIntent()) }
        flow = UpdateFlowState.Idle
    }

    fun startInstall(apkFile: File, expectedVersionCode: Int) {
        if (!AppUpdateInstaller.verifyDownloadedApk(context, apkFile, expectedVersionCode)) {
            flow = UpdateFlowState.Failed
            return
        }
        if (!AppUpdateInstaller.canInstallPackages(context)) {
            flow = UpdateFlowState.NeedInstallPermission(apkFile, expectedVersionCode)
            return
        }
        commitSessionInstall(apkFile)
    }

    fun beginDownload(latest: String, apkUrl: String) {
        val expectedVersionCode = AppUpdate.versionCodeFrom(latest)
        flow = UpdateFlowState.Downloading(latest, null)
        scope.launch {
            val result = withContext(Dispatchers.IO) {
                runCatching {
                    AppUpdateInstaller.clearUpdateCache(context)
                    val dest = AppUpdateInstaller.updateApkFile(context)
                    AppUpdate.downloadToFile(apkUrl, dest) { progress ->
                        scope.launch(Dispatchers.Main.immediate) {
                            flow = UpdateFlowState.Downloading(latest, progress)
                        }
                    }
                    if (!AppUpdateInstaller.verifyDownloadedApk(context, dest, expectedVersionCode)) {
                        throw IOException("downloaded APK failed verification")
                    }
                    dest
                }
            }
            result.fold(
                onSuccess = { file -> startInstall(file, expectedVersionCode) },
                onFailure = { flow = UpdateFlowState.Failed }
            )
        }
    }

    fun runCheck() {
        if (flow is UpdateFlowState.Checking || flow is UpdateFlowState.Downloading || flow is UpdateFlowState.Installing) return
        flow = UpdateFlowState.Checking
        scope.launch {
            val packageInfo = runCatching {
                @Suppress("DEPRECATION")
                context.packageManager.getPackageInfo(context.packageName, 0)
            }.getOrNull()
            val versionName = packageInfo?.versionName ?: "0.0.0"
            @Suppress("DEPRECATION")
            val versionCode = if (android.os.Build.VERSION.SDK_INT >= 28) {
                packageInfo?.longVersionCode?.toInt() ?: 1
            } else {
                packageInfo?.versionCode ?: 1
            }

            val check = withContext(Dispatchers.IO) {
                runCatching {
                    checkForAppUpdate(
                        currentVersionName = versionName,
                        currentVersionCode = versionCode
                    )
                }
            }
            check.fold(
                onSuccess = { result ->
                    when (result) {
                        is UpdateCheckResult.UpToDate -> {
                            flow = UpdateFlowState.Idle
                            onToast(strings.updateUpToDateToast)
                        }
                        is UpdateCheckResult.UpdateAvailable -> {
                            flow = UpdateFlowState.Available(
                                current = result.currentVersion,
                                latest = result.latestVersion,
                                apkUrl = result.apkUrl
                            )
                        }
                    }
                },
                onFailure = { flow = UpdateFlowState.Failed }
            )
        }
    }

    val busy = flow is UpdateFlowState.Checking || flow is UpdateFlowState.Downloading || flow is UpdateFlowState.Installing
    SettingsDivider()
    SettingsNavigationRow(
        label = when (flow) {
            is UpdateFlowState.Checking -> strings.updateCheckingLabel
            is UpdateFlowState.Downloading -> strings.updateDownloadingLabel
            is UpdateFlowState.Installing -> strings.updateInstallingLabel
            else -> strings.checkForUpdatesLabel
        },
        onClick = { if (!busy) runCheck() }
    )

    val downloading = flow as? UpdateFlowState.Downloading
    if (downloading != null) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 14.dp, vertical = 8.dp),
            verticalArrangement = Arrangement.spacedBy(6.dp)
        ) {
            val progress = downloading.progress
            if (progress != null) {
                val clamped = progress.coerceIn(0f, 1f)
                LinearProgressIndicator(
                    progress = { clamped },
                    modifier = Modifier.fillMaxWidth(),
                    color = AppColors.accent,
                    trackColor = secondaryBackgroundColor()
                )
                Text(
                    text = "${(progress * 100).toInt()}%",
                    fontSize = 12.sp,
                    color = secondaryTextColor()
                )
            } else {
                LinearProgressIndicator(
                    modifier = Modifier.fillMaxWidth(),
                    color = AppColors.accent,
                    trackColor = secondaryBackgroundColor()
                )
            }
        }
    }

    val available = flow as? UpdateFlowState.Available
    if (available != null) {
        AlertDialog(
            onDismissRequest = { flow = UpdateFlowState.Idle },
            containerColor = secondaryBackgroundColor(),
            titleContentColor = primaryTextColor(),
            textContentColor = secondaryTextColor(),
            title = { Text(strings.updateAvailableTitle) },
            text = { Text(strings.updateAvailableBody(available.current, available.latest)) },
            confirmButton = {
                TextButton(
                    onClick = { beginDownload(available.latest, available.apkUrl) }
                ) {
                    Text(strings.updateDownloadAction, color = AppColors.accent)
                }
            },
            dismissButton = {
                TextButton(onClick = { flow = UpdateFlowState.Idle }) {
                    Text(strings.cancel, color = secondaryTextColor())
                }
            }
        )
    }

    if (flow is UpdateFlowState.NeedInstallPermission) {
        AlertDialog(
            onDismissRequest = { flow = UpdateFlowState.Idle },
            containerColor = secondaryBackgroundColor(),
            titleContentColor = primaryTextColor(),
            textContentColor = secondaryTextColor(),
            title = { Text(strings.updateInstallPermissionTitle) },
            text = { Text(strings.updateInstallPermissionBody) },
            confirmButton = {
                TextButton(
                    onClick = {
                        permissionLauncher.launch(
                            AppUpdateInstaller.installPermissionSettingsIntent(context)
                        )
                    }
                ) {
                    Text(strings.updateOpenSettingsAction, color = AppColors.accent)
                }
            },
            dismissButton = {
                TextButton(onClick = { flow = UpdateFlowState.Idle }) {
                    Text(strings.cancel, color = secondaryTextColor())
                }
            }
        )
    }

    if (flow is UpdateFlowState.Failed) {
        AlertDialog(
            onDismissRequest = { flow = UpdateFlowState.Idle },
            containerColor = secondaryBackgroundColor(),
            titleContentColor = primaryTextColor(),
            textContentColor = secondaryTextColor(),
            title = { Text(strings.updateFailedTitle) },
            text = { Text(strings.updateFailedBody) },
            confirmButton = {
                TextButton(onClick = { openBrowser() }) {
                    Text(strings.updateOpenBrowserAction, color = AppColors.accent)
                }
            },
            dismissButton = {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    TextButton(onClick = { runCheck() }) {
                        Text(strings.updateRetryAction, color = AppColors.accent)
                    }
                    TextButton(onClick = { flow = UpdateFlowState.Idle }) {
                        Text(strings.cancel, color = secondaryTextColor())
                    }
                }
            }
        )
    }
}
