package cc.yuler.airvoice.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import cc.yuler.airvoice.models.KeyCategory
import cc.yuler.airvoice.models.ShortcutKey
import cc.yuler.airvoice.models.ShortcutKeyCatalog
import cc.yuler.airvoice.models.ShortcutModifier
import cc.yuler.airvoice.models.ShortcutOS
import cc.yuler.airvoice.ui.i18n.LocalAppStrings
import cc.yuler.airvoice.ui.theme.AppColors
import cc.yuler.airvoice.ui.theme.backgroundColor
import cc.yuler.airvoice.ui.theme.borderColor
import cc.yuler.airvoice.ui.theme.chipBackgroundColor
import cc.yuler.airvoice.ui.theme.placeholderTextColor
import cc.yuler.airvoice.ui.theme.primaryTextColor
import cc.yuler.airvoice.ui.theme.secondaryBackgroundColor
import cc.yuler.airvoice.ui.theme.secondaryTextColor

@OptIn(ExperimentalLayoutApi::class)
@Composable
internal fun ShortcutAddDialog(
    os: ShortcutOS,
    onDismiss: () -> Unit,
    onAdd: (ShortcutKey) -> Unit
) {
    val strings = LocalAppStrings.current
    var selectedModifiers by remember { mutableStateOf(setOf<ShortcutModifier>()) }
    var selectedCategory by remember { mutableStateOf(KeyCategory.CONTROL) }
    var selectedKey by remember { mutableStateOf("enter") }
    var customLabel by remember { mutableStateOf("") }

    val previewShortcut = remember(selectedKey, selectedModifiers, customLabel) {
        ShortcutKey(
            key = selectedKey,
            modifiers = ShortcutModifier.entries
                .filter { it in selectedModifiers }
                .map { it.wireValue },
            customLabel = customLabel.trim().takeIf { it.isNotEmpty() }
        )
    }

    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = secondaryBackgroundColor(),
        titleContentColor = primaryTextColor(),
        textContentColor = primaryTextColor(),
        title = {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = strings.shortcutAddCustom,
                    fontSize = 17.sp,
                    fontWeight = FontWeight.SemiBold
                )
                Box(
                    modifier = Modifier
                        .clip(RoundedCornerShape(10.dp))
                        .background(backgroundColor())
                        .border(1.dp, AppColors.accent, RoundedCornerShape(10.dp))
                        .padding(horizontal = 10.dp, vertical = 4.dp)
                ) {
                    Text(
                        text = previewShortcut.displayLabel(os),
                        fontSize = 13.sp,
                        fontWeight = FontWeight.SemiBold,
                        color = AppColors.accent
                    )
                }
            }
        },
        text = {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .heightIn(max = 420.dp)
                    .verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(14.dp)
            ) {
                // Modifiers
                Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    Text(
                        text = strings.shortcutModifiers,
                        fontSize = 12.sp,
                        fontWeight = FontWeight.Medium,
                        color = secondaryTextColor()
                    )
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(6.dp)
                    ) {
                        ShortcutModifier.entries.forEach { mod ->
                            val isSelected = mod in selectedModifiers
                            val shape = RoundedCornerShape(10.dp)
                            Box(
                                modifier = Modifier
                                    .weight(1f)
                                    .height(34.dp)
                                    .clip(shape)
                                    .background(if (isSelected) AppColors.accent else backgroundColor())
                                    .border(
                                        1.dp,
                                        if (isSelected) AppColors.accent else borderColor(),
                                        shape
                                    )
                                    .clickable {
                                        selectedModifiers = if (isSelected) {
                                            selectedModifiers - mod
                                        } else {
                                            selectedModifiers + mod
                                        }
                                    },
                                contentAlignment = Alignment.Center
                            ) {
                                Text(
                                    text = mod.displayLabel(os),
                                    fontSize = 13.sp,
                                    fontWeight = if (isSelected) FontWeight.SemiBold else FontWeight.Normal,
                                    color = if (isSelected) Color.White else primaryTextColor(),
                                    maxLines = 1
                                )
                            }
                        }
                    }
                }

                // Primary Key Category & Key Grid
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(
                        text = strings.shortcutPrimaryKey,
                        fontSize = 12.sp,
                        fontWeight = FontWeight.Medium,
                        color = secondaryTextColor()
                    )
                    val categories = listOf(
                        KeyCategory.CONTROL to strings.shortcutCategoryControl,
                        KeyCategory.LETTERS to strings.shortcutCategoryLetters,
                        KeyCategory.DIGITS to strings.shortcutCategoryDigits,
                        KeyCategory.FUNCTION to strings.shortcutCategoryFunction,
                        KeyCategory.SYMBOLS to strings.shortcutCategorySymbols
                    )
                    FlowRow(
                        horizontalArrangement = Arrangement.spacedBy(6.dp),
                        verticalArrangement = Arrangement.spacedBy(6.dp)
                    ) {
                        categories.forEach { (cat, label) ->
                            val isSelected = cat == selectedCategory
                            val shape = RoundedCornerShape(8.dp)
                            Box(
                                modifier = Modifier
                                    .clip(shape)
                                    .background(if (isSelected) AppColors.accent else chipBackgroundColor())
                                    .clickable { selectedCategory = cat }
                                    .padding(horizontal = 10.dp, vertical = 5.dp)
                            ) {
                                Text(
                                    text = label,
                                    fontSize = 12.sp,
                                    fontWeight = if (isSelected) FontWeight.SemiBold else FontWeight.Normal,
                                    color = if (isSelected) Color.White else primaryTextColor()
                                )
                            }
                        }
                    }

                    FlowRow(
                        horizontalArrangement = Arrangement.spacedBy(6.dp),
                        verticalArrangement = Arrangement.spacedBy(6.dp)
                    ) {
                        ShortcutKeyCatalog.keysForCategory(selectedCategory).forEach { spec ->
                            val isSelected = spec.wireValue == selectedKey
                            val shape = RoundedCornerShape(8.dp)
                            Box(
                                modifier = Modifier
                                    .height(32.dp)
                                    .clip(shape)
                                    .background(if (isSelected) AppColors.accent else backgroundColor())
                                    .border(
                                        1.dp,
                                        if (isSelected) AppColors.accent else borderColor(),
                                        shape
                                    )
                                    .clickable { selectedKey = spec.wireValue }
                                    .padding(horizontal = 10.dp),
                                contentAlignment = Alignment.Center
                            ) {
                                Text(
                                    text = spec.label,
                                    fontSize = 12.sp,
                                    fontWeight = if (isSelected) FontWeight.SemiBold else FontWeight.Medium,
                                    color = if (isSelected) Color.White else primaryTextColor()
                                )
                            }
                        }
                    }
                }

                // Optional custom label
                Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    Text(
                        text = strings.shortcutCustomLabel,
                        fontSize = 12.sp,
                        fontWeight = FontWeight.Medium,
                        color = secondaryTextColor()
                    )
                    OutlinedTextField(
                        value = customLabel,
                        onValueChange = { if (it.length <= 24) customLabel = it },
                        singleLine = true,
                        placeholder = {
                            Text(
                                text = strings.shortcutCustomLabelPlaceholder,
                                fontSize = 13.sp,
                                color = placeholderTextColor()
                            )
                        },
                        shape = RoundedCornerShape(12.dp),
                        colors = OutlinedTextFieldDefaults.colors(
                            focusedBorderColor = AppColors.accent,
                            unfocusedBorderColor = borderColor(),
                            focusedTextColor = primaryTextColor(),
                            unfocusedTextColor = primaryTextColor(),
                            focusedContainerColor = backgroundColor(),
                            unfocusedContainerColor = backgroundColor()
                        ),
                        modifier = Modifier.fillMaxWidth()
                    )
                }
            }
        },
        confirmButton = {
            TextButton(
                onClick = {
                    onAdd(
                        ShortcutKey(
                            key = selectedKey,
                            modifiers = ShortcutModifier.entries
                                .filter { it in selectedModifiers }
                                .map { it.wireValue },
                            customLabel = customLabel.trim().takeIf { it.isNotEmpty() }
                        )
                    )
                }
            ) {
                Text(
                    text = strings.shortcutAdd,
                    fontWeight = FontWeight.SemiBold,
                    color = AppColors.accent
                )
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) {
                Text(strings.cancel, color = secondaryTextColor())
            }
        }
    )
}
