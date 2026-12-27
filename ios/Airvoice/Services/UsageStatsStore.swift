import Foundation

struct UsageStatsBucket: Codable, Equatable {
    let date: String
    let hour: Int
    let host: String
    var count: Int
    var chars: Int
}

struct DailyUsagePoint: Identifiable, Equatable {
    var id: String { date }
    let date: String
    let count: Int
    let chars: Int
}

struct HostUsageStat: Identifiable, Equatable {
    var id: String { host }
    let host: String
    let count: Int
    let chars: Int
}

struct UsageStatsSummary: Equatable {
    let totalCount: Int
    let totalChars: Int
    let activeDays: Int
    let currentStreak: Int
    let peakHour: Int?
    let daily7: [DailyUsagePoint]
    let daily30: [DailyUsagePoint]
    let hourly: [Int]
    let hosts: [HostUsageStat]
}

@MainActor
final class UsageStatsStore: ObservableObject {
    static let shared = UsageStatsStore()

    @Published private(set) var buckets: [String: UsageStatsBucket] = [:]

    private let fileURL: URL

    init(fileURL: URL? = nil) {
        if let fileURL {
            self.fileURL = fileURL
        } else {
            let appSupport = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask).first
                ?? FileManager.default.temporaryDirectory
            self.fileURL = appSupport
                .appendingPathComponent("Airvoice", isDirectory: true)
                .appendingPathComponent("usage_stats.json")
        }
        self.buckets = Self.load(from: self.fileURL)
    }

    func record(content: String, host: String, at date: Date = Date()) {
        let trimmed = content.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !trimmed.isEmpty else { return }

        let dateStr = Self.dateString(from: date)
        let hour = Calendar.current.component(.hour, from: date)
        let normalizedHost = Self.normalizeHost(host)
        let key = "\(dateStr)|\(hour)|\(normalizedHost)"
        let charCount = trimmed.count

        if var existing = buckets[key] {
            existing.count += 1
            existing.chars += charCount
            buckets[key] = existing
        } else {
            buckets[key] = UsageStatsBucket(
                date: dateStr,
                hour: hour,
                host: normalizedHost,
                count: 1,
                chars: charCount
            )
        }
        persist()
    }

    func reset() {
        buckets = [:]
        persist()
    }

    func summary(now: Date = Date()) -> UsageStatsSummary {
        var totalCount = 0
        var totalChars = 0
        var dayCounts: [String: Int] = [:]
        var dayChars: [String: Int] = [:]
        var hourly = Array(repeating: 0, count: 24)
        var hostCounts: [String: (count: Int, chars: Int)] = [:]

        for bucket in buckets.values where bucket.count > 0 {
            totalCount += bucket.count
            totalChars += bucket.chars
            dayCounts[bucket.date, default: 0] += bucket.count
            dayChars[bucket.date, default: 0] += bucket.chars
            if (0..<24).contains(bucket.hour) {
                hourly[bucket.hour] += bucket.count
            }
            let prev = hostCounts[bucket.host] ?? (0, 0)
            hostCounts[bucket.host] = (prev.count + bucket.count, prev.chars + bucket.chars)
        }

        var peakHour: Int?
        var peakVal = 0
        for (h, c) in hourly.enumerated() where c > peakVal {
            peakVal = c
            peakHour = h
        }

        let daily7 = Self.dailyWindow(now: now, days: 7, dayCounts: dayCounts, dayChars: dayChars)
        let daily30 = Self.dailyWindow(now: now, days: 30, dayCounts: dayCounts, dayChars: dayChars)
        let streak = Self.computeStreak(dayCounts: dayCounts, now: now)

        let hosts = hostCounts
            .map { HostUsageStat(host: $0.key, count: $0.value.count, chars: $0.value.chars) }
            .sorted { lhs, rhs in
                if lhs.count != rhs.count { return lhs.count > rhs.count }
                return lhs.host < rhs.host
            }

        return UsageStatsSummary(
            totalCount: totalCount,
            totalChars: totalChars,
            activeDays: dayCounts.count,
            currentStreak: streak,
            peakHour: peakHour,
            daily7: daily7,
            daily30: daily30,
            hourly: hourly,
            hosts: hosts
        )
    }

    private func persist() {
        let dir = fileURL.deletingLastPathComponent()
        try? FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        if let data = try? JSONEncoder().encode(Array(buckets.values)) {
            try? data.write(to: fileURL, options: .atomic)
        }
    }

    private static func load(from url: URL) -> [String: UsageStatsBucket] {
        guard let data = try? Data(contentsOf: url),
              let list = try? JSONDecoder().decode([UsageStatsBucket].self, from: data) else {
            return [:]
        }
        var map: [String: UsageStatsBucket] = [:]
        for item in list {
            let key = "\(item.date)|\(item.hour)|\(item.host)"
            map[key] = item
        }
        return map
    }

    private static func normalizeHost(_ host: String) -> String {
        let trimmed = host.trimmingCharacters(in: .whitespacesAndNewlines)
        return trimmed.isEmpty ? "Computer" : trimmed
    }

    private static func dateString(from date: Date) -> String {
        let comps = Calendar.current.dateComponents([.year, .month, .day], from: date)
        return String(format: "%04d-%02d-%02d", comps.year ?? 1970, comps.month ?? 1, comps.day ?? 1)
    }

    private static func dailyWindow(
        now: Date,
        days: Int,
        dayCounts: [String: Int],
        dayChars: [String: Int]
    ) -> [DailyUsagePoint] {
        let cal = Calendar.current
        let today = cal.startOfDay(for: now)
        return (0..<days).compactMap { idx in
            let offset = -(days - 1 - idx)
            guard let day = cal.date(byAdding: .day, value: offset, to: today) else { return nil }
            let key = dateString(from: day)
            return DailyUsagePoint(date: key, count: dayCounts[key] ?? 0, chars: dayChars[key] ?? 0)
        }
    }

    private static func computeStreak(dayCounts: [String: Int], now: Date) -> Int {
        guard !dayCounts.isEmpty else { return 0 }
        let cal = Calendar.current
        var cursor = cal.startOfDay(for: now)
        if (dayCounts[dateString(from: cursor)] ?? 0) <= 0 {
            guard let yesterday = cal.date(byAdding: .day, value: -1, to: cursor),
                  (dayCounts[dateString(from: yesterday)] ?? 0) > 0 else {
                return 0
            }
            cursor = yesterday
        }
        var streak = 0
        while (dayCounts[dateString(from: cursor)] ?? 0) > 0 {
            streak += 1
            guard let prev = cal.date(byAdding: .day, value: -1, to: cursor) else { break }
            cursor = prev
        }
        return streak
    }
}

