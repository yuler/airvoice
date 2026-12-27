package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/yuler/airvoice/cli/history"
	"github.com/yuler/airvoice/cli/upgrade"
)

func runStats(args []string) int {
	return runStatsWithIO(args, history.DefaultPath(), os.Stdout, os.Stderr)
}

func runStatsWithIO(args []string, dbPath string, out, errOut io.Writer) int {
	var (
		days   int
		asJSON bool
		reset  bool
	)
	fs := flag.NewFlagSet("airvoice stats", flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.Usage = func() {
		fmt.Fprintf(errOut, "Usage:\n  airvoice stats [--days 7|30] [--json] [--reset]\n")
	}
	fs.IntVar(&days, "days", 7, "trend window in days (7 or 30)")
	fs.BoolVar(&asJSON, "json", false, "output stats as JSON")
	fs.BoolVar(&reset, "reset", false, "reset all usage statistics")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if fs.NArg() > 0 {
		fs.Usage()
		return 1
	}
	if days != 7 && days != 30 {
		fmt.Fprintf(errOut, "Error: --days must be 7 or 30\n")
		return 1
	}

	store, err := history.Open(dbPath)
	if err != nil {
		fmt.Fprintf(errOut, "Error opening history store: %v\n", err)
		return 1
	}
	defer store.Close()

	if reset {
		if err := store.ResetStats(); err != nil {
			fmt.Fprintf(errOut, "Error resetting stats: %v\n", err)
			return 1
		}
		fmt.Fprintln(out, "Usage statistics reset.")
		return 0
	}

	summary, err := store.Stats(time.Now())
	if err != nil {
		fmt.Fprintf(errOut, "Error computing stats: %v\n", err)
		return 1
	}

	if asJSON {
		data, err := json.MarshalIndent(summary, "", "  ")
		if err != nil {
			fmt.Fprintf(errOut, "Error encoding JSON: %v\n", err)
			return 1
		}
		fmt.Fprintln(out, string(data))
		return 0
	}

	printStatsSummary(out, summary, days)
	return 0
}

func printStatsSummary(out io.Writer, s history.StatsSummary, days int) {
	fmt.Fprintf(out, "Airvoice Usage Stats\n")
	fmt.Fprintf(out, "  Total sends:  %d\n", s.TotalCount)
	fmt.Fprintf(out, "  Total chars:  %d\n", s.TotalChars)
	fmt.Fprintf(out, "  Active days:  %d\n", s.ActiveDays)
	fmt.Fprintf(out, "  Streak:       %d day(s)\n", s.CurrentStreak)
	if s.PeakHour >= 0 {
		fmt.Fprintf(out, "  Peak hour:    %02d:00 - %02d:59\n", s.PeakHour, s.PeakHour)
	} else {
		fmt.Fprintf(out, "  Peak hour:    -\n")
	}

	series := s.Daily7
	if days == 30 {
		series = s.Daily30
	}
	var maxDaily int64
	for _, d := range series {
		if d.Count > maxDaily {
			maxDaily = d.Count
		}
	}
	fmt.Fprintf(out, "\nLast %d days:\n", days)
	for _, d := range series {
		bar := asciiBar(d.Count, maxDaily, 20)
		fmt.Fprintf(out, "  %s  %-20s  %d\n", d.Date[5:], bar, d.Count)
	}

	if len(s.Devices) > 0 {
		fmt.Fprintf(out, "\nDevices:\n")
		for _, dev := range s.Devices {
			pct := 0.0
			if s.TotalCount > 0 {
				pct = float64(dev.Count) * 100 / float64(s.TotalCount)
			}
			fmt.Fprintf(out, "  %-18s  %4d (%4.1f%%)  %d chars\n", dev.Device, dev.Count, pct, dev.Chars)
		}
	}
}

func asciiBar(val, maxVal int64, width int) string {
	if val <= 0 || maxVal <= 0 || width <= 0 {
		return ""
	}
	n := int((val*int64(width) + maxVal - 1) / maxVal)
	if n < 1 {
		n = 1
	}
	if n > width {
		n = width
	}
	return strings.Repeat("#", n)
}

func runHistory(args []string) int {
	return runHistoryWithIO(args, history.DefaultPath(), upgrade.CachePath(), os.Stdout, os.Stderr)
}

func runHistoryWithIO(args []string, dbPath, cachePath string, out, errOut io.Writer) int {
	if len(args) == 0 || args[0] == "status" {
		store, err := history.Open(dbPath)
		if err != nil {
			fmt.Fprintf(errOut, "Error opening history store: %v\n", err)
			return 1
		}
		defer store.Close()
		total := store.ClearableBytes() + history.FileSize(cachePath)
		fmt.Fprintf(out, "Clearable storage: %s\n", history.FormatBytes(total))
		return 0
	}
	if args[0] == "clear" && len(args) == 1 {
		store, err := history.Open(dbPath)
		if err != nil {
			fmt.Fprintf(errOut, "Error opening history store: %v\n", err)
			return 1
		}
		defer store.Close()

		before := store.ClearableBytes() + history.FileSize(cachePath)
		if err := store.Clear(); err != nil {
			fmt.Fprintf(errOut, "Error clearing history: %v\n", err)
			return 1
		}
		if cachePath != "" {
			_ = os.Remove(cachePath)
		}
		fmt.Fprintf(out, "Cleared history and cache (%s freed). Usage stats preserved.\n", history.FormatBytes(before))
		return 0
	}

	fmt.Fprintf(errOut, "Usage:\n  airvoice history [status|clear]\n")
	return 1
}
