package history

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// DailyStat holds aggregated usage for a single local calendar day (YYYY-MM-DD).
type DailyStat struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
	Chars int64  `json:"chars"`
}

// DeviceStat holds aggregated usage for a single sending device or host.
type DeviceStat struct {
	Device string `json:"device"`
	Count  int64  `json:"count"`
	Chars  int64  `json:"chars"`
}

// StatsSummary is the full usage statistics snapshot returned by Store.Stats.
type StatsSummary struct {
	TotalCount    int64        `json:"totalCount"`
	TotalChars    int64        `json:"totalChars"`
	ActiveDays    int          `json:"activeDays"`
	CurrentStreak int          `json:"currentStreak"`
	PeakHour      int          `json:"peakHour"`
	Daily7        []DailyStat  `json:"daily7"`
	Daily30       []DailyStat  `json:"daily30"`
	Hourly        [24]int64    `json:"hourly"`
	Devices       []DeviceStat `json:"devices"`
}

func normalizeDevice(device string) string {
	d := strings.TrimSpace(device)
	if d == "" {
		return "Unknown"
	}
	return d
}

// CountChars returns the number of Unicode characters in content after trimming
// leading and trailing whitespace.
func CountChars(content string) int64 {
	return int64(utf8.RuneCountInString(strings.TrimSpace(content)))
}

// Stats computes usage statistics anchored at now (converted to local time).
func (s *Store) Stats(now time.Time) (StatsSummary, error) {
	localNow := now.Local()
	summary := StatsSummary{
		PeakHour: -1,
		Daily7:   emptyDailyWindow(localNow, 7),
		Daily30:  emptyDailyWindow(localNow, 30),
		Devices:  []DeviceStat{},
	}
	if s == nil || s.db == nil {
		return summary, nil
	}

	rows, err := s.db.Query("SELECT date, hour, device, count, chars FROM usage_stats")
	if err != nil {
		return summary, err
	}
	defer rows.Close()

	dayCounts := make(map[string]int64)
	dayChars := make(map[string]int64)
	deviceMap := make(map[string]*DeviceStat)

	for rows.Next() {
		var (
			date   string
			hour   int
			device string
			count  int64
			chars  int64
		)
		if err := rows.Scan(&date, &hour, &device, &count, &chars); err != nil {
			return summary, err
		}
		if count <= 0 {
			continue
		}
		summary.TotalCount += count
		summary.TotalChars += chars
		dayCounts[date] += count
		dayChars[date] += chars
		if hour >= 0 && hour < 24 {
			summary.Hourly[hour] += count
		}
		dev := normalizeDevice(device)
		ds, ok := deviceMap[dev]
		if !ok {
			ds = &DeviceStat{Device: dev}
			deviceMap[dev] = ds
		}
		ds.Count += count
		ds.Chars += chars
	}
	if err := rows.Err(); err != nil {
		return summary, err
	}

	summary.ActiveDays = len(dayCounts)
	summary.CurrentStreak = computeStreak(dayCounts, localNow)

	var maxHourCount int64
	for h, c := range summary.Hourly {
		if c > maxHourCount {
			maxHourCount = c
			summary.PeakHour = h
		}
	}

	for i := range summary.Daily7 {
		d := summary.Daily7[i].Date
		summary.Daily7[i].Count = dayCounts[d]
		summary.Daily7[i].Chars = dayChars[d]
	}
	for i := range summary.Daily30 {
		d := summary.Daily30[i].Date
		summary.Daily30[i].Count = dayCounts[d]
		summary.Daily30[i].Chars = dayChars[d]
	}

	devices := make([]DeviceStat, 0, len(deviceMap))
	for _, ds := range deviceMap {
		devices = append(devices, *ds)
	}
	sort.Slice(devices, func(i, j int) bool {
		if devices[i].Count != devices[j].Count {
			return devices[i].Count > devices[j].Count
		}
		return devices[i].Device < devices[j].Device
	})
	summary.Devices = devices

	return summary, nil
}

func emptyDailyWindow(localNow time.Time, days int) []DailyStat {
	out := make([]DailyStat, days)
	base := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, localNow.Location())
	for i := 0; i < days; i++ {
		d := base.AddDate(0, 0, -(days - 1 - i))
		out[i] = DailyStat{Date: d.Format("2006-01-02")}
	}
	return out
}

func computeStreak(dayCounts map[string]int64, localNow time.Time) int {
	if len(dayCounts) == 0 {
		return 0
	}
	cursor := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, localNow.Location())
	if dayCounts[cursor.Format("2006-01-02")] <= 0 {
		cursor = cursor.AddDate(0, 0, -1)
		if dayCounts[cursor.Format("2006-01-02")] <= 0 {
			return 0
		}
	}
	streak := 0
	for dayCounts[cursor.Format("2006-01-02")] > 0 {
		streak++
		cursor = cursor.AddDate(0, 0, -1)
	}
	return streak
}

// ClearableBytes returns the disk bytes occupied by clearable history data.
// When the history table is empty, it returns 0 so the UI reflects a clean state
// even though SQLite retains minimal schema pages for usage_stats.
func (s *Store) ClearableBytes() int64 {
	if s == nil || s.db == nil || s.dbPath == "" {
		return 0
	}
	var count int64
	if err := s.db.QueryRow("SELECT COUNT(*) FROM history").Scan(&count); err != nil || count == 0 {
		return 0
	}
	return fileSizeSum(s.dbPath, s.dbPath+"-wal", s.dbPath+"-shm")
}

// FileSize returns the size in bytes of path, or 0 if it does not exist.
func FileSize(path string) int64 {
	if path == "" {
		return 0
	}
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return 0
	}
	return info.Size()
}

func fileSizeSum(paths ...string) int64 {
	var total int64
	for _, p := range paths {
		total += FileSize(p)
	}
	return total
}

// FormatBytes formats a byte count into a human-readable string (B, KB, MB, GB).
func FormatBytes(bytes int64) string {
	if bytes <= 0 {
		return "0 B"
	}
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case bytes >= gb:
		return fmt.Sprintf("%.2f GB", float64(bytes)/float64(gb))
	case bytes >= mb:
		return fmt.Sprintf("%.1f MB", float64(bytes)/float64(mb))
	case bytes >= kb:
		return fmt.Sprintf("%.1f KB", float64(bytes)/float64(kb))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}