enum CacheStorageManager {
    static func clearableBytes() -> Int64 {
        let fm = FileManager.default
        // URLCache's disk storage lives inside the Caches directory, so walking
        // that directory already counts it; adding currentDiskUsage would double-count.
        var total: Int64 = 0
        if let cachesURL = fm.urls(for: .cachesDirectory, in: .userDomainMask).first {
            total += directorySize(at: cachesURL)
        }
        total += directorySize(at: fm.temporaryDirectory)
        return total
    }

    static func clearCaches() {
        URLCache.shared.removeAllCachedResponses()
        let fm = FileManager.default
        if let cachesURL = fm.urls(for: .cachesDirectory, in: .userDomainMask).first {
            removeContents(of: cachesURL)
        }
        removeContents(of: fm.temporaryDirectory)
    }

    static func formatBytes(_ bytes: Int64) -> String {
        if bytes <= 0 { return "0 B" }
        let kb: Double = 1024
        let mb = kb * 1024
        let gb = mb * 1024
        let val = Double(bytes)
        if val >= gb { return String(format: "%.2f GB", val / gb) }
        if val >= mb { return String(format: "%.1f MB", val / mb) }
        if val >= kb { return String(format: "%.1f KB", val / kb) }
        return "\(bytes) B"
    }

    private static func directorySize(at url: URL) -> Int64 {
        let fm = FileManager.default
        guard let enumerator = fm.enumerator(
            at: url,
            includingPropertiesForKeys: [.isRegularFileKey, .fileSizeKey],
            options: [.skipsHiddenFiles]
        ) else {
            return 0
        }
        var total: Int64 = 0
        for case let fileURL as URL in enumerator {
            guard let values = try? fileURL.resourceValues(forKeys: [.isRegularFileKey, .fileSizeKey]),
                  values.isRegularFile == true,
                  let size = values.fileSize else {
                continue
            }
            total += Int64(size)
        }
        return total
    }

    private static func removeContents(of dir: URL) {
        let fm = FileManager.default
        guard let items = try? fm.contentsOfDirectory(at: dir, includingPropertiesForKeys: nil) else {
            return
        }
        for item in items {
            try? fm.removeItem(at: item)
        }
    }
}
