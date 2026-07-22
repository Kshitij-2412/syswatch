package status

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/pterm/pterm"

	"github.com/Kshitij-2412/syswatch/internal/collector"
)

func Print() error {
	snapshot, err := collector.ReadSnapshot()
	if err != nil {
		return err
	}

	output, err := render(snapshot, false)
	if err != nil {
		return err
	}

	pterm.Println(output)
	return nil
}

func Watch(interval time.Duration) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	area, err := pterm.DefaultArea.Start()
	if err != nil {
		return err
	}
	defer area.Stop()

	for {
		snapshot, err := collector.ReadSnapshot()
		if err != nil {
			return err
		}

		output, err := render(snapshot, true)
		if err != nil {
			return err
		}
		area.Update(output)

		select {
		case <-ctx.Done():
			pterm.Println()
			pterm.Info.Println("stopped live status")
			return nil
		case <-time.After(interval):
		}
	}
}

func render(snapshot collector.Snapshot, live bool) (string, error) {
	title := "current system snapshot"
	if live {
		title = "live system snapshot · refresh 2s · press Ctrl+C to stop"
	}

	header := pterm.DefaultBox.
		WithTitle("syswatch status").
		WithTitleTopCenter().
		WithBoxStyle(pterm.NewStyle(pterm.FgCyan)).
		WithLeftPadding(2).
		WithRightPadding(2).
		Sprint(title)

	data := pterm.TableData{
		{"Metric", "Usage", "Details"},
		{"CPU", usageCell(snapshot.CPUPercent), "busy now"},
		{"Memory", usageCell(snapshot.MemoryPercent), fmt.Sprintf("%s / %s", formatBytes(snapshot.MemoryUsed), formatBytes(snapshot.MemoryTotal))},
		{"Disk " + snapshot.Disk.MountPoint, usageCell(snapshot.Disk.Percent), fmt.Sprintf("%s / %s", formatBytes(snapshot.Disk.Used), formatBytes(snapshot.Disk.Total))},
		{"Load 1 min", fmt.Sprintf("%.2f", snapshot.LoadAverage.OneMinute), fmt.Sprintf("avg last 1 min, %d CPUs", snapshot.LogicalCPUs)},
		{"Load 5 min", fmt.Sprintf("%.2f", snapshot.LoadAverage.FiveMinutes), fmt.Sprintf("avg last 5 min, %d CPUs", snapshot.LogicalCPUs)},
		{"Load 15 min", fmt.Sprintf("%.2f", snapshot.LoadAverage.FifteenMinutes), fmt.Sprintf("avg last 15 min, %d CPUs", snapshot.LogicalCPUs)},
		{"Uptime", formatDuration(snapshot.Uptime), "since restart"},
	}

	table, err := pterm.DefaultTable.WithHasHeader().WithBoxed().WithData(data).Srender()
	if err != nil {
		return "", err
	}

	return header + "\n\n" + table, nil
}

func usageCell(percent float64) string {
	return fmt.Sprintf("%s %s", colorForPercent(percent, bar(percent)), percentText(percent))
}

func percentText(percent float64) string {
	return fmt.Sprintf("%5.1f%%", percent)
}

func colorForPercent(percent float64, text string) string {
	style := pterm.NewStyle(pterm.FgGreen)
	if percent >= 85 {
		style = pterm.NewStyle(pterm.FgRed)
	} else if percent >= 70 {
		style = pterm.NewStyle(pterm.FgYellow)
	}
	return style.Sprint(text)
}

func formatBytes(bytes uint64) string {
	const gib = 1024 * 1024 * 1024
	return fmt.Sprintf("%.1f GiB", float64(bytes)/gib)
}

func bar(percent float64) string {
	const width = 12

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
