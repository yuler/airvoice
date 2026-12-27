package cc.yuler.airvoice.services

import android.content.Context
import java.io.File
import java.text.SimpleDateFormat
import java.util.Calendar
import java.util.Date
import java.util.Locale
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.serialization.Serializable
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.json.Json

@Serializable
data class UsageStatsBucket(
    val date: String,
    val hour: Int,
    val host: String,
    val count: Int,
    val chars: Int
)

data class DailyUsagePoint(
    val date: String,
    val count: Int,
    val chars: Int
)

data class HostUsageStat(
    val host: String,
    val count: Int,
    val chars: Int
)

data class UsageStatsSummary(
    val totalCount: Int,
    val totalChars: Int,
    val activeDays: Int,
    val currentStreak: Int,
    val peakHour: Int?,
    val daily7: List<DailyUsagePoint>,
    val daily30: List<DailyUsagePoint>,
    val hourly: IntArray,
    val hosts: List<HostUsageStat>
)

class UsageStatsStore(
    private val file: File
) {
    constructor(context: Context) : this(File(context.filesDir, FILE_NAME))

    private val json = Json { ignoreUnknownKeys = true }
    private val listSerializer = ListSerializer(UsageStatsBucket.serializer())

    private val _buckets = MutableStateFlow(loadAll())
    val buckets: StateFlow<Map<String, UsageStatsBucket>> = _buckets.asStateFlow()

    @Synchronized
    fun record(content: String, host: String, nowMillis: Long = System.currentTimeMillis()) {
        val trimmed = content.trim()
        if (trimmed.isEmpty()) return

        val cal = Calendar.getInstance().apply { timeInMillis = nowMillis }
        val dateStr = formatDate(cal)
        val hour = cal.get(Calendar.HOUR_OF_DAY)
        val normalizedHost = normalizeHost(host)
        val key = "$dateStr|$hour|$normalizedHost"
        val charCount = trimmed.codePointCount(0, trimmed.length)

        val next = _buckets.value.toMutableMap()
        val existing = next[key]
        next[key] = if (existing != null) {
            existing.copy(count = existing.count + 1, chars = existing.chars + charCount)
        } else {
            UsageStatsBucket(
                date = dateStr,
                hour = hour,
                host = normalizedHost,
                count = 1,
                chars = charCount
            )
        }
        persistLocked(next)
    }

    @Synchronized
    fun reset() {
        persistLocked(emptyMap())
    }

    fun summary(nowMillis: Long = System.currentTimeMillis()): UsageStatsSummary {
        var totalCount = 0
        var totalChars = 0
        val dayCounts = mutableMapOf<String, Int>()
        val dayChars = mutableMapOf<String, Int>()
        val hourly = IntArray(24)
        val hostCounts = mutableMapOf<String, Pair<Int, Int>>()

        for (bucket in _buckets.value.values) {
            if (bucket.count <= 0) continue
            totalCount += bucket.count
            totalChars += bucket.chars
            dayCounts[bucket.date] = (dayCounts[bucket.date] ?: 0) + bucket.count
            dayChars[bucket.date] = (dayChars[bucket.date] ?: 0) + bucket.chars
            if (bucket.hour in 0..23) {
                hourly[bucket.hour] += bucket.count
            }
            val prev = hostCounts[bucket.host] ?: (0 to 0)
            hostCounts[bucket.host] = (prev.first + bucket.count) to (prev.second + bucket.chars)
        }

        var peakHour: Int? = null
        var peakVal = 0
        for (h in 0..23) {
            if (hourly[h] > peakVal) {
                peakVal = hourly[h]
                peakHour = h
            }
        }

        val daily7 = dailyWindow(nowMillis, 7, dayCounts, dayChars)
        val daily30 = dailyWindow(nowMillis, 30, dayCounts, dayChars)
        val streak = computeStreak(dayCounts, nowMillis)
        val hosts = hostCounts
            .map { (host, pair) -> HostUsageStat(host = host, count = pair.first, chars = pair.second) }
            .sortedWith(compareByDescending<HostUsageStat> { it.count }.thenBy { it.host })

        return UsageStatsSummary(
            totalCount = totalCount,
            totalChars = totalChars,
            activeDays = dayCounts.size,
            currentStreak = streak,
            peakHour = peakHour,
            daily7 = daily7,
            daily30 = daily30,
            hourly = hourly,
            hosts = hosts
        )
    }

    private fun persistLocked(map: Map<String, UsageStatsBucket>) {
        _buckets.value = map
        try {
            file.parentFile?.mkdirs()
            val encoded = json.encodeToString(listSerializer, map.values.toList())
            val tmp = File(file.parentFile, "${file.name}.tmp")
            tmp.writeText(encoded)
            if (!tmp.renameTo(file)) {
                file.writeText(encoded)
                tmp.delete()
            }
        } catch (_: Exception) {
            // Best-effort local persistence
        }
    }

    private fun loadAll(): Map<String, UsageStatsBucket> {
        if (!file.exists()) return emptyMap()
        return try {
            val list = json.decodeFromString(listSerializer, file.readText())
            list.associateBy { "${it.date}|${it.hour}|${it.host}" }
        } catch (_: Exception) {
            emptyMap()
        }
    }

    private fun normalizeHost(host: String): String =
        host.trim().ifEmpty { "Computer" }

    private fun formatDate(cal: Calendar): String =
        SimpleDateFormat("yyyy-MM-dd", Locale.US).format(Date(cal.timeInMillis))

    private fun dailyWindow(
        nowMillis: Long,
        days: Int,
        dayCounts: Map<String, Int>,
        dayChars: Map<String, Int>
    ): List<DailyUsagePoint> {
        val result = ArrayList<DailyUsagePoint>(days)
        for (i in 0 until days) {
            val cal = Calendar.getInstance().apply {
                timeInMillis = nowMillis
                add(Calendar.DAY_OF_YEAR, -(days - 1 - i))
            }
            val key = formatDate(cal)
            result.add(
                DailyUsagePoint(
                    date = key,
                    count = dayCounts[key] ?: 0,
                    chars = dayChars[key] ?: 0
                )
            )
        }
        return result
    }

    private fun computeStreak(dayCounts: Map<String, Int>, nowMillis: Long): Int {
        if (dayCounts.isEmpty()) return 0
        val cal = Calendar.getInstance().apply { timeInMillis = nowMillis }
        if ((dayCounts[formatDate(cal)] ?: 0) <= 0) {
            cal.add(Calendar.DAY_OF_YEAR, -1)
            if ((dayCounts[formatDate(cal)] ?: 0) <= 0) {
                return 0
            }
        }
        var streak = 0
        while ((dayCounts[formatDate(cal)] ?: 0) > 0) {
            streak += 1
            cal.add(Calendar.DAY_OF_YEAR, -1)
        }
        return streak
    }

    companion object {
        internal const val FILE_NAME = "usage_stats.json"
    }
}

