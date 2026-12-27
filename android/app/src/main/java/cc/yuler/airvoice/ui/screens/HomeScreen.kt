package cc.yuler.airvoice.ui.screens

// Top-left status bar host switcher dropdown lives in HostSwitcherMenu.kt.
// InputMethodTipsView lives in ui/components/InputMethodTipsView.kt.
// SendActionBar (Auto-send toggle + Send button) lives in ui/components/SendActionBar.kt.
import android.content.Context
import android.graphics.Point
import android.os.Build
import android.view.WindowManager
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.BarChart
import androidx.compose.material.icons.filled.QrCodeScanner
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.scale
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.boundsInWindow
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.platform.LocalLifecycleOwner
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import kotlinx.coroutines.flow.collectLatest
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import cc.yuler.airvoice.models.ShortcutPresets
import cc.yuler.airvoice.models.VoicePoint
import cc.yuler.airvoice.services.ActiveTransport
import cc.yuler.airvoice.services.AirvoiceAccessibilityService
import cc.yuler.airvoice.services.ConnectionStatus
import cc.yuler.airvoice.services.RemoteVoiceState
import cc.yuler.airvoice.ui.components.AccessibilityRecoveryBanner
import cc.yuler.airvoice.ui.components.InputMethodTipsView
import cc.yuler.airvoice.ui.components.SendActionBar
import cc.yuler.airvoice.ui.components.ShortcutBar
import cc.yuler.airvoice.ui.components.shouldShowAccessibilityRecoveryBanner
import cc.yuler.airvoice.ui.i18n.LocalAppStrings
import cc.yuler.airvoice.ui.i18n.remoteVoice
import cc.yuler.airvoice.ui.theme.*
import cc.yuler.airvoice.ui.viewmodel.AirvoiceViewModel

