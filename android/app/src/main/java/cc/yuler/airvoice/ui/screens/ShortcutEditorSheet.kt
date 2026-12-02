package cc.yuler.airvoice.ui.screens

// Custom shortcut creation dialog lives in ShortcutAddDialog.kt.

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.KeyboardArrowDown
import androidx.compose.material.icons.filled.KeyboardArrowUp
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.BottomSheetDefaults
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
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
import cc.yuler.airvoice.models.ShortcutKey
import cc.yuler.airvoice.models.ShortcutOS
import cc.yuler.airvoice.models.ShortcutPresets
import cc.yuler.airvoice.ui.i18n.LocalAppStrings
import cc.yuler.airvoice.ui.theme.AppColors
import cc.yuler.airvoice.ui.theme.backgroundColor
import cc.yuler.airvoice.ui.theme.borderColor
import cc.yuler.airvoice.ui.theme.primaryTextColor
import cc.yuler.airvoice.ui.theme.secondaryBackgroundColor
import cc.yuler.airvoice.ui.theme.secondaryTextColor
import cc.yuler.airvoice.ui.viewmodel.AirvoiceViewModel

@OptIn(ExperimentalMaterial3Api::class, ExperimentalLayoutApi::class)
@Composable
fun ShortcutEditorSheet(
    viewModel: AirvoiceViewModel,
    initialOS: ShortcutOS,
    onDismiss: () -> Unit
) {
    val strings = LocalAppStrings.current
    val allShortcuts by viewModel.shortcutStore.shortcuts.collectAsState()
    var selectedOS by remember(initialOS) { mutableStateOf(initialOS) }
    var showAddDialog by remember { mutableStateOf(false) }
    var showResetConfirm by remember { mutableStateOf(false) }

    val currentKeys = allShortcuts[selectedOS] ?: ShortcutPresets.defaultsFor(selectedOS)
    val recommendedKeys = remember(selectedOS, currentKeys) {
        ShortcutPresets.recommendedFor(selectedOS).filter { rec ->
            currentKeys.none { it.sameComboAs(rec) }
        }
    }

    val sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true)

    ModalBottomSheet(
        onDismissRequest = onDismiss,
        sheetState = sheetState,
        containerColor = backgroundColor(),
        contentColor = primaryTextColor(),
        dragHandle = {
            BottomSheetDefaults.DragHandle(color = borderColor())
        }
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .navigationBarsPadding()
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 20.dp)
                .padding(bottom = 28.dp),
            verticalArrangement = Arrangement.spacedBy(20.dp)
        ) {
            // Header
            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.SpaceBetween
            ) {
                Text(
                    text = strings.shortcutEditorTitle,
                    fontSize = 20.sp,
                    fontWeight = FontWeight.SemiBold,
                    color = primaryTextColor()
                )
                TextButton(
                    onClick = onDismiss,
                    contentPadding = PaddingValues(horizontal = 8.dp, vertical = 4.dp)
                ) {
                    Text(
                        text = strings.done,
                        fontSize = 15.sp,
                        fontWeight = FontWeight.Medium,
                        color = AppColors.accent
                    )
                }
            }

            // OS Segmented Tabs
            SegmentedSelector(
                options = listOf(
                    ShortcutOS.MACOS to ShortcutOS.MACOS.displayName,
                    ShortcutOS.LINUX to ShortcutOS.LINUX.displayName,
                    ShortcutOS.WINDOWS to ShortcutOS.WINDOWS.displayName
                ),
                selected = selectedOS,
                onSelect = { selectedOS = it }
            )

            // Current Keys List
            SettingsSection(title = strings.shortcutCurrentKeys) {
                if (currentKeys.isEmpty()) {
                    Text(
                        text = strings.shortcutEmptyList,
                        fontSize = 13.sp,
                        color = secondaryTextColor(),
                        modifier = Modifier.padding(horizontal = 14.dp, vertical = 16.dp)
                    )
                } else {
                    currentKeys.forEachIndexed { index, shortcut ->
                        if (index > 0) {
                            SettingsDivider()
                        }
                        ShortcutItemRow(
                            shortcut = shortcut,
                            os = selectedOS,
                            canMoveUp = index > 0,
                            canMoveDown = index < currentKeys.lastIndex,
                            onMoveUp = { viewModel.shortcutStore.moveUp(selectedOS, index) },
                            onMoveDown = { viewModel.shortcutStore.moveDown(selectedOS, index) },
                            onDelete = { viewModel.shortcutStore.remove(selectedOS, shortcut.id) }
                        )
                    }
                }
            }

            // Recommended Section
            if (recommendedKeys.isNotEmpty()) {
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(
                        text = strings.shortcutRecommended,
                        fontSize = 12.sp,
                        fontWeight = FontWeight.Medium,
                        color = secondaryTextColor(),
                        modifier = Modifier.padding(horizontal = 4.dp)
                    )
                    FlowRow(
                        horizontalArrangement = Arrangement.spacedBy(8.dp),
                        verticalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        recommendedKeys.forEach { rec ->
                            val chipShape = RoundedCornerShape(12.dp)
                            Row(
                                modifier = Modifier
                                    .height(34.dp)
                                    .clip(chipShape)
                                    .background(secondaryBackgroundColor())
                                    .border(1.dp, borderColor(), chipShape)
                                    .clickable {
                                        viewModel.shortcutStore.add(
                                            selectedOS,
                                            ShortcutKey(
                                                key = rec.key,
                                                modifiers = rec.modifiers,
                                                customLabel = rec.customLabel
                                            )
                                        )
                                    }
                                    .padding(horizontal = 10.dp),
                                verticalAlignment = Alignment.CenterVertically,
                                horizontalArrangement = Arrangement.spacedBy(4.dp)
                            ) {
                                Icon(
                                    imageVector = Icons.Default.Add,
                                    contentDescription = null,
                                    tint = AppColors.accent,
                                    modifier = Modifier.size(14.dp)
                                )
                                Text(
                                    text = rec.displayLabel(selectedOS),
                                    fontSize = 13.sp,
                                    fontWeight = FontWeight.Medium,
                                    color = primaryTextColor()
                                )
                            }
                        }
                    }
                }
            }

            // Actions: Add Custom & Reset to Defaults
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Box(
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(44.dp)
                        .clip(RoundedCornerShape(22.dp))
                        .background(AppColors.accent)
                        .clickable { showAddDialog = true },
                    contentAlignment = Alignment.Center
                ) {
                    Row(
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(6.dp)
                    ) {
                        Icon(
                            imageVector = Icons.Default.Add,
                            contentDescription = null,
                            tint = Color.White,
                            modifier = Modifier.size(18.dp)
                        )
                        Text(
                            text = strings.shortcutAddCustom,
                            fontSize = 14.sp,
                            fontWeight = FontWeight.SemiBold,
                            color = Color.White
                        )
                    }
                }

                Box(
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(44.dp)
                        .clip(RoundedCornerShape(22.dp))
                        .border(1.dp, borderColor(), RoundedCornerShape(22.dp))
                        .clickable { showResetConfirm = true },
                    contentAlignment = Alignment.Center
                ) {
                    Text(
                        text = strings.shortcutResetDefaults,
                        fontSize = 14.sp,
                        fontWeight = FontWeight.Medium,
                        color = primaryTextColor()
                    )
                }
            }
        }
    }

    if (showAddDialog) {
        ShortcutAddDialog(
            os = selectedOS,
            onDismiss = { showAddDialog = false },
            onAdd = { newKey ->
                viewModel.shortcutStore.add(selectedOS, newKey)
                showAddDialog = false
            }
        )
    }

    if (showResetConfirm) {
        AlertDialog(
            onDismissRequest = { showResetConfirm = false },
            containerColor = secondaryBackgroundColor(),
            titleContentColor = primaryTextColor(),
            textContentColor = secondaryTextColor(),
            title = { Text(strings.shortcutResetConfirmTitle) },
            text = { Text(strings.shortcutResetConfirmBody(selectedOS.displayName)) },
            confirmButton = {
                TextButton(
                    onClick = {
                        showResetConfirm = false
                        viewModel.shortcutStore.reset(selectedOS)
                        viewModel.showToast(strings.toastShortcutReset, isError = false)
                    }
                ) {
                    Text(strings.shortcutResetConfirmAction, color = AppColors.accent)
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
private fun ShortcutItemRow(
    shortcut: ShortcutKey,
    os: ShortcutOS,
    canMoveUp: Boolean,
    canMoveDown: Boolean,
    onMoveUp: () -> Unit,
    onMoveDown: () -> Unit,
    onDelete: () -> Unit
) {
    val label = shortcut.displayLabel(os)
    val canonicalCombo = ShortcutKey.formatComboLabel(shortcut.key, shortcut.modifiers, os)
    val showSubtitle = !shortcut.customLabel.isNullOrBlank() && label != canonicalCombo

    Row(
        modifier = Modifier
            .fillMaxWidth()
            .padding(start = 14.dp, end = 6.dp, top = 6.dp, bottom = 6.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Box(
            modifier = Modifier
                .clip(RoundedCornerShape(8.dp))
                .background(backgroundColor())
                .border(1.dp, borderColor(), RoundedCornerShape(8.dp))
                .padding(horizontal = 10.dp, vertical = 5.dp)
        ) {
            Text(
                text = label,
                fontSize = 13.sp,
                fontWeight = FontWeight.Medium,
                color = primaryTextColor()
            )
        }

        if (showSubtitle) {
            Spacer(modifier = Modifier.width(8.dp))
            Text(
                text = canonicalCombo,
                fontSize = 12.sp,
                color = secondaryTextColor()
            )
        }

        Spacer(modifier = Modifier.weight(1f))

        IconButton(
            onClick = onMoveUp,
            enabled = canMoveUp,
            modifier = Modifier.size(34.dp)
        ) {
            Icon(
                imageVector = Icons.Default.KeyboardArrowUp,
                contentDescription = null,
                tint = if (canMoveUp) primaryTextColor() else secondaryTextColor().copy(alpha = 0.30f),
                modifier = Modifier.size(20.dp)
            )
        }

        IconButton(
            onClick = onMoveDown,
            enabled = canMoveDown,
            modifier = Modifier.size(34.dp)
        ) {
            Icon(
                imageVector = Icons.Default.KeyboardArrowDown,
                contentDescription = null,
                tint = if (canMoveDown) primaryTextColor() else secondaryTextColor().copy(alpha = 0.30f),
                modifier = Modifier.size(20.dp)
            )
        }

        IconButton(
            onClick = onDelete,
            modifier = Modifier.size(34.dp)
        ) {
            Icon(
                imageVector = Icons.Default.Close,
                contentDescription = null,
                tint = AppColors.statusBarError,
                modifier = Modifier.size(18.dp)
            )
        }
    }
}
