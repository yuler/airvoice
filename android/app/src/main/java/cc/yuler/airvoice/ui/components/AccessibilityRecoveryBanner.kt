package cc.yuler.airvoice.ui.components

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Close
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import cc.yuler.airvoice.services.AccessibilityServiceStatus
import cc.yuler.airvoice.ui.i18n.LocalAppStrings
import cc.yuler.airvoice.ui.i18n.remoteVoice
import cc.yuler.airvoice.ui.theme.AppColors
import cc.yuler.airvoice.ui.theme.primaryTextColor
import cc.yuler.airvoice.ui.theme.secondaryTextColor

internal fun shouldShowAccessibilityRecoveryBanner(
    remoteVoiceEnabled: Boolean,
    status: AccessibilityServiceStatus,
    dismissedForSession: Boolean
): Boolean =
    remoteVoiceEnabled &&
        status != AccessibilityServiceStatus.CONNECTED &&
        !dismissedForSession

@Composable
internal fun AccessibilityRecoveryBanner(
    status: AccessibilityServiceStatus,
    onOpenSettings: () -> Unit,
    onDismiss: () -> Unit,
    modifier: Modifier = Modifier
) {
    val strings = LocalAppStrings.current.remoteVoice
    val isUnbound = status == AccessibilityServiceStatus.ENABLED_BUT_UNBOUND
    val message = if (isUnbound) strings.bannerUnboundTitle else strings.bannerDisabledTitle
    val actionLabel = if (isUnbound) strings.bannerActionReenable else strings.bannerActionOpen

    Row(
        modifier = modifier
            .fillMaxWidth()
            .padding(horizontal = 20.dp)
            .clip(RoundedCornerShape(12.dp))
            .background(AppColors.statusBarConnecting.copy(alpha = 0.14f))
            .border(1.dp, AppColors.statusBarConnecting.copy(alpha = 0.40f), RoundedCornerShape(12.dp))
            .padding(horizontal = 12.dp, vertical = 9.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(8.dp)
    ) {
        Box(
            modifier = Modifier
                .size(7.dp)
                .clip(CircleShape)
                .background(AppColors.statusBarConnecting)
        )
        Text(
            text = message,
            fontSize = 13.sp,
            color = primaryTextColor(),
            modifier = Modifier.weight(1f)
        )
        Text(
            text = actionLabel,
            fontSize = 13.sp,
            fontWeight = FontWeight.SemiBold,
            color = AppColors.accent,
            modifier = Modifier
                .clip(RoundedCornerShape(6.dp))
                .clickable(onClick = onOpenSettings)
                .padding(horizontal = 6.dp, vertical = 4.dp)
        )
        Box(
            modifier = Modifier
                .size(24.dp)
                .clip(CircleShape)
                .clickable(onClick = onDismiss),
            contentAlignment = Alignment.Center
        ) {
            Icon(
                imageVector = Icons.Default.Close,
                contentDescription = strings.bannerDismissCd,
                tint = secondaryTextColor(),
                modifier = Modifier.size(16.dp)
            )
        }
    }
}
