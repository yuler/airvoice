package cc.yuler.airvoice.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.filled.QrCodeScanner
import androidx.compose.material.icons.filled.SwapHoriz
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.scale
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import cc.yuler.airvoice.models.PairedHost
import cc.yuler.airvoice.ui.i18n.LocalAppStrings
import cc.yuler.airvoice.ui.theme.*

@Composable
internal fun HostSwitcherStatusPill(
    label: String,
    dotColor: Color,
    shouldBlink: Boolean,
    breathAlpha: Float,
    breathScale: Float,
    transportBadgeText: String?,
    isRelayTransport: Boolean,
    pairedHosts: List<PairedHost>,
    activeHostId: String?,
    onSelectHost: (String) -> Unit,
    onScanNewDevice: () -> Unit,
    modifier: Modifier = Modifier
) {
    val strings = LocalAppStrings.current
    val textColor = primaryTextColor()
    val subTextColor = secondaryTextColor()
    val borderClr = borderColor()
    var showHostMenu by remember { mutableStateOf(false) }

    Box(
        modifier = modifier,
        contentAlignment = Alignment.CenterStart
    ) {
        Row(
            modifier = Modifier
                .clip(RoundedCornerShape(8.dp))
                .clickable { showHostMenu = true }
                .padding(horizontal = 4.dp, vertical = 4.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Icon(
                imageVector = Icons.Default.SwapHoriz,
                contentDescription = strings.switchDeviceHint,
                tint = subTextColor,
                modifier = Modifier.size(18.dp)
            )
            Spacer(modifier = Modifier.width(6.dp))
            if (shouldBlink) {
                Box(
                    modifier = Modifier
                        .size(8.dp)
                        .scale(breathScale)
                        .clip(CircleShape)
                        .background(dotColor.copy(alpha = breathAlpha))
                )
            } else {
                Box(
                    modifier = Modifier
                        .size(8.dp)
                        .clip(CircleShape)
                        .background(dotColor)
                )
            }
            Spacer(modifier = Modifier.width(8.dp))
            Text(
                text = label,
                fontSize = 15.sp,
                fontWeight = FontWeight.Medium,
                color = textColor.copy(alpha = 0.85f),
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier.weight(1f, fill = false)
            )

            if (transportBadgeText != null) {
                Spacer(modifier = Modifier.width(6.dp))
                Text(
                    text = transportBadgeText,
                    fontSize = 11.sp,
                    fontWeight = FontWeight.SemiBold,
                    color = if (isRelayTransport) AppColors.accent else subTextColor,
                    softWrap = false,
                    modifier = Modifier
                        .clip(RoundedCornerShape(6.dp))
                        .background(chipBackgroundColor())
                        .padding(horizontal = 6.dp, vertical = 2.dp)
                )
            }
        }

        DropdownMenu(
            expanded = showHostMenu,
            onDismissRequest = { showHostMenu = false },
            modifier = Modifier.background(secondaryBackgroundColor())
        ) {
            pairedHosts.forEach { host ->
                val isSelected = host.id == activeHostId
                val capability = strings.capabilityLabel(host.hasLan, host.hasRelay)
                DropdownMenuItem(
                    text = {
                        Row(
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            Text(
                                text = host.displayName,
                                fontSize = 14.sp,
                                fontWeight = if (isSelected) FontWeight.SemiBold else FontWeight.Normal,
                                color = textColor,
                                maxLines = 1,
                                overflow = TextOverflow.Ellipsis,
                                modifier = Modifier.weight(1f, fill = false)
                            )
                            Text(
                                text = capability,
                                fontSize = 10.sp,
                                fontWeight = FontWeight.Medium,
                                color = if (host.hasRelay) AppColors.accent else subTextColor,
                                maxLines = 1,
                                softWrap = false,
                                modifier = Modifier
                                    .clip(RoundedCornerShape(6.dp))
                                    .background(chipBackgroundColor())
                                    .padding(horizontal = 6.dp, vertical = 2.dp)
                            )
                        }
                    },
                    trailingIcon = if (isSelected) {
                        {
                            Icon(
                                imageVector = Icons.Default.Check,
                                contentDescription = null,
                                tint = AppColors.accent,
                                modifier = Modifier.size(16.dp)
                            )
                        }
                    } else null,
                    onClick = {
                        showHostMenu = false
                        onSelectHost(host.id)
                    }
                )
            }
            if (pairedHosts.isNotEmpty()) {
                HorizontalDivider(color = borderClr)
            }
            DropdownMenuItem(
                text = {
                    Text(
                        text = strings.scanNewDevice,
                        fontSize = 14.sp,
                        color = AppColors.accent
                    )
                },
                leadingIcon = {
                    Icon(
                        imageVector = Icons.Default.QrCodeScanner,
                        contentDescription = null,
                        tint = AppColors.accent,
                        modifier = Modifier.size(18.dp)
                    )
                },
                onClick = {
                    showHostMenu = false
                    onScanNewDevice()
                }
            )
        }
    }
}
