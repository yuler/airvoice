package cc.yuler.airvoice.ui.screens

import android.os.Build
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import cc.yuler.airvoice.models.VoiceCalibrationTarget
import cc.yuler.airvoice.services.AirvoiceAccessibilityService
import cc.yuler.airvoice.ui.i18n.LocalAppStrings
import cc.yuler.airvoice.ui.i18n.remoteVoice
import cc.yuler.airvoice.ui.theme.*
import cc.yuler.airvoice.ui.viewmodel.AirvoiceViewModel
import java.util.Locale

@Composable
internal fun RemoteVoiceSettingsSection(
    viewModel: AirvoiceViewModel,
    onStartCalibration: (VoiceCalibrationTarget) -> Unit,
    onToast: (String) -> Unit
) {
    val strings = LocalAppStrings.current.remoteVoice
    val context = LocalContext.current
    val settings by viewModel.settings.collectAsState()
    val accessibilityConnected by AirvoiceAccessibilityService.isConnected.collectAsState()
    val calibrations by viewModel.voiceCalibrationStore.calibrations.collectAsState()
    val currentKey = viewModel.currentCalibrationKey()
    val entry = calibrations[currentKey.storageKey]

    SettingsSection(title = strings.sectionTitle) {
        SettingsToggleRow(
            label = strings.enabledLabel,
            checked = settings.remoteVoiceTriggerEnabled,
            onCheckedChange = { viewModel.setRemoteVoiceTriggerEnabled(it) }
        )

        AnimatedVisibility(visible = settings.remoteVoiceTriggerEnabled) {
            Column {
                SettingsDivider()

        // Accessibility status row
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 14.dp, vertical = 12.dp),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically
        ) {
            Text(
                text = strings.accessibilityLabel,
                fontSize = 14.sp,
                color = primaryTextColor()
            )
            Row(
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(6.dp),
                modifier = Modifier
                    .clip(RoundedCornerShape(8.dp))
                    .background(chipBackgroundColor())
                    .padding(horizontal = 8.dp, vertical = 4.dp)
            ) {
                Box(
                    modifier = Modifier
                        .size(7.dp)
                        .clip(CircleShape)
                        .background(
                            if (accessibilityConnected) {
                                AppColors.statusBarConnected
                            } else {
                                AppColors.statusBarDisconnected
                            }
                        )
                )
                Text(
                    text = if (accessibilityConnected) strings.statusEnabled else strings.statusDisabled,
                    fontSize = 12.sp,
                    fontWeight = FontWeight.Medium,
                    color = if (accessibilityConnected) primaryTextColor() else secondaryTextColor()
                )
            }
        }

        SettingsDivider()

        SettingsActionRow(
            label = strings.openAccessibilitySettings,
            textColor = AppColors.accent,
            enabled = true,
            onClick = { AirvoiceAccessibilityService.openAccessibilitySettings(context) }
        )

        if (!accessibilityConnected) {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(horizontal = 14.dp)
                    .padding(bottom = 12.dp),
                verticalArrangement = Arrangement.spacedBy(6.dp)
            ) {
                val requiresRestrictedSettings = Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU
                Text(
                    text = if (requiresRestrictedSettings) {
                        strings.restrictedSettingsHint
                    } else {
                        strings.legacyAccessibilityHint
                    },
                    fontSize = 12.sp,
                    lineHeight = 16.sp,
                    color = secondaryTextColor()
                )
                if (requiresRestrictedSettings) {
                    Text(
                        text = strings.openAppInfo,
                        fontSize = 12.sp,
                        fontWeight = FontWeight.Medium,
                        color = AppColors.accent,
                        modifier = Modifier.clickable {
                            AirvoiceAccessibilityService.openAppInfoSettings(context)
                        }
                    )
                }
            }
        }

        SettingsDivider()

        // Calibration status row
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 14.dp, vertical = 12.dp),
            verticalArrangement = Arrangement.spacedBy(4.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = strings.calibrationStatusLabel,
                    fontSize = 14.sp,
                    color = primaryTextColor()
                )
                Text(
                    text = if (entry != null) strings.statusCalibrated else strings.statusNotCalibrated,
                    fontSize = 12.sp,
                    fontWeight = FontWeight.Medium,
                    color = if (entry != null) AppColors.statusBarConnected else secondaryTextColor()
                )
            }
            if (entry != null) {
                val startText = formatPoint(entry.start.xRatio, entry.start.yRatio)
                val detail = if (entry.stop != null) {
                    "$startText · ${strings.separateStopCalibrated} (${formatPoint(entry.stop.xRatio, entry.stop.yRatio)})"
                } else {
                    startText
                }
                Text(
                    text = detail,
                    fontSize = 11.sp,
                    fontFamily = FontFamily.Monospace,
                    color = secondaryTextColor()
                )
            }
        }

        SettingsDivider()

        SettingsActionRow(
            label = strings.calibrateStartAction,
            textColor = AppColors.accent,
            enabled = accessibilityConnected,
            onClick = { onStartCalibration(VoiceCalibrationTarget.START) }
        )

        if (entry != null) {
            SettingsDivider()
            SettingsActionRow(
                label = strings.calibrateStopAction,
                textColor = primaryTextColor(),
                enabled = accessibilityConnected,
                onClick = { onStartCalibration(VoiceCalibrationTarget.STOP) }
            )
            SettingsDivider()
            SettingsActionRow(
                label = strings.clearCalibrationAction,
                textColor = AppColors.statusBarError,
                enabled = true,
                onClick = {
                    viewModel.clearCurrentVoiceCalibration()
                    onToast(strings.toastCalibrationCleared)
                }
            )
        }
            }
        }
    }
}

private fun formatPoint(xRatio: Float, yRatio: Float): String =
    String.format(Locale.US, "%d%%, %d%%", (xRatio * 100).toInt(), (yRatio * 100).toInt())
