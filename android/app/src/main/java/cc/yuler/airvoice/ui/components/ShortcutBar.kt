package cc.yuler.airvoice.ui.components

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Tune
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import cc.yuler.airvoice.models.ShortcutKey
import cc.yuler.airvoice.models.ShortcutOS
import cc.yuler.airvoice.ui.i18n.LocalAppStrings
import cc.yuler.airvoice.ui.theme.borderColor
import cc.yuler.airvoice.ui.theme.primaryTextColor
import cc.yuler.airvoice.ui.theme.secondaryBackgroundColor

private val ChipShape = RoundedCornerShape(12.dp)

@Composable
fun ShortcutBar(
    keys: List<ShortcutKey>,
    os: ShortcutOS,
    enabled: Boolean,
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
        LazyRow(
            modifier = Modifier
                .weight(1f)
                .alpha(if (enabled) 1f else 0.30f),
            horizontalArrangement = Arrangement.spacedBy(8.dp),
            contentPadding = PaddingValues(end = 2.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            items(keys, key = { it.id }) { shortcut ->
                Box(
                    modifier = Modifier
                        .height(34.dp)
                        .clip(ChipShape)
                        .background(surfaceBg)
                        .border(1.dp, borderClr, ChipShape)
                        .clickable(enabled = enabled) {
                            onKeyTap(shortcut)
                        }
                        .padding(horizontal = 12.dp),
                    contentAlignment = Alignment.Center
                ) {
                    Text(
                        text = shortcut.displayLabel(os),
                        fontSize = 13.sp,
                        fontWeight = FontWeight.Medium,
                        color = textClr,
                        maxLines = 1
                    )
                }
            }
        }

        Box(
            modifier = Modifier
                .size(34.dp)
                .clip(ChipShape)
                .background(surfaceBg)
                .border(1.dp, borderClr, ChipShape)
                .clickable(onClick = onEditClick),
            contentAlignment = Alignment.Center
        ) {
            Icon(
                imageVector = Icons.Default.Tune,
                contentDescription = strings.cdEditShortcuts,
                tint = textClr,
                modifier = Modifier.size(16.dp)
            )
        }
    }
}
