package cc.yuler.airvoice.services

import android.accessibilityservice.AccessibilityService
import android.accessibilityservice.GestureDescription
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.graphics.Color
import android.graphics.Path
import android.graphics.PixelFormat
import android.graphics.Point
import android.graphics.drawable.GradientDrawable
import android.net.Uri
import android.os.Build
import android.provider.Settings
import android.util.TypedValue
import android.view.Gravity
import android.view.MotionEvent
import android.view.View
import android.view.WindowManager
import android.view.accessibility.AccessibilityEvent
import android.widget.FrameLayout
import android.widget.LinearLayout
import android.widget.TextView
import cc.yuler.airvoice.models.VoicePoint
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.withContext

interface TapDispatcher {
    val isAvailable: Boolean
    suspend fun tap(xRatio: Float, yRatio: Float): Boolean
}

enum class AccessibilityServiceStatus {
    CONNECTED,
    ENABLED_BUT_UNBOUND,
    DISABLED
}

object AccessibilityTapDispatcher : TapDispatcher {
    override val isAvailable: Boolean
        get() = AirvoiceAccessibilityService.isServiceEnabled()

    override suspend fun tap(xRatio: Float, yRatio: Float): Boolean =
        AirvoiceAccessibilityService.dispatchTap(xRatio, yRatio)
}

class AirvoiceAccessibilityService : AccessibilityService() {

    private var calibrationOverlayView: View? = null

    override fun onServiceConnected() {
        super.onServiceConnected()
        instance = this
        _isConnected.value = true
    }

    override fun onAccessibilityEvent(event: AccessibilityEvent?) = Unit

    override fun onInterrupt() = Unit

    override fun onUnbind(intent: Intent?): Boolean {
        removeCalibrationOverlayInternal()
        if (instance === this) {
            instance = null
        }
        _isConnected.value = false
        return super.onUnbind(intent)
    }

    override fun onDestroy() {
        removeCalibrationOverlayInternal()
        if (instance === this) {
            instance = null
        }
        _isConnected.value = false
        super.onDestroy()
    }

