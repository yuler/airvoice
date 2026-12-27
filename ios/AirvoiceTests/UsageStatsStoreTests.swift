import XCTest
@testable import Airvoice

@MainActor
final class UsageStatsStoreTests: XCTestCase {
    func testRecordAggregateStreakAndReset() {
        let dir = FileManager.default.temporaryDirectory
            .appendingPathComponent("airvoice-stats-\(UUID().uuidString)", isDirectory: true)
        let fileURL = dir.appendingPathComponent("usage_stats.json")
        defer { try? FileManager.default.removeItem(at: dir) }

        let store = UsageStatsStore(fileURL: fileURL)
        let cal = Calendar.current
        let now = cal.date(from: DateComponents(year: 2026, month: 6, day: 15, hour: 14, minute: 10))!
        let yesterday = cal.date(byAdding: .day, value: -1, to: now)!

        store.record(content: "你好世界", host: "MacBook", at: now)
        store.record(content: "  hello  ", host: "MacBook", at: now)
        store.record(content: "test", host: "Linux", at: yesterday)
        store.record(content: "   ", host: "Linux", at: now)

        let summary = store.summary(now: now)
        XCTAssertEqual(summary.totalCount, 3)
        XCTAssertEqual(summary.totalChars, 13)
        XCTAssertEqual(summary.activeDays, 2)
        XCTAssertEqual(summary.currentStreak, 2)
        XCTAssertEqual(summary.peakHour, 14)
        XCTAssertEqual(summary.hosts.first?.host, "MacBook")
        XCTAssertEqual(summary.hosts.first?.count, 2)

        // Reload from disk
        let reloaded = UsageStatsStore(fileURL: fileURL)
        XCTAssertEqual(reloaded.summary(now: now).totalCount, 3)

        reloaded.reset()
        let afterReset = reloaded.summary(now: now)
        XCTAssertEqual(afterReset.totalCount, 0)
        XCTAssertNil(afterReset.peakHour)
    }

    func testFormatBytes() {
        XCTAssertEqual(CacheStorageManager.formatBytes(0), "0 B")
        XCTAssertEqual(CacheStorageManager.formatBytes(512), "512 B")
        XCTAssertEqual(CacheStorageManager.formatBytes(1536), "1.5 KB")
        XCTAssertEqual(CacheStorageManager.formatBytes(2 * 1024 * 1024), "2.0 MB")
    }
}