object CacheStorageManager {
    fun clearableBytes(context: Context): Long {
        var total = directorySize(context.cacheDir)
        context.externalCacheDir?.let { total += directorySize(it) }
        return total
    }

    fun clearCaches(context: Context) {
        clearDirectoryContents(context.cacheDir)
        context.externalCacheDir?.let { clearDirectoryContents(it) }
    }

    fun formatBytes(bytes: Long): String {
        if (bytes <= 0L) return "0 B"
        val kb = 1024.0
        val mb = kb * 1024.0
        val gb = mb * 1024.0
        val value = bytes.toDouble()
        return when {
            value >= gb -> String.format(Locale.US, "%.2f GB", value / gb)
            value >= mb -> String.format(Locale.US, "%.1f MB", value / mb)
            value >= kb -> String.format(Locale.US, "%.1f KB", value / kb)
            else -> "$bytes B"
        }
    }

    private fun directorySize(dir: File?): Long {
        if (dir == null || !dir.exists()) return 0L
        var total = 0L
        dir.walkTopDown().forEach { f ->
            if (f.isFile) {
                total += f.length()
            }
        }
        return total
    }

    private fun clearDirectoryContents(dir: File?) {
        if (dir == null || !dir.exists()) return
        dir.listFiles()?.forEach { child ->
            runCatching { child.deleteRecursively() }
        }
    }
}
