package cc.yuler.airvoice.services

import java.io.File
import java.util.Calendar
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

class UsageStatsStoreTest {

    @get:Rule
    val tempFolder = TemporaryFolder()

    @Test
    fun recordAggregateStreakAndReset() {
        val file = File(tempFolder.root, "usage_stats.json")
        val store = UsageStatsStore(file)

        val cal = Calendar.getInstance().apply {
            set(2026, Calendar.JUNE, 15, 14, 15, 0)
            set(Calendar.MILLISECOND, 0)
        }
        val now = cal.timeInMillis
        val yesterday = (cal.clone() as Calendar).apply { add(Calendar.DAY_OF_YEAR, -1) }.timeInMillis

        store.record("你好世界", "MacBook", now)
        store.record("  hello  ", "MacBook", now)
        store.record("test", "Linux", yesterday)
        store.record("   ", "Linux", now)

        val summary = store.summary(now)
        assertEquals(3, summary.totalCount)
        assertEquals(13, summary.totalChars)
        assertEquals(2, summary.activeDays)
        assertEquals(2, summary.currentStreak)
        assertEquals(14, summary.peakHour)
        assertEquals("MacBook", summary.hosts.first().host)
        assertEquals(2, summary.hosts.first().count)

        val reloaded = UsageStatsStore(file)
        assertEquals(3, reloaded.summary(now).totalCount)

        reloaded.reset()
        val afterReset = reloaded.summary(now)
        assertEquals(0, afterReset.totalCount)
        assertNull(afterReset.peakHour)
    }

    @Test
    fun formatBytesFormatsUnits() {
        assertEquals("0 B", CacheStorageManager.formatBytes(0))
        assertEquals("512 B", CacheStorageManager.formatBytes(512))
        assertEquals("1.5 KB", CacheStorageManager.formatBytes(1536))
        assertEquals("2.0 MB", CacheStorageManager.formatBytes(2L * 1024L * 1024L))
    }
}
