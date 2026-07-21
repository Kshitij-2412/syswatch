package status

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"syswatch/internal/collector"
)

const (
	colorReset = "\033[0m"
	colorBold  = "\033[1m"
	colorDim   = "\033[2m"
	colorGreen = "\033[32m"
	colorAmber = "\033[33m"
	colorRed   = "\033[31m"
	colorCyan  = "\033[36m"
)

func Print() error {
	snapshot, err := collector.ReadSnapshot()
	if err != nil {
		if errors.Is(err, collector.ErrUnsupportedOS) {
			return errors.New("syswatch currently supports Linux and macOS")
		}
		return err
	}

	fmt.Println(colorBold + "syswatch status" + colorReset)
	fmt.Println("┌──────────────┬────────────────────────┬──────────────────────────┐")
	fmt.Println("│ Metric       │ Usage                  │ Details                  │")
	fmt.Println("├──────────────┼────────────────────────┼──────────────────────────┤")
	fmt.Printf("│ %-12s │ %s │ %-24s │\n", "CPU", usageCell(snapshot.CPUPercent), "busy now")
	fmt.Printf("│ %-12s │ %s │ %-24s │\n", "Memory", usageCell(snapshot.MemoryPercent), memoryDetail(snapshot))
	fmt.Println("├──────────────┼────────────────────────┼──────────────────────────┤")
	fmt.Printf("│ %-12s │ %-22s │ %-24s │\n", "Load 1 min", loadPart(snapshot.LoadAverage, 0), loadDetail(snapshot, "avg last 1 min"))
	fmt.Printf("│ %-12s │ %-22s │ %-24s │\n", "Load 5 min", loadPart(snapshot.LoadAverage, 1), loadDetail(snapshot, "avg last 5 min"))
	fmt.Printf("│ %-12s │ %-22s │ %-24s │\n", "Load 15 min", loadPart(snapshot.LoadAverage, 2), loadDetail(snapshot, "avg last 15 min"))
	fmt.Printf("│ %-12s │ %-22s │ %-24s │\n", "Uptime", formatDuration(snapshot.Uptime), "since restart")
	fmt.Println("└──────────────┴────────────────────────┴──────────────────────────┘")

	return nil
}

func usageCell(percent float64) string {
	return fmt.Sprintf("%s %s     ", colorForPercent(percent, bar(percent)), percentText(percent))
}

func percentText(percent float64) string {
	return fmt.Sprintf("%5.1f%%", percent)
}

func memoryDetail(snapshot collector.Snapshot) string {
	return fmt.Sprintf("%s / %s", formatBytes(snapshot.MemoryUsed), formatBytes(snapshot.MemoryTotal))
}

func loadPart(loadAverage string, index int) string {
	parts := strings.Fields(loadAverage)
	if index >= len(parts) {
		return "-"
	}
	return parts[index]
}

func loadDetail(snapshot collector.Snapshot, label string) string {
	return fmt.Sprintf("%s, %d CPUs", label, snapshot.LogicalCPUs)
}

func colorForPercent(percent float64, text string) string {
	color := colorGreen
	if percent >= 85 {
		color = colorRed
	} else if percent >= 70 {
		color = colorAmber
	}
	return color + text + colorReset
}

func formatBytes(bytes uint64) string {
	const gib = 1024 * 1024 * 1024
	return fmt.Sprintf("%.1f GiB", float64(bytes)/gib)
}

func bar(percent float64) string {
	const width = 10

	filled := int(percent / 100 * width)
	if filled < 0 {
		filled = 0
	}
	if filled > width {
		filled = width
	}

	result := ""
	for i := 0; i < width; i++ {
		if i < filled {
			result += "█"
		} else {
			result += "░"
		}
	}

	return result
}

func formatDuration(duration time.Duration) string {
	totalSeconds := int64(duration.Seconds())
	days := totalSeconds / 86400
	hours := totalSeconds % 86400 / 3600
	minutes := totalSeconds % 3600 / 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}
