package cc.yuler.airvoice.ui.components

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.KeyboardReturn
import androidx.compose.material.icons.automirrored.filled.Send
import androidx.compose.material.icons.filled.Bolt
import androidx.compose.material.icons.filled.FlashOff
import androidx.compose.material.icons.filled.Mic
import androidx.compose.material.icons.filled.MicOff
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import cc.yuler.airvoice.ui.i18n.LocalAppStrings
import cc.yuler.airvoice.ui.i18n.remoteVoice
import cc.yuler.airvoice.ui.theme.AppColors
import cc.yuler.airvoice.ui.theme.borderColor
import cc.yuler.airvoice.ui.theme.chipBackgroundColor
import cc.yuler.airvoice.ui.theme.primaryTextColor
import cc.yuler.airvoice.ui.theme.secondaryTextColor
import cc.yuler.airvoice.ui.theme.sendButtonBackgroundColor

private val PillShape = RoundedCornerShape(22.dp)

@Composable
fun SendActionBar(
    autoSendEnabled: Boolean,
    remoteVoiceEnabled: Boolean,
    isConnected: Boolean,
    supportsKey: Boolean,
    inFlight: Boolean,
    onToggleAutoSend: () -> Unit,
    onToggleRemoteVoice: () -> Unit,
    onManualSend: () -> Unit,
    onSendWithEnter: () -> Unit,
    modifier: Modifier = Modifier
) {
    val strings = LocalAppStrings.current
    val btnEnabled = isConnected && !inFlight

    val toggleBg by animateColorAsState(
        targetValue = if (autoSendEnabled) AppColors.accent.copy(alpha = 0.14f) else chipBackgroundColor(),
        animationSpec = tween(180),
        label = "autoSendToggleBg"
    )
    val toggleBorder by animateColorAsState(
        targetValue = if (autoSendEnabled) AppColors.accent.copy(alpha = 0.5f) else borderColor(),
        animationSpec = tween(180),
        label = "autoSendToggleBorder"
    )
    val toggleFg by animateColorAsState(
        targetValue = if (autoSendEnabled) AppColors.accent else secondaryTextColor(),
        animationSpec = tween(180),
        label = "autoSendToggleFg"
    )

    val remoteVoiceBg by animateColorAsState(
        targetValue = if (remoteVoiceEnabled) AppColors.accent.copy(alpha = 0.14f) else chipBackgroundColor(),
        animationSpec = tween(180),
        label = "remoteVoiceToggleBg"
    )
    val remoteVoiceBorder by animateColorAsState(
        targetValue = if (remoteVoiceEnabled) AppColors.accent.copy(alpha = 0.5f) else borderColor(),
        animationSpec = tween(180),
        label = "remoteVoiceToggleBorder"
    )
    val remoteVoiceFg by animateColorAsState(
        targetValue = if (remoteVoiceEnabled) AppColors.accent else secondaryTextColor(),
        animationSpec = tween(180),
        label = "remoteVoiceToggleFg"
    )

    val sendBtnBg = sendButtonBackgroundColor()
    val sendBg by animateColorAsState(
        targetValue = if (autoSendEnabled) {
            if (btnEnabled) sendBtnBg else sendBtnBg.copy(alpha = 0.5f)
        } else {
            AppColors.accent.copy(alpha = if (btnEnabled) 1f else 0.35f)
        },
        animationSpec = tween(180),
        label = "sendBtnBg"
    )
    val sendFg by animateColorAsState(
        targetValue = if (autoSendEnabled) {
            if (btnEnabled) primaryTextColor() else secondaryTextColor().copy(alpha = 0.4f)
        } else {
            Color.White.copy(alpha = if (btnEnabled) 1f else 0.7f)
        },
        animationSpec = tween(180),
        label = "sendBtnFg"
    )
    val sendDividerColor = if (autoSendEnabled) {
        borderColor()
    } else {
        Color.White.copy(alpha = if (btnEnabled) 0.28f else 0.18f)
    }

    Row(
        modifier = modifier.fillMaxWidth(),
        horizontalArrangement = Arrangement.spacedBy(8.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Box(
            modifier = Modifier
                .height(44.dp)
                .clip(PillShape)
                .background(toggleBg)
                .border(1.dp, toggleBorder, PillShape)
                .semantics { contentDescription = strings.autoSendLabel }
                .toggleable(
                    value = autoSendEnabled,
                    role = Role.Switch,
                    onValueChange = { onToggleAutoSend() }
                )
                .padding(horizontal = 14.dp),
            contentAlignment = Alignment.Center
        ) {
            Row(
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(5.dp)
            ) {
                Icon(
                    imageVector = if (autoSendEnabled) Icons.Default.Bolt else Icons.Default.FlashOff,
                    contentDescription = null,
                    modifier = Modifier.size(16.dp),
                    tint = toggleFg
                )
                Text(
                    text = strings.autoSendShort,
                    fontSize = 14.sp,
                    fontWeight = FontWeight.SemiBold,
                    color = toggleFg,
                    maxLines = 1,
                    softWrap = false
                )
            }
        }

        Box(
            modifier = Modifier
                .height(44.dp)
                .clip(PillShape)
                .background(remoteVoiceBg)
                .border(1.dp, remoteVoiceBorder, PillShape)
                .semantics { contentDescription = strings.remoteVoice.homeLabel }
                .toggleable(
                    value = remoteVoiceEnabled,
                    role = Role.Switch,
                    onValueChange = { onToggleRemoteVoice() }
                )
                .padding(horizontal = 14.dp),
            contentAlignment = Alignment.Center
        ) {
            Row(
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(5.dp)
            ) {
                Icon(
                    imageVector = if (remoteVoiceEnabled) Icons.Default.Mic else Icons.Default.MicOff,
                    contentDescription = null,
                    modifier = Modifier.size(16.dp),
                    tint = remoteVoiceFg
                )
                Text(
                    text = strings.remoteVoice.shortLabel,
                    fontSize = 14.sp,
                    fontWeight = FontWeight.SemiBold,
                    color = remoteVoiceFg,
                    maxLines = 1,
                    softWrap = false
                )
            }
        }

        if (!supportsKey) {
            Box(
                modifier = Modifier
                    .weight(1f)
                    .height(44.dp)
                    .clip(PillShape)
                    .background(sendBg)
                    .clickable(enabled = btnEnabled) { onManualSend() },
                contentAlignment = Alignment.Center
            ) {
                Row(
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.Center
                ) {
                    Icon(
                        imageVector = Icons.AutoMirrored.Filled.Send,
                        contentDescription = null,
                        modifier = Modifier.size(16.dp),
                        tint = sendFg
                    )
                    Spacer(modifier = Modifier.width(8.dp))
                    Text(
                        text = strings.sendToPc,
                        fontSize = 15.sp,
                        fontWeight = FontWeight.SemiBold,
                        color = sendFg,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis
                    )
                }
            }
        } else {
            Row(
                modifier = Modifier
                    .weight(1f)
                    .height(44.dp)
                    .clip(PillShape)
                    .background(sendBg),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Box(
                    modifier = Modifier
                        .weight(1f)
                        .fillMaxHeight()
                        .semantics { contentDescription = strings.sendToPc }
                        .clickable(enabled = btnEnabled) { onManualSend() },
                    contentAlignment = Alignment.Center
                ) {
                    Row(
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.Center
                    ) {
                        Icon(
                            imageVector = Icons.AutoMirrored.Filled.Send,
                            contentDescription = null,
                            modifier = Modifier.size(16.dp),
                            tint = sendFg
                        )
                        Spacer(modifier = Modifier.width(6.dp))
                        Text(
                            text = strings.sendShort,
                            fontSize = 15.sp,
                            fontWeight = FontWeight.SemiBold,
                            color = sendFg,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis
                        )
                    }
                }

                Box(
                    modifier = Modifier
                        .width(1.dp)
                        .height(22.dp)
                        .background(sendDividerColor)
                )

                Box(
                    modifier = Modifier
                        .width(46.dp)
                        .fillMaxHeight()
                        .semantics { contentDescription = strings.sendAndEnter }
                        .clickable(enabled = btnEnabled) { onSendWithEnter() },
                    contentAlignment = Alignment.Center
                ) {
                    Icon(
                        imageVector = Icons.AutoMirrored.Filled.KeyboardReturn,
                        contentDescription = null,
                        modifier = Modifier.size(18.dp),
                        tint = sendFg
                    )
                }
            }
        }
    }
}
