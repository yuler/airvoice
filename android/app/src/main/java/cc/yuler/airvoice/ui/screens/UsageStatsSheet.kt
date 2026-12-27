package cc.yuler.airvoice.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import cc.yuler.airvoice.services.UsageStatsSummary
import cc.yuler.airvoice.ui.components.IosStyleBottomSheet
import cc.yuler.airvoice.ui.i18n.LocalAppStrings
import cc.yuler.airvoice.ui.theme.*
import cc.yuler.airvoice.ui.viewmodel.AirvoiceViewModel
import java.util.Locale
import kotlinx.coroutines.delay

@Composable
fun UsageStatsSheet(
    viewModel: AirvoiceViewModel,
    onDismiss: () -> Unit
) {
    val strings = LocalAppStrings.current
    val buckets by viewModel.usageStatsStore.buckets.collectAsState()
    val summary = remember(buckets) { viewModel.usageStatsStore.summary() }

    var selectedRange by remember { mutableIntStateOf(0) } // 0 = 7d, 1 = 30d
    var showResetConfirm by remember { mutableStateOf(false) }
    var sheetToastMessage by remember { mutableStateOf<String?>(null) }
    var sheetToastToken by remember { mutableIntStateOf(0) }

    LaunchedEffect(sheetToastToken) {
        if (sheetToastMessage != null) {
            delay(2000)
            sheetToastMessage = null
        }
    }

    IosStyleBottomSheet(
        title = strings.statsTitle,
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
        // 1. Summary metric cards
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            StatsMetricCard(
                value = formatCompactCount(summary.totalCount),
                label = strings.statsTotalCount,
                modifier = Modifier.weight(1f)
            )
            StatsMetricCard(
                value = formatCompactCount(summary.totalChars),
                label = strings.statsTotalChars,
                modifier = Modifier.weight(1f)
            )
            StatsMetricCard(
                value = "${summary.currentStreak}${strings.statsDaysUnit}",
                label = strings.statsStreak,
                modifier = Modifier.weight(1f)
            )
        }

        // 2. Daily trend chart
        StatsTrendCard(
            summary = summary,
            selectedRange = selectedRange,
            onSelectRange = { selectedRange = it }
        )

        // 3. 24-hour active hours distribution
        StatsHourlyCard(summary = summary)

        // 4. Target devices breakdown
        StatsHostsCard(summary = summary)

        // 5. Reset button
        if (summary.totalCount > 0) {
            Box(
                modifier = Modifier
                    .fillMaxWidth()
                    .clip(RoundedCornerShape(12.dp))
                    .background(secondaryBackgroundColor())
                    .border(1.dp, borderColor(), RoundedCornerShape(12.dp))
            ) {
                SettingsActionRow(
                    label = strings.statsResetButton,
                    textColor = AppColors.statusBarError,
                    enabled = true,
                    onClick = { showResetConfirm = true }
                )
            }
        }
    }

    if (showResetConfirm) {
        AlertDialog(
            onDismissRequest = { showResetConfirm = false },
            containerColor = secondaryBackgroundColor(),
            titleContentColor = primaryTextColor(),
            textContentColor = secondaryTextColor(),
            title = { Text(strings.statsResetConfirmTitle) },
            text = { Text(strings.statsResetConfirmBody) },
            confirmButton = {
                TextButton(
                    onClick = {
                        showResetConfirm = false
                        viewModel.usageStatsStore.reset()
                        sheetToastMessage = strings.toastStatsReset
                        sheetToastToken += 1
                    }
                ) {
                    Text(strings.statsResetConfirmAction, color = AppColors.statusBarError)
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

@Composable
private fun StatsMetricCard(
    value: String,
    label: String,
    modifier: Modifier = Modifier
) {
    Column(
        modifier = modifier
            .clip(RoundedCornerShape(12.dp))
            .background(secondaryBackgroundColor())
            .border(1.dp, borderColor(), RoundedCornerShape(12.dp))
            .padding(horizontal = 12.dp, vertical = 12.dp),
        verticalArrangement = Arrangement.spacedBy(4.dp)
    ) {
        Text(
            text = value,
            fontSize = 19.sp,
            fontWeight = FontWeight.SemiBold,
            color = primaryTextColor(),
            maxLines = 1,
            overflow = TextOverflow.Ellipsis
        )
        Text(
            text = label,
            fontSize = 11.sp,
            color = secondaryTextColor(),
            maxLines = 1,
            overflow = TextOverflow.Ellipsis
        )
    }
}

@Composable
private fun StatsTrendCard(
    summary: UsageStatsSummary,
    selectedRange: Int,
    onSelectRange: (Int) -> Unit
) {
    val strings = LocalAppStrings.current
    val series = if (selectedRange == 0) summary.daily7 else summary.daily30
    val maxVal = (series.maxOfOrNull { it.count } ?: 0).coerceAtLeast(1)

    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(12.dp))
            .background(secondaryBackgroundColor())
            .border(1.dp, borderColor(), RoundedCornerShape(12.dp))
            .padding(14.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp)
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween
        ) {
            Text(
                text = strings.statsTrend,
                fontSize = 14.sp,
                fontWeight = FontWeight.SemiBold,
                color = primaryTextColor()
            )
            Box(modifier = Modifier.width(148.dp)) {
                SegmentedSelector(
                    options = listOf(
                        0 to strings.statsRange7D,
                        1 to strings.statsRange30D
                    ),
                    selected = selectedRange,
                    onSelect = onSelectRange
                )
            }
        }

        Row(
            modifier = Modifier
                .fillMaxWidth()
                .height(88.dp),
            verticalAlignment = Alignment.Bottom,
            horizontalArrangement = Arrangement.spacedBy(if (selectedRange == 0) 8.dp else 3.dp)
        ) {
            series.forEach { point ->
                val heightDp = if (point.count > 0) {
                    (point.count.toFloat() / maxVal.toFloat() * 84f).coerceAtLeast(8f).dp
                } else {
                    3.dp
                }
                Box(
                    modifier = Modifier
                        .weight(1f)
                        .height(heightDp)
                        .clip(RoundedCornerShape(3.dp))
                        .background(if (point.count > 0) AppColors.accent else borderColor())
                )
            }
        }

        if (series.isNotEmpty()) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween
            ) {
                Text(
                    text = shortDateLabel(series.first().date),
                    fontSize = 11.sp,
                    fontFamily = FontFamily.Monospace,
                    color = secondaryTextColor()
                )
                Text(
                    text = shortDateLabel(series.last().date),
                    fontSize = 11.sp,
                    fontFamily = FontFamily.Monospace,
                    color = secondaryTextColor()
                )
            }
        }
    }
}

