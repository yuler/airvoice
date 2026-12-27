package cc.yuler.airvoice.ui.screens

import android.app.Activity
import android.view.WindowManager
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Warning
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import cc.yuler.airvoice.models.ThemeMode
import cc.yuler.airvoice.services.ConnectionStatus
import cc.yuler.airvoice.ui.i18n.LocalAppStrings
import cc.yuler.airvoice.ui.i18n.stringsFor
import cc.yuler.airvoice.ui.theme.AppColors
import cc.yuler.airvoice.ui.theme.LocalIsDarkTheme
import cc.yuler.airvoice.ui.theme.primaryTextColor
import cc.yuler.airvoice.ui.theme.secondaryBackgroundColor
import cc.yuler.airvoice.ui.theme.secondaryTextColor
import cc.yuler.airvoice.ui.theme.toastBackgroundColor
import cc.yuler.airvoice.ui.viewmodel.AirvoiceViewModel

@Composable
fun MainScreen(viewModel: AirvoiceViewModel) {

    val settings by viewModel.settings.collectAsState()
    val status by viewModel.connectionManager.status.collectAsState()
    val activeShortcutOS by viewModel.activeShortcutOS.collectAsState()
    val toastMessage by viewModel.toastMessage.collectAsState()
    val isToastError by viewModel.isToastError.collectAsState()
    val pendingConfirmation by viewModel.pendingPairingConfirmation.collectAsState()

    var showScanner by rememberSaveable { mutableStateOf(false) }
    var showStats by remember { mutableStateOf(false) }
    var showSettings by remember { mutableStateOf(false) }
    var showShortcutEditor by remember { mutableStateOf(false) }

    val systemDark = isSystemInDarkTheme()
    val isDark = when (settings.themeMode) {
        ThemeMode.SYSTEM -> systemDark
        ThemeMode.LIGHT -> false
        ThemeMode.DARK -> true
    }
    val configuration = LocalConfiguration.current
    val appStrings = remember(settings.language, configuration) { stringsFor(settings.language) }

    val context = LocalContext.current
    val activity = context as? Activity
    val keepAwake = (status is ConnectionStatus.Connected) && settings.keepScreenAwake
    DisposableEffect(activity, keepAwake) {
        val window = activity?.window
        if (keepAwake) {
            window?.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        } else {
            window?.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        }
        onDispose {
            window?.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        }
    }

    CompositionLocalProvider(
        LocalIsDarkTheme provides isDark,
        LocalAppStrings provides appStrings
    ) {
        Box(modifier = Modifier.fillMaxSize()) {
            HomeScreen(
                viewModel = viewModel,
                isOverlayOpen = showScanner || showStats || showSettings || showShortcutEditor || pendingConfirmation != null,
                onScanQr = {
                    showScanner = true
                },
                onOpenStats = {
                    showStats = true
                },
                onOpenSettings = {
                    showSettings = true
                },
                onOpenShortcutEditor = {
                    showShortcutEditor = true
                }
            )

            if (showScanner) {
                QRScannerDialog(
                    onQrCodeScanned = { validated ->
                        viewModel.handleValidatedPairing(validated)
                        showScanner = false
                    },
                    onScanError = { message ->
                        viewModel.showToast(message, isError = true)
                    },
                    onCancel = {
                        showScanner = false
                    }
                )
            }

            if (showStats) {
                UsageStatsSheet(
                    viewModel = viewModel,
                    onDismiss = { showStats = false }
                )
            }

            if (showSettings) {
                SettingsBottomSheet(
                    viewModel = viewModel,
                    onDismiss = { showSettings = false },
                    onOpenShortcutEditor = {
                        showSettings = false
                        showShortcutEditor = true
                    },
                    onStartVoiceCalibration = { target ->
                        showSettings = false
                        viewModel.startVoiceCalibration(target)
                    }
                )
            }

            if (showShortcutEditor) {
                ShortcutEditorSheet(
                    viewModel = viewModel,
                    initialOS = activeShortcutOS,
                    onDismiss = { showShortcutEditor = false }
                )
            }

            pendingConfirmation?.let { pending ->
                val title = if (pending.isRelay) {
                    appStrings.customRelayAlertTitle
                } else {
                    appStrings.remoteAlertTitle
                }
                val body = if (pending.isRelay) {
                    appStrings.customRelayAlertBody(pending.host)
                } else {
                    appStrings.remoteAlertBody(pending.host)
                }
                AlertDialog(
                    onDismissRequest = { viewModel.dismissPendingPairing() },
                    containerColor = secondaryBackgroundColor(),
                    titleContentColor = primaryTextColor(),
                    textContentColor = secondaryTextColor(),
                    title = { Text(title) },
                    text = { Text(body) },
                    confirmButton = {
                        TextButton(onClick = { viewModel.confirmPendingPairing() }) {
                            Text(appStrings.remoteAlertConfirm, color = AppColors.accent)
                        }
                    },
                    dismissButton = {
                        TextButton(onClick = { viewModel.dismissPendingPairing() }) {
                            Text(appStrings.cancel, color = secondaryTextColor())
                        }
                    }
                )
            }

            // Custom Toast Overlay (Parity with iOS Utilities/Toast.swift)
            Box(
                modifier = Modifier
                    .fillMaxSize()
                    .padding(bottom = 50.dp),
                contentAlignment = Alignment.BottomCenter
            ) {
                AnimatedVisibility(
                    visible = toastMessage != null,
                    enter = slideInVertically(initialOffsetY = { it / 2 }) + fadeIn(),
                    exit = slideOutVertically(targetOffsetY = { it / 2 }) + fadeOut()
                ) {
                    toastMessage?.let { msg ->
                        ToastView(message = msg, isError = isToastError)
                    }
                }
            }
        }
    }
}

@Composable
fun ToastView(message: String, isError: Boolean) {
    Row(
        modifier = Modifier
            .wrapContentSize()
            .clip(RoundedCornerShape(22.dp))
            .background(toastBackgroundColor())
            .border(1.dp, Color.White.copy(alpha = 0.1f), RoundedCornerShape(22.dp))
            .padding(horizontal = 16.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp)
    ) {
        Icon(
            imageVector = if (isError) Icons.Default.Warning else Icons.Default.CheckCircle,
            contentDescription = null,
            tint = if (isError) Color.Red else Color.Green,
            modifier = Modifier.size(16.dp)
        )

        Text(
            text = message,
            fontSize = 14.sp,
            color = Color.White,
            maxLines = 2,
            overflow = TextOverflow.Ellipsis
        )
    }
}
