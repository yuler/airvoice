package cc.yuler.airvoice.ui.screens

import android.Manifest
import android.content.pm.PackageManager
import android.util.Log
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.annotation.OptIn
import androidx.camera.core.CameraSelector
import androidx.camera.core.ExperimentalGetImage
import androidx.camera.core.ImageAnalysis
import androidx.camera.core.Preview
import androidx.camera.lifecycle.ProcessCameraProvider
import androidx.camera.view.PreviewView
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ContentPaste
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalLifecycleOwner
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.core.content.ContextCompat
import cc.yuler.airvoice.models.PairingValidationResult
import cc.yuler.airvoice.models.PairingValidator
import cc.yuler.airvoice.ui.i18n.LocalAppStrings
import cc.yuler.airvoice.ui.theme.AppColors
import cc.yuler.airvoice.ui.theme.backgroundColor
import cc.yuler.airvoice.ui.theme.borderColor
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
fun QRScannerScreen(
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
    val bgColor = backgroundColor()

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

    LaunchedEffect(key1 = true) {
        if (!hasCameraPermission) {
            launcher.launch(Manifest.permission.CAMERA)
        }
    }

    Box(modifier = Modifier.fillMaxSize().background(bgColor)) {
        if (hasCameraPermission) {
            AndroidView(
                factory = { ctx ->
                    val previewView = PreviewView(ctx)
                    val cameraProviderFuture = ProcessCameraProvider.getInstance(ctx)

                    cameraProviderFuture.addListener({
                        if (!isActive.value) return@addListener
                        val provider = try {
                            cameraProviderFuture.get()
                        } catch (e: Exception) {
                            Log.e("QRScannerScreen", "Camera error", e)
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
                            Log.e("QRScannerScreen", "Camera error", e)
                        }
                    }, ContextCompat.getMainExecutor(ctx))

                    previewView
                },
                modifier = Modifier.fillMaxSize()
            )
        } else {
            Column(
                modifier = Modifier.fillMaxSize(),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.Center
            ) {
                Text(
                    strings.cameraPermissionNeeded,
                    color = textColor,
                    modifier = Modifier.padding(16.dp)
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

        Column(
            modifier = Modifier
                .align(Alignment.BottomCenter)
                .navigationBarsPadding()
                .padding(horizontal = 24.dp, vertical = 32.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            OutlinedButton(
                onClick = {
                    val clipText = clipboardManager.getText()?.text?.trim().orEmpty()
                    if (clipText.isNotEmpty()) {
                        val result = PairingValidator.parseAndValidate(clipText)
                        if (result is PairingValidationResult.Valid) {
                            onQrCodeScanned(result)
                            return@OutlinedButton
                        }
                    }
                    pasteInput = ""
                    showPasteDialog = true
                },
                shape = RoundedCornerShape(28.dp),
                border = BorderStroke(1.dp, borderColor()),
                colors = ButtonDefaults.outlinedButtonColors(
                    containerColor = secondaryBackgroundColor().copy(alpha = 0.88f),
                    contentColor = primaryTextColor()
                )
            ) {
                Icon(
                    imageVector = Icons.Default.ContentPaste,
                    contentDescription = null,
                    modifier = Modifier.size(16.dp)
                )
                Spacer(modifier = Modifier.width(8.dp))
                Text(strings.pastePairingLink)
            }

            Button(
                onClick = onCancel,
                shape = RoundedCornerShape(28.dp),
                colors = ButtonDefaults.buttonColors(containerColor = AppColors.accent)
            ) {
                Text(strings.cancel, color = Color.White)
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
}