@Composable
private fun StatsHourlyCard(summary: UsageStatsSummary) {
    val strings = LocalAppStrings.current
    val maxHour = (summary.hourly.maxOrNull() ?: 0).coerceAtLeast(1)

    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(12.dp))
            .background(secondaryBackgroundColor())
            .border(1.dp, borderColor(), RoundedCornerShape(12.dp))
            .padding(14.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp)
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween
        ) {
            Text(
                text = strings.statsActiveHours,
                fontSize = 14.sp,
                fontWeight = FontWeight.SemiBold,
                color = primaryTextColor()
            )
            summary.peakHour?.let { peak ->
                Text(
                    text = strings.statsPeakHour(peak),
                    fontSize = 12.sp,
                    fontFamily = FontFamily.Monospace,
                    color = AppColors.accent
                )
            }
        }

        Row(
            modifier = Modifier
                .fillMaxWidth()
                .height(50.dp),
            verticalAlignment = Alignment.Bottom,
            horizontalArrangement = Arrangement.spacedBy(2.dp)
        ) {
            for (h in 0..23) {
                val count = summary.hourly[h]
                val heightDp = if (count > 0) {
                    (count.toFloat() / maxHour.toFloat() * 46f).coerceAtLeast(5f).dp
                } else {
                    2.dp
                }
                val barColor = when {
                    count <= 0 -> borderColor()
                    h == summary.peakHour -> AppColors.accent
                    else -> secondaryTextColor().copy(alpha = 0.6f)
                }
                Box(
                    modifier = Modifier
                        .weight(1f)
                        .height(heightDp)
                        .clip(RoundedCornerShape(2.dp))
                        .background(barColor)
                )
            }
        }

        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween
        ) {
            listOf("00", "06", "12", "18", "23").forEach { label ->
                Text(
                    text = label,
                    fontSize = 10.sp,
                    fontFamily = FontFamily.Monospace,
                    color = secondaryTextColor()
                )
            }
        }
    }
}

@Composable
private fun StatsHostsCard(summary: UsageStatsSummary) {
    val strings = LocalAppStrings.current

    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(12.dp))
            .background(secondaryBackgroundColor())
            .border(1.dp, borderColor(), RoundedCornerShape(12.dp))
            .padding(14.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp)
    ) {
        Text(
            text = strings.statsDevices,
            fontSize = 14.sp,
            fontWeight = FontWeight.SemiBold,
            color = primaryTextColor()
        )
        if (summary.hosts.isEmpty()) {
            Text(
                text = strings.statsEmpty,
                fontSize = 12.sp,
                color = secondaryTextColor()
            )
        } else {
            val maxHost = (summary.hosts.firstOrNull()?.count ?: 1).coerceAtLeast(1)
            summary.hosts.forEach { item ->
                val pct = if (summary.totalCount > 0) (item.count * 100 / summary.totalCount) else 0
                val fraction = (item.count.toFloat() / maxHost.toFloat()).coerceIn(0.04f, 1f)
                Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.SpaceBetween
                    ) {
                        Text(
                            text = item.host,
                            fontSize = 13.sp,
                            color = primaryTextColor(),
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                            modifier = Modifier.weight(1f)
                        )
                        Spacer(modifier = Modifier.width(8.dp))
                        Text(
                            text = "${item.count} ($pct%)",
                            fontSize = 12.sp,
                            fontFamily = FontFamily.Monospace,
                            color = secondaryTextColor()
                        )
                    }
                    Box(
                        modifier = Modifier
                            .fillMaxWidth()
                            .height(6.dp)
                            .clip(CircleShape)
                            .background(borderColor())
                    ) {
                        Box(
                            modifier = Modifier
                                .fillMaxWidth(fraction)
                                .fillMaxHeight()
                                .clip(CircleShape)
                                .background(AppColors.accent)
                        )
                    }
                }
            }
        }
    }
}

private fun shortDateLabel(date: String): String =
    if (date.length >= 10) date.substring(5, 10) else date

private fun formatCompactCount(n: Int): String = when {
    n >= 1_000_000 -> String.format(Locale.US, "%.1fM", n / 1_000_000.0)
    n >= 10_000 -> String.format(Locale.US, "%.1fK", n / 1_000.0)
    else -> n.toString()
}