    private fun realScreenSize(): Pair<Int, Int> {
        val wm = getSystemService(Context.WINDOW_SERVICE) as WindowManager
        return if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            val bounds = wm.currentWindowMetrics.bounds
            bounds.width() to bounds.height()
        } else {
            val point = Point()
            @Suppress("DEPRECATION")
            wm.defaultDisplay.getRealSize(point)
            point.x to point.y
        }
    }

    private suspend fun dispatchTapInternal(xRatio: Float, yRatio: Float): Boolean =
        withContext(Dispatchers.Main.immediate) {
            val (width, height) = realScreenSize()
            if (width <= 0 || height <= 0) return@withContext false

            val px = (xRatio.coerceIn(0f, 1f) * width).coerceIn(1f, (width - 1).coerceAtLeast(1).toFloat())
            val py = (yRatio.coerceIn(0f, 1f) * height).coerceIn(1f, (height - 1).coerceAtLeast(1).toFloat())

            val path = Path().apply { moveTo(px, py) }
            val stroke = GestureDescription.StrokeDescription(path, 0L, TAP_DURATION_MS)
            val gesture = GestureDescription.Builder().addStroke(stroke).build()

            val result = CompletableDeferred<Boolean>()
            val dispatched = dispatchGesture(
                gesture,
                object : GestureResultCallback() {
                    override fun onCompleted(gestureDescription: GestureDescription?) {
                        result.complete(true)
                    }

                    override fun onCancelled(gestureDescription: GestureDescription?) {
                        result.complete(false)
                    }
                },
                null
            )
            if (!dispatched) return@withContext false
            result.await()
        }

    private fun showCalibrationOverlayInternal(
        prompt: String,
        cancelLabel: String,
        onCaptured: (VoicePoint) -> Unit,
        onCancelled: () -> Unit
    ): Boolean {
        removeCalibrationOverlayInternal()
        val wm = getSystemService(Context.WINDOW_SERVICE) as WindowManager
        val density = resources.displayMetrics.density
        fun dp(value: Int): Int = (value * density).toInt()

        val root = FrameLayout(this).apply {
            setBackgroundColor(Color.argb(56, 0, 0, 0))
            isClickable = true
        }

        val banner = LinearLayout(this).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            setPadding(dp(16), dp(12), dp(12), dp(12))
            background = GradientDrawable().apply {
                setColor(Color.parseColor("#F20D0E15"))
                cornerRadius = dp(16).toFloat()
                setStroke(dp(1), Color.parseColor("#006EFE"))
            }
        }

        val promptView = TextView(this).apply {
            text = prompt
            setTextColor(Color.WHITE)
            setTextSize(TypedValue.COMPLEX_UNIT_SP, 14f)
            layoutParams = LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1f)
        }

        val cancelView = TextView(this).apply {
            text = cancelLabel
            setTextColor(Color.parseColor("#006EFE"))
            setTextSize(TypedValue.COMPLEX_UNIT_SP, 14f)
            setPadding(dp(12), dp(6), dp(8), dp(6))
            isClickable = true
            setOnClickListener {
                removeCalibrationOverlayInternal()
                onCancelled()
            }
        }

        banner.addView(promptView)
        banner.addView(cancelView)

        val bannerParams = FrameLayout.LayoutParams(
            FrameLayout.LayoutParams.MATCH_PARENT,
            FrameLayout.LayoutParams.WRAP_CONTENT,
            Gravity.TOP or Gravity.CENTER_HORIZONTAL
        ).apply {
            topMargin = dp(52)
            leftMargin = dp(20)
            rightMargin = dp(20)
        }
        root.addView(banner, bannerParams)

        root.setOnTouchListener { _, event ->
            if (event.action == MotionEvent.ACTION_UP) {
                val (width, height) = realScreenSize()
                removeCalibrationOverlayInternal()
                if (width > 0 && height > 0) {
                    val point = VoicePoint(
                        xRatio = event.rawX / width.toFloat(),
                        yRatio = event.rawY / height.toFloat()
                    ).clamped()
                    onCaptured(point)
                } else {
                    onCancelled()
                }
                true
            } else {
                true
            }
        }

        val layoutParams = WindowManager.LayoutParams(
            WindowManager.LayoutParams.MATCH_PARENT,
            WindowManager.LayoutParams.MATCH_PARENT,
            WindowManager.LayoutParams.TYPE_ACCESSIBILITY_OVERLAY,
            WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE or
                WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN or
                WindowManager.LayoutParams.FLAG_LAYOUT_NO_LIMITS,
            PixelFormat.TRANSLUCENT
        )

        return try {
            wm.addView(root, layoutParams)
            calibrationOverlayView = root
            true
        } catch (_: Exception) {
            calibrationOverlayView = null
            false
        }
    }

    private fun removeCalibrationOverlayInternal() {
        val view = calibrationOverlayView ?: return
        calibrationOverlayView = null
        try {
            val wm = getSystemService(Context.WINDOW_SERVICE) as WindowManager
            wm.removeViewImmediate(view)
        } catch (_: Exception) {
            // View already detached
        }
    }

    companion object {
        private const val TAP_DURATION_MS = 40L

        @Volatile
        private var instance: AirvoiceAccessibilityService? = null

        private val _isConnected = MutableStateFlow(false)
        val isConnected: StateFlow<Boolean> = _isConnected.asStateFlow()

        fun isServiceEnabled(): Boolean = instance != null

        fun currentStatus(context: Context): AccessibilityServiceStatus {
            val connected = isServiceEnabled()
            if (connected) return AccessibilityServiceStatus.CONNECTED
            val enabledServices = runCatching {
                Settings.Secure.getString(
                    context.contentResolver,
                    Settings.Secure.ENABLED_ACCESSIBILITY_SERVICES
                )
            }.getOrNull()
            val expected = ComponentName(context, AirvoiceAccessibilityService::class.java)
            return resolveStatus(
                isConnected = false,
                isEnabledInSystem = isComponentEnabledInSetting(enabledServices, expected)
            )
        }

        internal fun resolveStatus(
            isConnected: Boolean,
            isEnabledInSystem: Boolean
        ): AccessibilityServiceStatus = when {
            isConnected -> AccessibilityServiceStatus.CONNECTED
            isEnabledInSystem -> AccessibilityServiceStatus.ENABLED_BUT_UNBOUND
            else -> AccessibilityServiceStatus.DISABLED
        }

        internal fun isComponentEnabledInSetting(
            enabledServices: String?,
            expected: ComponentName
        ): Boolean {
            if (enabledServices.isNullOrBlank()) return false
            return enabledServices
                .split(':')
                .asSequence()
                .map { it.trim() }
                .filter { it.isNotEmpty() }
                .mapNotNull { ComponentName.unflattenFromString(it) }
                .any { it == expected }
        }

        suspend fun dispatchTap(xRatio: Float, yRatio: Float): Boolean {
            val service = instance ?: return false
            return service.dispatchTapInternal(xRatio, yRatio)
        }

        fun showCalibrationOverlay(
            prompt: String,
            cancelLabel: String,
            onCaptured: (VoicePoint) -> Unit,
            onCancelled: () -> Unit
        ): Boolean {
            val service = instance ?: return false
            return service.showCalibrationOverlayInternal(prompt, cancelLabel, onCaptured, onCancelled)
        }

        fun dismissCalibrationOverlay() {
            instance?.removeCalibrationOverlayInternal()
        }

        fun openAccessibilitySettings(context: Context) {
            val intent = Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS).apply {
                addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            }
            context.startActivity(intent)
        }

        fun openAppInfoSettings(context: Context) {
            val intent = Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS).apply {
                data = Uri.fromParts("package", context.packageName, null)
                addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            }
            context.startActivity(intent)
        }
    }
}