@Composable
fun HomeScreen(
    viewModel: AirvoiceViewModel,
    isOverlayOpen: Boolean = false,
    onScanQr: () -> Unit = {},
    onOpenStats: () -> Unit = {},
    onOpenSettings: () -> Unit = {},
    onOpenShortcutEditor: () -> Unit = {}
) {
    val strings = LocalAppStrings.current
    val text by viewModel.inputText.collectAsState()
    val status by viewModel.connectionManager.status.collectAsState()
    val activeTransport by viewModel.connectionManager.activeTransport.collectAsState()
    val countdownActive by viewModel.autoSendController.countdownActive.collectAsState()
    val countdownToken by viewModel.autoSendController.countdownToken.collectAsState()
    val inFlight by viewModel.autoSendController.inFlight.collectAsState()
    val sendTimedOut by viewModel.sendTimedOut.collectAsState()
    val settings by viewModel.settings.collectAsState()
    val pairedHosts by viewModel.pairedHosts.collectAsState()
    val activeHostId by viewModel.activeHostId.collectAsState()
    val activeHost by viewModel.pairedHost.collectAsState()
    val activeShortcutOS by viewModel.activeShortcutOS.collectAsState()
    val remoteVoiceState by viewModel.remoteVoiceController.state.collectAsState()
    val pendingCalibration by viewModel.pendingCalibration.collectAsState()
    val accessibilityConnected by AirvoiceAccessibilityService.isConnected.collectAsState()
    val hostSupportsKey by viewModel.connectionManager.hostSupportsKey.collectAsState()
    val allShortcuts by viewModel.shortcutStore.shortcuts.collectAsState()
    val shortcutKeys = allShortcuts[activeShortcutOS] ?: ShortcutPresets.defaultsFor(activeShortcutOS)

    val focusRequester = remember { FocusRequester() }
    val focusManager = LocalFocusManager.current
    val keyboardController = LocalSoftwareKeyboardController.current
    val lifecycleOwner = LocalLifecycleOwner.current
    val isWindowFocused = LocalWindowInfo.current.isWindowFocused

    val bgColor = backgroundColor()
    val textColor = primaryTextColor()
    val subTextColor = secondaryTextColor()
    val editorBg = secondaryBackgroundColor()
    val borderClr = borderColor()
    val placeholderClr = placeholderTextColor()

    val density = LocalDensity.current
    val imeInsets = WindowInsets.ime
    var isResumed by remember(lifecycleOwner) {
        mutableStateOf(lifecycleOwner.lifecycle.currentState.isAtLeast(Lifecycle.State.RESUMED))
    }
    DisposableEffect(lifecycleOwner) {
        val observer = LifecycleEventObserver { _, event ->
            when (event) {
                Lifecycle.Event.ON_RESUME -> isResumed = true
                Lifecycle.Event.ON_PAUSE -> isResumed = false
                else -> Unit
            }
        }
        lifecycleOwner.lifecycle.addObserver(observer)
        onDispose { lifecycleOwner.lifecycle.removeObserver(observer) }
    }

    val currentIsResumed by rememberUpdatedState(isResumed)
    val currentIsOverlayOpen by rememberUpdatedState(isOverlayOpen)
    val currentIsWindowFocused by rememberUpdatedState(isWindowFocused)
    var suppressNextImeSend by remember { mutableStateOf(false) }
    val autoFocusTracker = remember { HomeKeyboardAutoFocusTracker() }
    var autoFocusToken by remember { mutableIntStateOf(0) }
    val context = LocalContext.current
    val hostView = LocalView.current
    var accessibilityBannerDismissed by remember { mutableStateOf(false) }
    val accessibilityStatus = remember(accessibilityConnected, isResumed) {
        AirvoiceAccessibilityService.currentStatus(context)
    }
    LaunchedEffect(accessibilityConnected, settings.remoteVoiceTriggerEnabled) {
        if (accessibilityConnected || !settings.remoteVoiceTriggerEnabled) {
            accessibilityBannerDismissed = false
        }
    }

    LaunchedEffect(isResumed, isOverlayOpen, isWindowFocused) {
        val transition = autoFocusTracker.onStateChanged(
            isResumed = isResumed,
            isOverlayOpen = isOverlayOpen,
            isWindowFocused = isWindowFocused
        )
        if (transition.shouldClearFocus) {
            // Pause and overlay-driven focus clears dismiss the IME without a user
            // "done" gesture; suppress Auto-Send the same way chrome buttons do.
            suppressNextImeSend = true
            focusManager.clearFocus(force = true)
            if (isOverlayOpen) {
                keyboardController?.hide()
            }
        }
        if (transition.shouldRequestFocusAndIme) {
            autoFocusToken += 1
        }
    }
    LaunchedEffect(autoFocusToken) {
        if (autoFocusToken == 0) return@LaunchedEffect
        focusEditorAndShowKeyboard(
            focusManager = focusManager,
            focusRequester = focusRequester,
            keyboardController = keyboardController,
            hostView = hostView,
            isImeVisible = { imeInsets.getBottom(density) > 0 },
            canStillShow = { currentIsResumed && !currentIsOverlayOpen && currentIsWindowFocused }
        )
    }
    LaunchedEffect(viewModel) {
        viewModel.editorFocusRequests.collectLatest {
            focusEditorAndShowKeyboard(
                focusManager = focusManager,
                focusRequester = focusRequester,
                keyboardController = keyboardController,
                hostView = hostView,
                isImeVisible = { imeInsets.getBottom(density) > 0 },
                canStillShow = { currentIsResumed && !currentIsOverlayOpen && currentIsWindowFocused }
            )
        }
    }
    LaunchedEffect(density, imeInsets) {
        var prevImeVisible = false
        snapshotFlow { imeInsets.getBottom(density) > 0 }
            .collect { isImeVisible ->
                viewModel.setImeVisible(isImeVisible)
                if (prevImeVisible && !isImeVisible) {
                    if (shouldSendDraftOnImeHide(
                            suppressNextImeSend = suppressNextImeSend,
                            isOverlayOpen = currentIsOverlayOpen,
                            isResumed = currentIsResumed
                        )
                    ) {
                        viewModel.triggerImmediateSend()
                    }
                    suppressNextImeSend = false
                } else if (isImeVisible) {
                    suppressNextImeSend = false
                }
                prevImeVisible = isImeVisible
            }
    }

    val isConnected = status is ConnectionStatus.Connected
    val shouldBlinkStatusDot = isConnected && !sendTimedOut

    val infiniteTransition = rememberInfiniteTransition(label = "breathing")
    val breathAlpha by infiniteTransition.animateFloat(
        initialValue = 1f,
        targetValue = 0.4f,
        animationSpec = infiniteRepeatable(
            animation = tween(1000),
            repeatMode = RepeatMode.Reverse
        ),
        label = "breathAlpha"
    )
    val breathScale by infiniteTransition.animateFloat(
        initialValue = 1f,
        targetValue = 1.25f,
        animationSpec = infiniteRepeatable(
            animation = tween(1000),
            repeatMode = RepeatMode.Reverse
        ),
        label = "breathScale"
    )

    Box(modifier = Modifier.fillMaxSize().background(bgColor)) {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .statusBarsPadding()
                .windowInsetsPadding(WindowInsets.navigationBars.union(WindowInsets.ime))
        ) {
            // Status bar
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(horizontal = 16.dp, vertical = 8.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                val dotColor = when (status) {
                    is ConnectionStatus.Connected -> if (!sendTimedOut) AppColors.statusBarConnected else AppColors.statusBarConnecting
                    is ConnectionStatus.Connecting -> AppColors.statusBarConnecting
                    is ConnectionStatus.WaitingForHost -> AppColors.statusBarConnecting
                    is ConnectionStatus.Error -> AppColors.statusBarError
                    ConnectionStatus.Disconnected -> AppColors.statusBarDisconnected
                }
                val isRelayTransport = activeTransport is ActiveTransport.Relay
                val activeCustomName = activeHost?.name?.trim()?.takeIf { it.isNotEmpty() }
                val label = when (status) {
                    is ConnectionStatus.Connected -> {
                        activeCustomName
                            ?: (status as ConnectionStatus.Connected).host?.takeIf { it.isNotBlank() }
                            ?: strings.defaultHostName
                    }
                    is ConnectionStatus.Connecting -> strings.statusConnecting
                    is ConnectionStatus.WaitingForHost -> strings.statusWaitingForHost
                    is ConnectionStatus.Error -> strings.statusError
                    ConnectionStatus.Disconnected -> strings.statusDisconnected
                }

                val transportBadgeText = when (activeTransport) {
                    is ActiveTransport.Lan -> strings.badgeLan
                    is ActiveTransport.Relay -> strings.badgeRelayE2E
                    ActiveTransport.None -> null
                }

                HostSwitcherStatusPill(
                    label = label,
                    dotColor = dotColor,
                    shouldBlink = shouldBlinkStatusDot,
                    breathAlpha = breathAlpha,
                    breathScale = breathScale,
                    transportBadgeText = transportBadgeText,
                    isRelayTransport = isRelayTransport,
                    pairedHosts = pairedHosts,
                    activeHostId = activeHostId,
                    onSelectHost = { viewModel.switchHost(it) },
                    onScanNewDevice = {
                        suppressNextImeSend = true
                        keyboardController?.hide()
                        onScanQr()
                    },
                    modifier = Modifier.weight(1f)
                )

                Spacer(modifier = Modifier.width(8.dp))

                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    // QR scanner button — slightly above shortcut key height (34dp)
                    Box(
                        modifier = Modifier
                            .size(36.dp)
                            .clip(CircleShape)
                            .background(chipBackgroundColor())
                            .clickable {
                                suppressNextImeSend = true
                                focusManager.clearFocus(force = true)
                                keyboardController?.hide()
                                onScanQr()
                            },
                        contentAlignment = Alignment.Center
                    ) {
                        Icon(
                            imageVector = Icons.Default.QrCodeScanner,
                            contentDescription = strings.cdScanQr,
                            tint = textColor,
                            modifier = Modifier.size(20.dp)
                        )
                    }

                    // Usage Stats button
                    Box(
                        modifier = Modifier
                            .size(36.dp)
                            .clip(CircleShape)
                            .background(chipBackgroundColor())
                            .clickable {
                                suppressNextImeSend = true
                                focusManager.clearFocus(force = true)
                                keyboardController?.hide()
                                onOpenStats()
                            },
                        contentAlignment = Alignment.Center
                    ) {
                        Icon(
                            imageVector = Icons.Default.BarChart,
                            contentDescription = strings.statsTitle,
                            tint = textColor,
                            modifier = Modifier.size(20.dp)
                        )
                    }

                    // Settings button
                    Box(
                        modifier = Modifier
                            .size(36.dp)
                            .clip(CircleShape)
                            .background(chipBackgroundColor())
                            .clickable {
                                suppressNextImeSend = true
                                keyboardController?.hide()
                                onOpenSettings()
                            },
                        contentAlignment = Alignment.Center
                    ) {
                        Icon(
                            imageVector = Icons.Default.Settings,
                            contentDescription = strings.cdSettings,
                            tint = textColor,
                            modifier = Modifier.size(20.dp)
                        )
                    }
                }
            }

            // AutoSendCountdownBar (drains from 1 to 0 over configured autoSendDelayMs)
            AutoSendCountdownBar(
                active = settings.autoSendEnabled && countdownActive,
                token = countdownToken,
                duration = settings.autoSendDelayMs
            )

            // Main content
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .weight(1f)
                    .padding(top = 12.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                if (pendingCalibration != null) {
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(horizontal = 20.dp)
                            .clip(RoundedCornerShape(12.dp))
                            .background(AppColors.accent.copy(alpha = 0.14f))
                            .border(1.dp, AppColors.accent.copy(alpha = 0.45f), RoundedCornerShape(12.dp))
                            .padding(horizontal = 14.dp, vertical = 10.dp),
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.SpaceBetween
                    ) {
                        Text(
                            text = strings.remoteVoice.calibrationWaitKeyboardPrompt,
                            fontSize = 13.sp,
                            color = textColor,
                            modifier = Modifier.weight(1f)
                        )
                        Spacer(modifier = Modifier.width(8.dp))
                        Text(
                            text = strings.remoteVoice.overlayCancel,
                            fontSize = 13.sp,
                            fontWeight = FontWeight.SemiBold,
                            color = AppColors.accent,
                            modifier = Modifier.clickable { viewModel.cancelVoiceCalibration() }
                        )
                    }
                } else if (
                    shouldShowAccessibilityRecoveryBanner(
                        remoteVoiceEnabled = settings.remoteVoiceTriggerEnabled,
                        status = accessibilityStatus,
                        dismissedForSession = accessibilityBannerDismissed
                    )
                ) {
                    AccessibilityRecoveryBanner(
                        status = accessibilityStatus,
                        onOpenSettings = {
                            suppressNextImeSend = true
                            AirvoiceAccessibilityService.openAccessibilitySettings(context)
                        },
                        onDismiss = { accessibilityBannerDismissed = true }
                    )
                }

                // Editor
                val isVoiceListening = remoteVoiceState == RemoteVoiceState.LISTENING
                val editorBorderColor = if (isVoiceListening) {
                    AppColors.accent.copy(alpha = breathAlpha)
                } else {
                    borderClr
                }
                val editorBorderWidth = if (isVoiceListening) 2.dp else 1.dp
                Box(
                    modifier = Modifier
                        .fillMaxWidth()
                        .weight(1f)
                        .padding(horizontal = 20.dp)
                        .onGloballyPositioned { coords ->
                            val bounds = coords.boundsInWindow()
                            val (screenW, screenH) = realScreenSizePx(context)
                            if (screenW > 0 && screenH > 0) {
                                val winLoc = IntArray(2)
                                hostView.getLocationOnScreen(winLoc)
                                val centerX = winLoc[0] + bounds.center.x
                                val centerY = winLoc[1] + bounds.center.y
                                viewModel.setEditorTapPoint(
                                    VoicePoint(
                                        xRatio = centerX / screenW.toFloat(),
                                        yRatio = centerY / screenH.toFloat()
                                    ).clamped()
                                )
                            }
                        }
                        .border(editorBorderWidth, editorBorderColor, RoundedCornerShape(16.dp))
                        .background(editorBg, RoundedCornerShape(16.dp))
                ) {
                    TextField(
                        value = text,
                        onValueChange = { viewModel.updateInputText(it) },
                        placeholder = {
                            Text(
                                text = strings.editorPlaceholder,
                                color = placeholderClr
                            )
                        },
                        modifier = Modifier
                            .fillMaxSize()
                            .focusRequester(focusRequester),
                        colors = TextFieldDefaults.colors(
                            focusedContainerColor = Color.Transparent,
                            unfocusedContainerColor = Color.Transparent,
                            disabledContainerColor = Color.Transparent,
                            focusedIndicatorColor = Color.Transparent,
                            unfocusedIndicatorColor = Color.Transparent
                        ),
                        textStyle = LocalTextStyle.current.copy(color = textColor)
                    )
                }

                // Bottom controls
                Column(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(horizontal = 20.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                    verticalArrangement = Arrangement.spacedBy(12.dp)
                ) {
                    if (inFlight) {
                        Row(
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.spacedBy(6.dp),
                            modifier = Modifier
                                .background(chipBackgroundColor(), RoundedCornerShape(14.dp))
                                .padding(horizontal = 12.dp, vertical = 6.dp)
                        ) {
                            CircularProgressIndicator(
                                modifier = Modifier.size(12.dp),
                                strokeWidth = 2.dp,
                                color = subTextColor
                            )
                            Text(strings.sending, fontSize = 12.sp, color = subTextColor)
                            TextButton(
                                onClick = { viewModel.cancelSend() },
                                contentPadding = PaddingValues(0.dp),
                                modifier = Modifier.height(20.dp)
                            ) {
                                Text(
                                    strings.cancel,
                                    fontSize = 12.sp,
                                    fontWeight = FontWeight.SemiBold,
                                    color = AppColors.accent
                                )
                            }
                        }
                    } else if (status is ConnectionStatus.WaitingForHost) {
                        Text(
                            text = strings.waitingForHostHint,
                            fontSize = 12.sp,
                            color = subTextColor
                        )
                    } else if (!isConnected) {
                        Text(
                            text = strings.promptScanQr,
                            fontSize = 12.sp,
                            color = subTextColor
                        )
                    }

                    SendActionBar(
                        autoSendEnabled = settings.autoSendEnabled,
                        remoteVoiceEnabled = settings.remoteVoiceTriggerEnabled,
                        isConnected = isConnected,
                        supportsKey = hostSupportsKey,
                        inFlight = inFlight,
                        onToggleAutoSend = { viewModel.toggleAutoSend() },
                        onToggleRemoteVoice = { viewModel.toggleRemoteVoiceTrigger() },
                        onManualSend = { viewModel.manualSend() },
                        onSendWithEnter = { viewModel.manualSend(appendEnter = true) }
                    )

                    if (settings.showInputTips) {
                        InputMethodTipsView()
                    }
                }

                ShortcutBar(
                    keys = shortcutKeys,
                    os = activeShortcutOS,
                    showShortcuts = settings.showShortcutBar,
                    enabled = isConnected,
                    canClear = text.isNotEmpty(),
                    onClearClick = { viewModel.clearInput() },
                    onKeyTap = { key -> viewModel.sendShortcutKey(key) },
                    onEditClick = {
                        suppressNextImeSend = true
                        keyboardController?.hide()
                        onOpenShortcutEditor()
                    },
                    modifier = Modifier.padding(bottom = 10.dp)
                )
            }
        }
    }
}

@Composable
fun AutoSendCountdownBar(active: Boolean, token: Int, duration: Long) {
    val progress = remember { Animatable(0f) }

    LaunchedEffect(token, active) {
        if (active) {
            progress.snapTo(1f)
            progress.animateTo(
                targetValue = 0f,
                animationSpec = tween(durationMillis = duration.toInt(), easing = LinearEasing)
            )
        } else {
            progress.snapTo(0f)
        }
    }

    Box(
        modifier = Modifier
            .fillMaxWidth()
            .height(3.dp)
            .background(Color.Transparent)
    ) {
        if (active) {
            Box(
                modifier = Modifier
                    .fillMaxHeight()
                    .fillMaxWidth(progress.value)
                    .background(countdownBarColor())
            )
        }
    }
}

private fun realScreenSizePx(context: Context): Pair<Int, Int> {
    val wm = context.getSystemService(Context.WINDOW_SERVICE) as WindowManager
    return if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
        val bounds = wm.currentWindowMetrics.bounds
        bounds.width() to bounds.height()
    } else {
        val point = Point()
        @Suppress("DEPRECATION")
        wm.defaultDisplay.getRealSize(point)
        point.x to point.y
    }
}
