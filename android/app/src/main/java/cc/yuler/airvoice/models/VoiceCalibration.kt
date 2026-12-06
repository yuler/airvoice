package cc.yuler.airvoice.models

import kotlinx.serialization.Serializable

@Serializable
data class VoicePoint(
    val xRatio: Float,
    val yRatio: Float
) {
    fun clamped(): VoicePoint = VoicePoint(
        xRatio = xRatio.coerceIn(0f, 1f),
        yRatio = yRatio.coerceIn(0f, 1f)
    )
}

@Serializable
data class VoiceCalibrationEntry(
    val start: VoicePoint,
    val stop: VoicePoint? = null
) {
    val effectiveStop: VoicePoint
        get() = stop ?: start
}

data class VoiceCalibrationKey(
    val imeId: String,
    val orientation: Int
) {
    val storageKey: String
        get() = "${imeId.ifBlank { DEFAULT_IME_ID }}|$orientation"

    companion object {
        const val DEFAULT_IME_ID = "default"
        const val ORIENTATION_PORTRAIT = 1
        const val ORIENTATION_LANDSCAPE = 2
    }
}

enum class VoiceCalibrationTarget {
    START,
    STOP
}
