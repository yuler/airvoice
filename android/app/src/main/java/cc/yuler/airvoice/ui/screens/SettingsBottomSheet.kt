package cc.yuler.airvoice.ui.screens

// Shared settings UI primitives live in SettingsComponents.kt.

import android.os.Build
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ContentCopy
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import cc.yuler.airvoice.models.AppLanguage
import cc.yuler.airvoice.models.AppSettings
import cc.yuler.airvoice.models.PairedHost
import cc.yuler.airvoice.models.ShortcutOS
import cc.yuler.airvoice.models.ThemeMode
import cc.yuler.airvoice.models.VoiceCalibrationTarget
import cc.yuler.airvoice.services.ActiveTransport
import cc.yuler.airvoice.services.CacheStorageManager
import cc.yuler.airvoice.services.ConnectionStatus
import cc.yuler.airvoice.ui.components.IosStyleBottomSheet
import cc.yuler.airvoice.ui.i18n.LocalAppStrings
import cc.yuler.airvoice.ui.theme.*
import cc.yuler.airvoice.ui.viewmodel.AirvoiceViewModel
import java.util.Locale
import kotlinx.coroutines.delay

@Composable
fun SettingsBottomSheet(
    viewModel: AirvoiceViewModel,
    onDismiss: () -> Unit,
    onOpenShortcutEditor: () -> Unit = {},
    onStartVoiceCalibration: (VoiceCalibrationTarget) -> Unit = {}
) {
    val strings = LocalAppStrings.current
    val settings by viewModel.settings.collectAsState()
    val pairedHosts by viewModel.pairedHosts.collectAsState()
    val activeHostId by viewModel.activeHostId.collectAsState()
    val connectionStatus by viewModel.connectionManager.status.collectAsState()
    val activeTransport by viewModel.connectionManager.activeTransport.collectAsState()
    val context = LocalContext.current
    val clipboardManager = LocalClipboardManager.current

    var renamingHost by remember { mutableStateOf<PairedHost?>(null) }
    var renameDraft by remember { mutableStateOf("") }
    var deletingHost by remember { mutableStateOf<PairedHost?>(null) }
    var showResetConfirm by remember { mutableStateOf(false) }
    var showClearCacheConfirm by remember { mutableStateOf(false) }
    var cacheBytes by remember { mutableLongStateOf(0L) }
    var sheetToastMessage by remember { mutableStateOf<String?>(null) }
    var sheetToastToken by remember { mutableIntStateOf(0) }

    LaunchedEffect(Unit) {
        cacheBytes = kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.IO) {
            CacheStorageManager.clearableBytes(context)
        }
    }

    LaunchedEffect(sheetToastToken) {
        if (sheetToastMessage != null) {
            delay(2000)
            sheetToastMessage = null
        }
    }

    fun showLocalToast(message: String) {
        sheetToastMessage = message
        sheetToastToken += 1
    }

    val appVersion = remember(context) {
        try {
            @Suppress("DEPRECATION")
            context.packageManager.getPackageInfo(context.packageName, 0).versionName ?: "0.0.0"
        } catch (_: Exception) {
            "0.0.0"
        }
    }
    val systemVersion = remember {
        "Android ${Build.VERSION.RELEASE} (API ${Build.VERSION.SDK_INT})"
    }

    IosStyleBottomSheet(
        title = strings.settingsTitle,
        doneLabel = strings.done,
        onDismiss = onDismiss,
        overlay = {
            SheetToastOverlay(
                message = sheetToastMessage,
                modifier = Modifier
                    .align(Alignment.BottomCenter)
                    .navigationBarsPadding()
                    .padding(bottom = 24.dp)
            )
        }
    ) {
                // 1. Appearance & Language
                SettingsSection(title = strings.sectionAppearance) {
                    SettingsLabelledControl(label = strings.themeLabel) {
                        SegmentedSelector(
                            options = listOf(
                                ThemeMode.SYSTEM to strings.themeSystem,
                                ThemeMode.LIGHT to strings.themeLight,
                                ThemeMode.DARK to strings.themeDark
                            ),
                            selected = settings.themeMode,
                            onSelect = { viewModel.setThemeMode(it) }
                        )
                    }
                    SettingsDivider()
                    SettingsLabelledControl(label = strings.languageLabel) {
                        SegmentedSelector(
                            options = listOf(
                                AppLanguage.SYSTEM to strings.languageSystem,
                                AppLanguage.ZH to strings.languageZh,
                                AppLanguage.EN to strings.languageEn
                            ),
                            selected = settings.language,
                            onSelect = { viewModel.setLanguage(it) }
                        )
                    }
                }

                // 2. General
                SettingsSection(title = strings.sectionGeneral) {
                    SettingsToggleRow(
                        label = strings.autoSendLabel,
                        checked = settings.autoSendEnabled,
                        onCheckedChange = { viewModel.setAutoSendEnabled(it) }
                    )

                    AnimatedVisibility(visible = settings.autoSendEnabled) {
                        Column {
                            SettingsDivider()
                            SettingsLabelledControl(label = strings.autoSendDelayLabel) {
                                SegmentedSelector(
                                    options = AppSettings.AUTO_SEND_DELAY_OPTIONS.map { ms ->
                                        ms to formatSeconds(ms)
                                    },
                                    selected = settings.autoSendDelayMs,
                                    onSelect = { viewModel.setAutoSendDelayMs(it) }
                                )
                            }
                        }
                    }

                    SettingsDivider()
                    SettingsToggleRow(
                        label = strings.hapticFeedbackLabel,
                        checked = settings.hapticFeedbackEnabled,
                        onCheckedChange = { viewModel.setHapticFeedbackEnabled(it) }
                    )
                    SettingsDivider()
                    SettingsToggleRow(
                        label = strings.keepScreenAwakeLabel,
                        checked = settings.keepScreenAwake,
                        onCheckedChange = { viewModel.setKeepScreenAwake(it) }
                    )
                    SettingsDivider()
                    SettingsToggleRow(
                        label = strings.showInputTipsLabel,
                        checked = settings.showInputTips,
                        onCheckedChange = { viewModel.setShowInputTips(it) }
                    )
                    SettingsDivider()
                    SettingsToggleRow(
                        label = strings.shortcutBarLabel,
                        checked = settings.showShortcutBar,
                        onCheckedChange = { viewModel.setShowShortcutBar(it) }
                    )
                    SettingsDivider()
                    SettingsNavigationRow(
                        label = strings.shortcutKeysLabel,
                        onClick = onOpenShortcutEditor
                    )
                    SettingsDivider()
                    SettingsLabelledControl(label = strings.defaultShortcutOsLabel) {
                        SegmentedSelector(
                            options = listOf(
                                ShortcutOS.MACOS to ShortcutOS.MACOS.displayName,
                                ShortcutOS.LINUX to ShortcutOS.LINUX.displayName,
                                ShortcutOS.WINDOWS to ShortcutOS.WINDOWS.displayName
                            ),
                            selected = settings.defaultShortcutOS,
                            onSelect = { viewModel.setDefaultShortcutOS(it) }
                        )
                    }
                    SettingsDivider()
                    SettingsLabelledControl(label = strings.sendTimeoutLabel) {
                        SegmentedSelector(
                            options = AppSettings.SEND_TIMEOUT_OPTIONS.map { ms ->
                                ms to "${ms / 1000}s"
                            },
                            selected = settings.sendTimeoutMs,
                            onSelect = { viewModel.setSendTimeoutMs(it) }
                        )
                    }
                }

                // 3. Remote Voice Trigger
                RemoteVoiceSettingsSection(
                    viewModel = viewModel,
                    onStartCalibration = onStartVoiceCalibration,
                    onToast = ::showLocalToast
                )

                // 4. Connection & Data
                SettingsSection(title = strings.sectionConnection) {
                    val transportLabel = when (val transport = activeTransport) {
                        is ActiveTransport.Lan -> strings.badgeLan
                        is ActiveTransport.Relay -> strings.activeTransportRelay(transport.host)
                        ActiveTransport.None -> null
                    }
                    if (transportLabel != null) {
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .padding(horizontal = 14.dp, vertical = 12.dp),
                            horizontalArrangement = Arrangement.SpaceBetween,
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            Text(
                                text = strings.activeTransportLabel,
                                fontSize = 14.sp,
                                color = primaryTextColor()
                            )
                            Text(
                                text = transportLabel,
                                fontSize = 13.sp,
                                fontFamily = FontFamily.Monospace,
                                color = if (activeTransport is ActiveTransport.Relay) AppColors.accent else secondaryTextColor(),
                                maxLines = 1,
                                overflow = TextOverflow.Ellipsis
                            )
                        }
                        SettingsDivider()
                    }
                    SavedDevicesSection(
                        pairedHosts = pairedHosts,
                        activeHostId = activeHostId,
                        connectionStatus = connectionStatus,
                        onSelectHost = { viewModel.switchHost(it.id) },
                        onRenameHost = { host ->
                            renamingHost = host
                            renameDraft = host.name ?: host.displayName
                        },
                        onDeleteHost = { deletingHost = it }
                    )
                    SettingsDivider()
                    SettingsActionRow(
                        label = strings.resetDefaults,
                        textColor = primaryTextColor(),
                        enabled = true,
                        onClick = { showResetConfirm = true }
                    )
                }

                // 3.5 Storage & Cache
                SettingsSection(title = strings.sectionStorage) {
                    Column(
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(horizontal = 14.dp, vertical = 12.dp),
                        verticalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.SpaceBetween
                        ) {
                            Column(
                                modifier = Modifier.weight(1f),
                                verticalArrangement = Arrangement.spacedBy(2.dp)
                            ) {
                                Text(
                                    text = strings.storageCacheLabel,
                                    fontSize = 14.sp,
                                    color = primaryTextColor()
                                )
                                Text(
                                    text = CacheStorageManager.formatBytes(cacheBytes),
                                    fontSize = 12.sp,
                                    fontFamily = FontFamily.Monospace,
                                    color = secondaryTextColor()
                                )
                            }
                            Spacer(modifier = Modifier.width(8.dp))
                            OutlinedButton(
                                onClick = { showClearCacheConfirm = true },
                                enabled = cacheBytes > 0L,
                                contentPadding = PaddingValues(horizontal = 12.dp, vertical = 4.dp),
                                modifier = Modifier.height(32.dp)
                            ) {
                                Text(
                                    text = strings.storageClearButton,
                                    fontSize = 12.sp,
                                    color = if (cacheBytes > 0L) AppColors.statusBarError else secondaryTextColor()
                                )
                            }
                        }
                        Text(
                            text = strings.storageCacheHint,
                            fontSize = 12.sp,
                            color = secondaryTextColor()
                        )
                    }
                }

                // 4. About
                SettingsSection(title = strings.sectionAbout) {
                    Column(
                        modifier = Modifier
                            .fillMaxWidth()
                            .clickable {
                                val diagnostic = "Airvoice v$appVersion · $systemVersion"
                                clipboardManager.setText(AnnotatedString(diagnostic))
                                showLocalToast(strings.toastVersionCopied)
                            }
                            .padding(horizontal = 14.dp, vertical = 12.dp),
                        verticalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            horizontalArrangement = Arrangement.SpaceBetween,
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            Text(
                                text = strings.appVersionLabel,
                                fontSize = 14.sp,
                                color = primaryTextColor()
                            )
                            Text(
                                text = "v$appVersion",
                                fontSize = 13.sp,
                                fontFamily = FontFamily.Monospace,
                                color = secondaryTextColor()
                            )
                        }
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            horizontalArrangement = Arrangement.SpaceBetween,
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            Text(
                                text = strings.systemVersionLabel,
                                fontSize = 14.sp,
                                color = primaryTextColor()
                            )
                            Text(
                                text = systemVersion,
                                fontSize = 13.sp,
                                fontFamily = FontFamily.Monospace,
                                color = secondaryTextColor()
                            )
                        }
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.End
                        ) {
                            Icon(
                                imageVector = Icons.Default.ContentCopy,
                                contentDescription = null,
                                tint = secondaryTextColor(),
                                modifier = Modifier.size(12.dp)
                            )
                            Spacer(modifier = Modifier.width(4.dp))
                            Text(
                                text = strings.tapToCopyHint,
                                fontSize = 11.sp,
                                color = secondaryTextColor()
                            )
                        }
                    }
                    AppUpdateAboutRows(onToast = ::showLocalToast)
                }
    }

    renamingHost?.let { target ->
        AlertDialog(
            onDismissRequest = { renamingHost = null },
            containerColor = secondaryBackgroundColor(),
            titleContentColor = primaryTextColor(),
            textContentColor = secondaryTextColor(),
            title = { Text(strings.renameDeviceTitle) },
            text = {
                OutlinedTextField(
                    value = renameDraft,
                    onValueChange = { renameDraft = it },
                    placeholder = { Text(strings.renameDevicePlaceholder) },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth()
                )
            },
            confirmButton = {
                TextButton(
                    onClick = {
                        viewModel.renameHost(target.id, renameDraft, showToast = false)
                        renamingHost = null
                        showLocalToast(strings.toastDeviceRenamed)
                    }
                ) {
                    Text(strings.save, color = AppColors.accent)
                }
            },
            dismissButton = {
                TextButton(onClick = { renamingHost = null }) {
                    Text(strings.cancel, color = secondaryTextColor())
                }
            }
        )
    }

    deletingHost?.let { target ->
        AlertDialog(
            onDismissRequest = { deletingHost = null },
            containerColor = secondaryBackgroundColor(),
            titleContentColor = primaryTextColor(),
            textContentColor = secondaryTextColor(),
            title = { Text(strings.deleteDeviceConfirmTitle) },
            text = { Text(strings.deleteDeviceConfirmBody(target.displayName)) },
            confirmButton = {
                TextButton(
                    onClick = {
                        viewModel.removeHost(target.id, showToast = false)
                        deletingHost = null
                        showLocalToast(strings.toastDeviceRemoved)
                    }
                ) {
                    Text(strings.delete, color = AppColors.statusBarError)
                }
            },
            dismissButton = {
                TextButton(onClick = { deletingHost = null }) {
                    Text(strings.cancel, color = secondaryTextColor())
                }
            }
        )
    }

    if (showClearCacheConfirm) {
        AlertDialog(
            onDismissRequest = { showClearCacheConfirm = false },
            containerColor = secondaryBackgroundColor(),
            titleContentColor = primaryTextColor(),
            textContentColor = secondaryTextColor(),
            title = { Text(strings.storageClearConfirmTitle) },
            text = { Text(strings.storageClearConfirmBody) },
            confirmButton = {
                TextButton(
                    onClick = {
                        showClearCacheConfirm = false
                        CacheStorageManager.clearCaches(context)
                        cacheBytes = CacheStorageManager.clearableBytes(context)
                        showLocalToast(strings.toastCacheCleared)
                    }
                ) {
                    Text(strings.storageClearConfirmAction, color = AppColors.statusBarError)
                }
            },
            dismissButton = {
                TextButton(onClick = { showClearCacheConfirm = false }) {
                    Text(strings.cancel, color = secondaryTextColor())
                }
            }
        )
    }

    if (showResetConfirm) {
        AlertDialog(
            onDismissRequest = { showResetConfirm = false },
            containerColor = secondaryBackgroundColor(),
            titleContentColor = primaryTextColor(),
            textContentColor = secondaryTextColor(),
            title = { Text(strings.resetConfirmTitle) },
            text = { Text(strings.resetConfirmBody) },
            confirmButton = {
                TextButton(
                    onClick = {
                        showResetConfirm = false
                        viewModel.resetSettings(showToast = false)
                        showLocalToast(viewModel.currentStrings().toastSettingsReset)
                    }
                ) {
                    Text(strings.resetConfirmAction, color = AppColors.accent)
                }
            },
            dismissButton = {
                TextButton(onClick = { showResetConfirm = false }) {
                    Text(strings.cancel, color = secondaryTextColor())
                }
            }
        )
    }
}

private fun formatSeconds(ms: Long): String = String.format(Locale.US, "%.1fs", ms / 1000.0)
