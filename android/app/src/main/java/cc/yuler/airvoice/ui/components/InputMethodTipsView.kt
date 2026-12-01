package cc.yuler.airvoice.ui.components

import android.content.Intent
import android.net.Uri
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Info
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import cc.yuler.airvoice.ui.i18n.LocalAppStrings
import cc.yuler.airvoice.ui.theme.AppColors
import cc.yuler.airvoice.ui.theme.LocalIsDarkTheme
import cc.yuler.airvoice.ui.theme.primaryTextColor
import cc.yuler.airvoice.ui.theme.secondaryTextColor
import cc.yuler.airvoice.ui.theme.tipsBackgroundColor

@Composable
fun InputMethodTipsView() {
    val strings = LocalAppStrings.current
    val tipsBg = tipsBackgroundColor()
    val textColor = primaryTextColor()
    val subTextColor = secondaryTextColor()

    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(12.dp))
            .background(tipsBg)
            .padding(14.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp)
    ) {
        Row(
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            Icon(
                imageVector = Icons.Default.Info,
                contentDescription = null,
                modifier = Modifier.size(16.dp),
                tint = textColor
            )
            Text(
                strings.tipsTitle,
                fontSize = 12.sp,
                fontWeight = FontWeight.SemiBold,
                color = textColor
            )
        }

        Text(
            strings.tipsBody,
            fontSize = 12.sp,
            color = subTextColor
        )

        if (strings.isChinese) {
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                AppMarketLinkButton(strings.doubaoIme, "https://www.doubao.com/")
                AppMarketLinkButton(strings.wetypeIme, "https://z.weixin.qq.com/")
            }
        }

        Text(
            strings.tipsInstallHint,
            fontSize = 10.sp,
            color = subTextColor
        )
    }
}

@Composable
fun AppMarketLinkButton(title: String, url: String) {
    val context = LocalContext.current
    val accent = AppColors.accent
    val isDark = LocalIsDarkTheme.current
    val btnBg = accent.copy(alpha = if (isDark) 0.15f else 0.10f)

    TextButton(
        onClick = {
            val intent = Intent(Intent.ACTION_VIEW, Uri.parse(url))
            context.startActivity(intent)
        },
        contentPadding = PaddingValues(horizontal = 10.dp, vertical = 6.dp),
        colors = ButtonDefaults.textButtonColors(
            containerColor = btnBg
        ),
        modifier = Modifier.height(28.dp),
        shape = RoundedCornerShape(8.dp)
    ) {
        Text(
            text = "↗ $title",
            fontSize = 12.sp,
            fontWeight = FontWeight.Medium,
            color = accent
        )
    }
}
