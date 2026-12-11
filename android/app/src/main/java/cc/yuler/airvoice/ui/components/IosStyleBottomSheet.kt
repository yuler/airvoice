package cc.yuler.airvoice.ui.components

import androidx.activity.compose.BackHandler
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectVerticalDragGestures
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.input.nestedscroll.NestedScrollConnection
import androidx.compose.ui.input.nestedscroll.NestedScrollSource
import androidx.compose.ui.input.nestedscroll.nestedScroll
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Velocity
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import cc.yuler.airvoice.ui.theme.AppColors
import cc.yuler.airvoice.ui.theme.backgroundColor
import cc.yuler.airvoice.ui.theme.borderColor
import cc.yuler.airvoice.ui.theme.isDarkTheme
import cc.yuler.airvoice.ui.theme.primaryTextColor
import kotlinx.coroutines.launch

/**
 * Full-bleed iOS-style card bottom sheet rendered inside the Activity's edge-to-edge window.
 *
 * Avoids Material3 1.2 ModalBottomSheet's Popup scrim gap over the status bar and eliminates
 * Dialog/Popup window focus handoff delays when dismissing back to HomeScreen.
 */
@Composable
fun IosStyleBottomSheet(
    title: String,
    doneLabel: String,
    onDismiss: () -> Unit,
    actionAtStart: Boolean = false,
    fullBleedBody: Boolean = false,
    backHandlerEnabled: Boolean = true,
    overlay: @Composable BoxScope.() -> Unit = {},
    content: @Composable ColumnScope.() -> Unit
) {
    val scope = rememberCoroutineScope()
    val density = LocalDensity.current
    val scrollState = rememberScrollState()

    val dismissThresholdPx = with(density) { 120.dp.toPx() }
    val velocityThresholdPx = with(density) { 900.dp.toPx() }

    // 1f = fully offscreen at bottom, 0f = fully presented.
    val revealProgress = remember { Animatable(1f) }
    var sheetHeightPx by remember { mutableFloatStateOf(0f) }
    var dragOffsetPx by remember { mutableFloatStateOf(0f) }
    var isDismissing by remember { mutableStateOf(false) }

    LaunchedEffect(Unit) {
        revealProgress.animateTo(
            targetValue = 0f,
            animationSpec = tween(durationMillis = 260, easing = FastOutSlowInEasing)
        )
    }

    fun dismissWithAnimation() {
        if (isDismissing) return
        isDismissing = true
        scope.launch {
            val startFraction = if (sheetHeightPx > 0f) {
                ((revealProgress.value * sheetHeightPx + dragOffsetPx) / sheetHeightPx).coerceIn(0f, 1f)
            } else {
                revealProgress.value
            }
            dragOffsetPx = 0f
            revealProgress.snapTo(startFraction)
            revealProgress.animateTo(
                targetValue = 1f,
                animationSpec = tween(durationMillis = 200, easing = FastOutSlowInEasing)
            )
            onDismiss()
        }
    }

    fun settleDrag(velocityY: Float = 0f) {
        if (isDismissing) return
        if (dragOffsetPx > dismissThresholdPx || velocityY > velocityThresholdPx) {
            dismissWithAnimation()
        } else if (dragOffsetPx > 0f) {
            val currentOffset = dragOffsetPx
            scope.launch {
                val anim = Animatable(currentOffset)
                anim.animateTo(
                    targetValue = 0f,
                    animationSpec = tween(durationMillis = 180, easing = FastOutSlowInEasing)
                ) {
                    dragOffsetPx = value
                }
            }
        }
    }

    BackHandler(enabled = backHandlerEnabled && !isDismissing) {
        dismissWithAnimation()
    }

    val nestedScrollConnection = remember(scrollState) {
        object : NestedScrollConnection {
            override fun onPreScroll(available: Offset, source: NestedScrollSource): Offset {
                if (source == NestedScrollSource.Drag && dragOffsetPx > 0f && available.y < 0f) {
                    val consumed = available.y.coerceAtLeast(-dragOffsetPx)
                    dragOffsetPx = (dragOffsetPx + consumed).coerceAtLeast(0f)
                    return Offset(0f, consumed)
                }
                return Offset.Zero
            }

            override fun onPostScroll(
                consumed: Offset,
                available: Offset,
                source: NestedScrollSource
            ): Offset {
                if (source == NestedScrollSource.Drag && scrollState.value == 0 && available.y > 0f) {
                    dragOffsetPx += available.y
                    return Offset(0f, available.y)
                }
                return Offset.Zero
            }

            override suspend fun onPreFling(available: Velocity): Velocity {
                if (dragOffsetPx > 0f) {
                    settleDrag(available.y)
                    return available
                }
                return Velocity.Zero
            }

            override suspend fun onPostFling(consumed: Velocity, available: Velocity): Velocity {
                if (dragOffsetPx > 0f) {
                    settleDrag(available.y)
                }
                return Velocity.Zero
            }
        }
    }

    val totalOffsetPx = if (sheetHeightPx > 0f) {
        (revealProgress.value * sheetHeightPx + dragOffsetPx).coerceAtLeast(0f)
    } else {
        dragOffsetPx
    }
    val openFraction = if (sheetHeightPx > 0f) {
        (1f - totalOffsetPx / sheetHeightPx).coerceIn(0f, 1f)
    } else {
        (1f - revealProgress.value).coerceIn(0f, 1f)
    }
    val scrimAlpha = 0.52f * openFraction
    val sheetShape = RoundedCornerShape(topStart = 20.dp, topEnd = 20.dp)
    val darkTheme = isDarkTheme()
    val sheetBg = backgroundColor()
    val dividerClr = borderColor()

    Box(modifier = Modifier.fillMaxSize()) {
        // Edge-to-edge dark scrim covering the entire screen including the status bar.
        Box(
            modifier = Modifier
                .fillMaxSize()
                .background(Color.Black.copy(alpha = scrimAlpha))
                .clickable(
                    interactionSource = remember { MutableInteractionSource() },
                    indication = null,
                    onClick = { dismissWithAnimation() }
                )
        )

        // iOS-style card container sitting ~14dp below the status bar.
        Box(
            modifier = Modifier
                .fillMaxSize()
                .statusBarsPadding()
                .padding(top = 14.dp)
                .onSizeChanged { size ->
                    sheetHeightPx = size.height.toFloat()
                }
                .graphicsLayer {
                    translationY = if (sheetHeightPx > 0f) {
                        totalOffsetPx
                    } else {
                        // Avoid a 1-frame flash before initial measurement completes.
                        revealProgress.value * 2000f
                    }
                }
        ) {
            Column(
                modifier = Modifier
                    .fillMaxSize()
                    .clip(sheetShape)
                    .background(sheetBg)
                    .then(
                        if (darkTheme) {
                            Modifier.border(1.dp, dividerClr.copy(alpha = 0.65f), sheetShape)
                        } else {
                            Modifier
                        }
                    )
                    .clickable(
                        interactionSource = remember { MutableInteractionSource() },
                        indication = null,
                        onClick = {}
                    )
                    .nestedScroll(nestedScrollConnection)
            ) {
                // Pinned grabber + inline header (drag down to dismiss).
                Column(
                    modifier = Modifier
                        .fillMaxWidth()
                        .pointerInput(Unit) {
                            detectVerticalDragGestures(
                                onVerticalDrag = { change, dragAmount ->
                                    change.consume()
                                    dragOffsetPx = (dragOffsetPx + dragAmount).coerceAtLeast(0f)
                                },
                                onDragEnd = { settleDrag() },
                                onDragCancel = { settleDrag() }
                            )
                        },
                    horizontalAlignment = Alignment.CenterHorizontally
                ) {
                    Box(
                        modifier = Modifier
                            .padding(top = 8.dp, bottom = 2.dp)
                            .size(width = 36.dp, height = 4.dp)
                            .clip(RoundedCornerShape(2.dp))
                            .background(dividerClr)
                    )

                    Box(
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(horizontal = 12.dp, vertical = 4.dp)
                    ) {
                        Text(
                            text = title,
                            fontSize = 17.sp,
                            fontWeight = FontWeight.SemiBold,
                            color = primaryTextColor(),
                            modifier = Modifier.align(Alignment.Center)
                        )
                        TextButton(
                            onClick = { dismissWithAnimation() },
                            contentPadding = PaddingValues(horizontal = 8.dp, vertical = 4.dp),
                            modifier = Modifier.align(
                                if (actionAtStart) Alignment.CenterStart else Alignment.CenterEnd
                            )
                        ) {
                            Text(
                                text = doneLabel,
                                fontSize = 15.sp,
                                fontWeight = if (actionAtStart) FontWeight.Medium else FontWeight.SemiBold,
                                color = AppColors.accent
                            )
                        }
                    }

                    HorizontalDivider(
                        color = dividerClr.copy(alpha = if (!fullBleedBody && scrollState.value > 0) 0.9f else 0.45f),
                        thickness = 1.dp
                    )
                }

                // Body (scrollable padded form or full-bleed content) + optional overlay.
                Box(
                    modifier = Modifier
                        .weight(1f)
                        .fillMaxWidth()
                ) {
                    if (fullBleedBody) {
                        Column(
                            modifier = Modifier.fillMaxSize(),
                            content = content
                        )
                    } else {
                        Column(
                            modifier = Modifier
                                .fillMaxSize()
                                .verticalScroll(scrollState)
                                .navigationBarsPadding()
                                .padding(horizontal = 20.dp)
                                .padding(top = 16.dp, bottom = 28.dp),
                            verticalArrangement = Arrangement.spacedBy(20.dp),
                            content = content
                        )
                    }

                    overlay()
                }
            }
        }
    }
}
