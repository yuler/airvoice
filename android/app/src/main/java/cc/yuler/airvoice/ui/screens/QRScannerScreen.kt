package cc.yuler.airvoice.ui.screens

import android.Manifest
import android.content.pm.PackageManager
import android.util.Log
import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.annotation.OptIn
import androidx.camera.core.CameraSelector
import androidx.camera.core.ExperimentalGetImage
import androidx.camera.core.ImageAnalysis
import androidx.camera.core.Preview
import androidx.camera.lifecycle.ProcessCameraProvider
import androidx.camera.view.PreviewView
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalLifecycleOwner
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.core.content.ContextCompat
import cc.yuler.airvoice.models.PairingValidationResult
import cc.yuler.airvoice.models.PairingValidator
import cc.yuler.airvoice.ui.i18n.LocalAppStrings
import cc.yuler.airvoice.ui.theme.AppColors
import cc.yuler.airvoice.ui.theme.backgroundColor
import cc.yuler.airvoice.ui.theme.borderColor
import cc.yuler.airvoice.ui.theme.isDarkTheme
import cc.yuler.airvoice.ui.theme.primaryTextColor
import cc.yuler.airvoice.ui.theme.secondaryBackgroundColor
import cc.yuler.airvoice.ui.theme.secondaryTextColor
import com.google.mlkit.vision.barcode.BarcodeScanning
import com.google.mlkit.vision.common.InputImage
import java.util.concurrent.Executors
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicLong

@OptIn(ExperimentalGetImage::class)
@Composable
fun QRScannerDialog(
    onQrCodeScanned: (PairingValidationResult.Valid) -> Unit,
    onScanError: (String) -> Unit = {},
    onCancel: () -> Unit
) {
    val context = LocalContext.current
    val lifecycleOwner = LocalLifecycleOwner.current
    val clipboardManager = LocalClipboardManager.current
    val strings = LocalAppStrings.current
    val currentStrings by rememberUpdatedState(strings)
    val currentOnQrCodeScanned by rememberUpdatedState(onQrCodeScanned)
    val currentOnScanError by rememberUpdatedState(onScanError)
    val cameraExecutor = remember { Executors.newSingleThreadExecutor() }
    val barcodeScanner = remember { BarcodeScanning.getClient() }
    var cameraProviderState by remember { mutableStateOf<ProcessCameraProvider?>(null) }
    val isActive = remember { mutableStateOf(true) }
    var showPasteDialog by remember { mutableStateOf(false) }
    var pasteInput by remember { mutableStateOf("") }

    val textColor = primaryTextColor()
    val subTextColor = secondaryTextColor()
    val cardBg = secondaryBackgroundColor()
    val borderClr = borderColor()
    val darkTheme = isDarkTheme()

    DisposableEffect(Unit) {
        onDispose {
            isActive.value = false
            cameraProviderState?.unbindAll()
            barcodeScanner.close()
            cameraExecutor.shutdown()
        }
    }

    var hasCameraPermission by remember {
        mutableStateOf(
            ContextCompat.checkSelfPermission(context, Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED
        )
    }

    val launcher = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.RequestPermission(),
        onResult = { granted -> hasCameraPermission = granted }
    )

    LaunchedEffect(Unit) {
        if (!hasCameraPermission) {
            launcher.launch(Manifest.permission.CAMERA)
        }
    }

    BackHandler(enabled = !showPasteDialog) {
        onCancel()
    }

    val dialogShape = RoundedCornerShape(28.dp)
    val viewfinderShape = RoundedCornerShape(16.dp)

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(Color.Black.copy(alpha = 0.52f))
            .clickable(
                interactionSource = remember { MutableInteractionSource() },
                indication = null,
                onClick = onCancel
            ),
        contentAlignment = Alignment.Center
    ) {
        Column(
            modifier = Modifier
                .padding(horizontal = 24.dp)
                .widthIn(max = 360.dp)
                .fillMaxWidth()
                .clip(dialogShape)
                .background(cardBg)
                .then(
                    if (darkTheme) {
                        Modifier.border(1.dp, borderClr, dialogShape)
                    } else {
                        Modifier
                    }
                )
                .clickable(
                    interactionSource = remember { MutableInteractionSource() },
                    indication = null,
                    onClick = {}
                )
                .padding(24.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            Text(
                text = strings.scannerTitle,
                fontSize = 20.sp,
                fontWeight = FontWeight.SemiBold,
                color = textColor
            )

            Box(
                modifier = Modifier
                    .fillMaxWidth()
                    .aspectRatio(1f)
                    .clip(viewfinderShape)
                    .background(if (hasCameraPermission) Color.Black else backgroundColor())
                    .border(1.dp, borderClr, viewfinderShape),
                contentAlignment = Alignment.Center
            ) {
                if (hasCameraPermission) {
                    AndroidView(
                        factory = { ctx ->
                            val previewView = PreviewView(ctx).apply {
                                // Use TextureView-backed mode so Compose rounded-corner clipping
                                // and viewfinder overlay compositing work reliably across devices.
                                implementationMode = PreviewView.ImplementationMode.COMPATIBLE
                                scaleType = PreviewView.ScaleType.FILL_CENTER
                            }
                            val cameraProviderFuture = ProcessCameraProvider.getInstance(ctx)

                            cameraProviderFuture.addListener({
                                if (!isActive.value) return@addListener
                                val provider = try {
                                    cameraProviderFuture.get()
                                } catch (e: Exception) {
                                    Log.e("QRScannerDialog", "Camera error", e)
                                    return@addListener
                                }
                                cameraProviderState = provider

                                val preview = Preview.Builder().build().apply {
                                    setSurfaceProvider(previewView.surfaceProvider)
                                }

                                val imageAnalysis = ImageAnalysis.Builder()
                                    .setBackpressureStrategy(ImageAnalysis.STRATEGY_KEEP_ONLY_LATEST)
                                    .build()

                                val isScanned = AtomicBoolean(false)
                                val lastErrorToastAt = AtomicLong(0L)

                                imageAnalysis.setAnalyzer(cameraExecutor) { imageProxy ->
                                    if (isScanned.get()) {
                                        imageProxy.close()
                                        return@setAnalyzer
                                    }
                                    val mediaImage = imageProxy.image
                                    if (mediaImage != null) {
                                        val image = InputImage.fromMediaImage(mediaImage, imageProxy.imageInfo.rotationDegrees)
                                        barcodeScanner.process(image)
                                            .addOnSuccessListener { barcodes ->
                                                for (barcode in barcodes) {
                                                    val rawValue = barcode.rawValue ?: continue
                                                    val trimmed = rawValue.trim()
                                                    if (!trimmed.startsWith("{") && !trimmed.startsWith("airvoice://", ignoreCase = true)) {
                                                        continue
                                                    }
                                                    when (val validation = PairingValidator.parseAndValidate(trimmed)) {
                                                        is PairingValidationResult.Valid -> {
                                                            if (isActive.value && isScanned.compareAndSet(false, true)) {
                                                                previewView.post {
                                                                    currentOnQrCodeScanned(validation)
                                                                }
                                                            }
                                                        }
                                                        is PairingValidationResult.Invalid -> {
                                                            val now = System.currentTimeMillis()
                                                            val prev = lastErrorToastAt.get()
                                                            if (isActive.value && now - prev > 2000L && lastErrorToastAt.compareAndSet(prev, now)) {
                                                                val msg = PairingValidator.errorMessage(validation.reason, currentStrings)
                                                                previewView.post {
                                                                    currentOnScanError(msg)
                                                                }
                                                            }
                                                        }
                                                    }
                                                    break
                                                }
                                            }
                                            .addOnCompleteListener {
                                                imageProxy.close()
                                            }
                                    } else {
                                        imageProxy.close()
                                    }
                                }

                                try {
                                    provider.unbindAll()
                                    provider.bindToLifecycle(
                                        lifecycleOwner,
                                        CameraSelector.DEFAULT_BACK_CAMERA,
                                        preview,
                                        imageAnalysis
                                    )
                                } catch (e: Exception) {
                                    Log.e("QRScannerDialog", "Camera error", e)
                                }
                            }, ContextCompat.getMainExecutor(ctx))

                            previewView
                        },
                        modifier = Modifier.fillMaxSize()
                    )

                    ViewfinderCornerBrackets(
                        color = AppColors.accent,
                        modifier = Modifier
                            .fillMaxSize()
                            .padding(20.dp)
                    )
                } else {
                    Column(
                        modifier = Modifier
                            .fillMaxSize()
                            .padding(20.dp),
                        horizontalAlignment = Alignment.CenterHorizontally,
                        verticalArrangement = Arrangement.Center
                    ) {
                        Text(
                            text = strings.cameraPermissionNeeded,
                            fontSize = 14.sp,
                            color = textColor,
                            textAlign = TextAlign.Center,
                            modifier = Modifier.padding(bottom = 16.dp)
                        )
                        Button(
                            onClick = { launcher.launch(Manifest.permission.CAMERA) },
                            colors = ButtonDefaults.buttonColors(containerColor = AppColors.accent),
                            shape = RoundedCornerShape(28.dp)
                        ) {
                            Text(strings.grantPermission, color = Color.White)
                        }
                    }
                }
            }

            Text(
                text = strings.scannerAlignHint,
                fontSize = 13.sp,
                color = subTextColor,
                textAlign = TextAlign.Center,
                modifier = Modifier.fillMaxWidth()
            )

            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.End,
                verticalAlignment = Alignment.CenterVertically
            ) {
                TextButton(onClick = onCancel) {
                    Text(strings.cancel, color = subTextColor)
                }
                Spacer(modifier = Modifier.width(4.dp))
                TextButton(
                    onClick = {
                        val clipText = clipboardManager.getText()?.text?.trim().orEmpty()
                        if (clipText.isNotEmpty()) {
                            val result = PairingValidator.parseAndValidate(clipText)
                            if (result is PairingValidationResult.Valid) {
                                onQrCodeScanned(result)
                                return@TextButton
                            }
                        }
                        pasteInput = ""
                        showPasteDialog = true
                    }
                ) {
                    Text(strings.pastePairingLink, color = AppColors.accent)
                }
            }
        }
    }

    if (showPasteDialog) {
        AlertDialog(
            onDismissRequest = { showPasteDialog = false },
            containerColor = secondaryBackgroundColor(),
            titleContentColor = primaryTextColor(),
            textContentColor = secondaryTextColor(),
            title = { Text(strings.pasteDialogTitle) },
            text = {
                OutlinedTextField(
                    value = pasteInput,
                    onValueChange = { pasteInput = it },
                    placeholder = { Text(strings.pasteDialogPlaceholder) },
                    singleLine = false,
                    maxLines = 4,
                    modifier = Modifier.fillMaxWidth()
                )
            },
            confirmButton = {
                TextButton(
                    onClick = {
                        when (val result = PairingValidator.parseAndValidate(pasteInput)) {
                            is PairingValidationResult.Valid -> {
                                showPasteDialog = false
                                onQrCodeScanned(result)
                            }
                            is PairingValidationResult.Invalid -> {
                                onScanError(PairingValidator.errorMessage(result.reason, strings))
                            }
                        }
                    }
                ) {
                    Text(strings.pasteDialogConnect, color = AppColors.accent)
                }
            },
            dismissButton = {
                TextButton(onClick = { showPasteDialog = false }) {
                    Text(strings.cancel, color = secondaryTextColor())
                }
            }
        )
    }
}

