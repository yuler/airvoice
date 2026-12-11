package cc.yuler.airvoice.ui.components

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Tune
import androidx.compose.material.icons.outlined.Delete
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import cc.yuler.airvoice.models.ShortcutKey
import cc.yuler.airvoice.models.ShortcutOS
import cc.yuler.airvoice.ui.i18n.LocalAppStrings
import cc.yuler.airvoice.ui.theme.borderColor
import cc.yuler.airvoice.ui.theme.primaryTextColor
import cc.yuler.airvoice.ui.theme.secondaryBackgroundColor

private val PillHeight = 40.dp
private val KeyHeight = 32.dp

/**
 * Bottom floating 3-pill toolbar above the soft keyboard:
 * [Left: Clear input] [Middle: Scrollable PC shortcuts] [Right: Edit shortcuts]
 */
@Composable
fun ShortcutBar(
    keys: List<ShortcutKey>,
    os: ShortcutOS,
    showShortcuts: Boolean,
    enabled: Boolean,
    canClear: Boolean,
    onClearClick: () -> Unit,
    onKeyTap: (ShortcutKey) -> Unit,
    onEditClick: () -> Unit,
    modifier: Modifier = Modifier
) {
    val strings = LocalAppStrings.current
    val surfaceBg = secondaryBackgroundColor()
    val borderClr = borderColor()
    val textClr = primaryTextColor()

    Row(
        modifier = modifier
            .fillMaxWidth()
            .padding(horizontal = 20.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(8.dp)
    ) {
        // Left pill: Clear input (container ready for future quick-phrase button)
        Row(
            modifier = Modifier
                .height(PillHeight)
                .clip(CircleShape)
                .background(surfaceBg)
                .border(1.dp, borderClr, CircleShape),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Box(
                modifier = Modifier
                    .size(PillHeight)
                    .clip(CircleShape)
                    .clickable(enabled = canClear, onClick = onClearClick)
                    .alpha(if (canClear) 1f else 0.30f),
                contentAlignment = Alignment.Center
            ) {
                Icon(
                    imageVector = Icons.Outlined.Delete,
                    contentDescription = strings.cdClearInput,
                    tint = textClr,
                    modifier = Modifier.size(18.dp)
                )
            }
        }

        if (showShortcuts) {
            // Middle pill: Unified capsule containing scrollable PC shortcuts
            Box(
                modifier = Modifier
                    .weight(1f)
                    .height(PillHeight)
                    .clip(CircleShape)
                    .background(surfaceBg)
                    .border(1.dp, borderClr, CircleShape),
                contentAlignment = Alignment.CenterStart
            ) {
                LazyRow(
                    modifier = Modifier
                        .fillMaxWidth()
                        .alpha(if (enabled) 1f else 0.30f),
                    horizontalArrangement = Arrangement.spacedBy(2.dp),
                    contentPadding = PaddingValues(horizontal = 6.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    items(keys, key = { it.id }) { shortcut ->
                        Box(
                            modifier = Modifier
                                .height(KeyHeight)
                                .defaultMinSize(minWidth = 36.dp)
                                .clip(CircleShape)
                                .clickable(enabled = enabled) {
                                    onKeyTap(shortcut)
                                }
                                .padding(horizontal = 10.dp),
                            contentAlignment = Alignment.Center
                        ) {
                            Text(
                                text = shortcut.displayLabel(os),
                                fontSize = 13.sp,
                                fontWeight = FontWeight.SemiBold,
                                fontFamily = FontFamily.Monospace,
                                color = textClr,
                                maxLines = 1
                            )
                        }
                    }
                }
            }

            // Right pill: Shortcut editor button
            Box(
                modifier = Modifier
                    .size(PillHeight)
                    .clip(CircleShape)
                    .background(surfaceBg)
                    .border(1.dp, borderClr, CircleShape)
                    .clickable(onClick = onEditClick),
                contentAlignment = Alignment.Center
            ) {
                Icon(
                    imageVector = Icons.Default.Tune,
                    contentDescription = strings.cdEditShortcuts,
                    tint = textClr,
                    modifier = Modifier.size(18.dp)
                )
            }
        } else {
            Spacer(modifier = Modifier.weight(1f))
        }
    }
}
