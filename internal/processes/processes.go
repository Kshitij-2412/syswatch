package processes

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/pterm/pterm"
	goprocess "github.com/shirou/gopsutil/v4/process"
)

type Options struct {
	SortBy string
	Limit  int
}

type row struct {
	pid        int32
	name       string
	username   string
	cpuPercent float64
	memory     uint64
	memoryPct  float32
}

func Print(options Options) error {
	output, err := render(options, false)
	if err != nil {
		return err
	}

	pterm.Println(output)
	return nil
}

func Watch(options Options, interval time.Duration) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	area, err := pterm.DefaultArea.Start()
	if err != nil {
		return err
	}
	defer area.Stop()

	for {
		output, err := render(options, true)
		if err != nil {
			return err
		}
		area.Update(output)

		select {
		case <-ctx.Done():
			pterm.Println()
			pterm.Info.Println("stopped live processes")
			return nil
		case <-time.After(interval):
		}
	}
}

func render(options Options, live bool) (string, error) {
	if options.SortBy == "" {
		options.SortBy = "memory"
	}
	if options.Limit <= 0 {
		options.Limit = 10
	}

	rows, err := collectRows()
	if err != nil {
		return "", err
	}

	sortRows(rows, options.SortBy)
	if len(rows) > options.Limit {
		rows = rows[:options.Limit]
	}

	title := fmt.Sprintf("top %d processes by %s", len(rows), options.SortBy)
	if live {
		title = fmt.Sprintf("top %d processes by %s · refresh 2s · press Ctrl+C to stop", len(rows), options.SortBy)
	}

	header := pterm.DefaultBox.
		WithTitle("syswatch processes").
		WithTitleTopCenter().
		WithBoxStyle(pterm.NewStyle(pterm.FgCyan)).
		WithLeftPadding(2).
		WithRightPadding(2).
		Sprint(title)

	data := pterm.TableData{{"PID", "Name", "CPU", "Memory", "User"}}
	for _, row := range rows {
		data = append(data, []string{
			strconv.Itoa(int(row.pid)),
			trim(row.name, 24),
			fmt.Sprintf("%.1f%%", row.cpuPercent),
			fmt.Sprintf("%s (%.1f%%)", formatBytes(row.memory), row.memoryPct),
			trim(row.username, 18),
		})
	}

	table, err := pterm.DefaultTable.WithHasHeader().WithBoxed().WithData(data).Srender()
	if err != nil {
		return "", err
	}

	output := header + "\n\n" + table
	if options.SortBy == "cpu" {
		output += "\n\n" + pterm.Info.Sprint("process CPU can exceed 100% when multiple CPU threads are active")
	}

	return output, nil
}

func collectRows() ([]row, error) {
	processes, err := goprocess.Processes()
	if err != nil {
		return nil, err
	}

	rows := make([]row, 0, len(processes))
	for _, proc := range processes {
		name, err := proc.Name()
		if err != nil || name == "" {
			continue
		}

		memoryInfo, err := proc.MemoryInfo()
		if err != nil || memoryInfo == nil {
			continue
		}

		memoryPct, _ := proc.MemoryPercent()
		cpuPercent, _ := proc.CPUPercent()
		username, _ := proc.Username()
		if username == "" {
			username = "-"
		}

		rows = append(rows, row{
			pid:        proc.Pid,
			name:       name,
			username:   username,
			cpuPercent: cpuPercent,
			memory:     memoryInfo.RSS,
			memoryPct:  memoryPct,
		})
	}

	return rows, nil
}

func sortRows(rows []row, sortBy string) {
	sort.Slice(rows, func(i, j int) bool {
		switch sortBy {
		case "cpu":
			if rows[i].cpuPercent == rows[j].cpuPercent {
				return rows[i].memory > rows[j].memory
			}
			return rows[i].cpuPercent > rows[j].cpuPercent
		default:
			if rows[i].memory == rows[j].memory {
				return rows[i].cpuPercent > rows[j].cpuPercent
			}
			return rows[i].memory > rows[j].memory
		}
	})
}

func formatBytes(bytes uint64) string {
	const (
		kib = 1024
		mib = 1024 * kib
		gib = 1024 * mib
	)

	switch {
	case bytes >= gib:
		return fmt.Sprintf("%.1f GiB", float64(bytes)/gib)
	case bytes >= mib:
		return fmt.Sprintf("%.1f MiB", float64(bytes)/mib)
	case bytes >= kib:
		return fmt.Sprintf("%.1f KiB", float64(bytes)/kib)
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func trim(value string, max int) string {
	value = strings.TrimSpace(value)
	if len(value) <= max {
		return value
	}
	if max <= 1 {
		return value[:max]
	}
	return value[:max-1] + "…"
}