@Composable
private fun ViewfinderCornerBrackets(
    color: Color,
    modifier: Modifier = Modifier
) {
    Canvas(modifier = modifier) {
        val strokePx = 3.dp.toPx()
        val armPx = 24.dp.toPx()
        val radiusPx = 10.dp.toPx()
        val w = size.width
        val h = size.height
        val stroke = Stroke(width = strokePx, cap = StrokeCap.Round)

        // Top-left
        val tl = Path().apply {
            moveTo(0f, armPx)
            lineTo(0f, radiusPx)
            arcTo(
                rect = Rect(Offset(0f, 0f), Size(radiusPx * 2, radiusPx * 2)),
                startAngleDegrees = 180f,
                sweepAngleDegrees = 90f,
                forceMoveTo = false
            )
            lineTo(armPx, 0f)
        }
        drawPath(tl, color = color, style = stroke)

        // Top-right
        val tr = Path().apply {
            moveTo(w - armPx, 0f)
            lineTo(w - radiusPx, 0f)
            arcTo(
                rect = Rect(Offset(w - radiusPx * 2, 0f), Size(radiusPx * 2, radiusPx * 2)),
                startAngleDegrees = 270f,
                sweepAngleDegrees = 90f,
                forceMoveTo = false
            )
            lineTo(w, armPx)
        }
        drawPath(tr, color = color, style = stroke)

        // Bottom-right
        val br = Path().apply {
            moveTo(w, h - armPx)
            lineTo(w, h - radiusPx)
            arcTo(
                rect = Rect(Offset(w - radiusPx * 2, h - radiusPx * 2), Size(radiusPx * 2, radiusPx * 2)),
                startAngleDegrees = 0f,
                sweepAngleDegrees = 90f,
                forceMoveTo = false
            )
            lineTo(w - armPx, h)
        }
        drawPath(br, color = color, style = stroke)

        // Bottom-left
        val bl = Path().apply {
            moveTo(armPx, h)
            lineTo(radiusPx, h)
            arcTo(
                rect = Rect(Offset(0f, h - radiusPx * 2), Size(radiusPx * 2, radiusPx * 2)),
                startAngleDegrees = 90f,
                sweepAngleDegrees = 90f,
                forceMoveTo = false
            )
            lineTo(0f, h - armPx)
        }
        drawPath(bl, color = color, style = stroke)
    }
}
