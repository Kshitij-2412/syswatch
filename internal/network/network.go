package network

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sort"
	"strings"
	"time"

	"github.com/pterm/pterm"
	gnet "github.com/shirou/gopsutil/v4/net"
)

type Options struct {
	Interface string
}

type row struct {
	name       string
	bytesRecv  uint64
	bytesSent  uint64
	packetsIn  uint64
	packetsOut uint64
	errorsIn   uint64
	errorsOut  uint64
	dropsIn    uint64
	dropsOut   uint64
	downRate   uint64
	upRate     uint64
}

func Print(options Options) error {
	output, err := renderTotals(options)
	if err != nil {
		return err
	}

	pterm.Println(output)
	return nil
}

func Watch(options Options, interval time.Duration) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	previous, err := collectRows(options)
	if err != nil {
		return err
	}

	area, err := pterm.DefaultArea.Start()
	if err != nil {
		return err
	}
	defer area.Stop()

	for {
		select {
		case <-ctx.Done():
			pterm.Println()
			pterm.Info.Println("stopped live network")
			return nil
		case <-time.After(interval):
		}

		current, err := collectRows(options)
		if err != nil {
			return err
		}

		output, err := renderRates(previous, current, interval)
		if err != nil {
			return err
		}
		area.Update(output)
		previous = current
	}
}

func renderTotals(options Options) (string, error) {
	rows, err := collectRows(options)
	if err != nil {
		return "", err
	}

	title := "network interface totals"
	if options.Interface != "" {
		title = "network totals for " + options.Interface
	}

	data := pterm.TableData{{"Interface", "Received", "Sent", "Packets In", "Packets Out", "Errors", "Drops"}}
	for _, row := range rows {
		data = append(data, []string{
			row.name,
			formatBytes(row.bytesRecv),
			formatBytes(row.bytesSent),
			formatCount(row.packetsIn),
			formatCount(row.packetsOut),
			formatCount(row.errorsIn + row.errorsOut),
			formatCount(row.dropsIn + row.dropsOut),
		})
	}

	return screen("syswatch network", title, data)
}

func renderRates(previous []row, current []row, interval time.Duration) (string, error) {
	previousByName := map[string]row{}
	for _, row := range previous {
		previousByName[row.name] = row
	}

	seconds := interval.Seconds()
	if seconds <= 0 {
		seconds = 1
	}

	rows := make([]row, 0, len(current))
	for _, row := range current {
		prev, ok := previousByName[row.name]
		if ok {
			row.downRate = rate(prev.bytesRecv, row.bytesRecv, seconds)
			row.upRate = rate(prev.bytesSent, row.bytesSent, seconds)
		}
		rows = append(rows, row)
	}

	sort.Slice(rows, func(i, j int) bool {
		return rows[i].downRate+rows[i].upRate > rows[j].downRate+rows[j].upRate
	})

	data := pterm.TableData{{"Interface", "Down/s", "Up/s", "Packets In", "Packets Out", "Errors", "Drops"}}
	for _, row := range rows {
		data = append(data, []string{
			row.name,
			formatBytes(row.downRate) + "/s",
			formatBytes(row.upRate) + "/s",
			formatCount(row.packetsIn),
			formatCount(row.packetsOut),
			formatCount(row.errorsIn + row.errorsOut),
			formatCount(row.dropsIn + row.dropsOut),
		})
	}

	return screen("syswatch network", "live throughput · refresh 2s · press Ctrl+C to stop", data)
}

func screen(title string, subtitle string, data pterm.TableData) (string, error) {
	header := pterm.DefaultBox.
		WithTitle(title).
		WithTitleTopCenter().
		WithBoxStyle(pterm.NewStyle(pterm.FgCyan)).
		WithLeftPadding(2).
		WithRightPadding(2).
		Sprint(subtitle)

	table, err := pterm.DefaultTable.WithHasHeader().WithBoxed().WithData(data).Srender()
	if err != nil {
		return "", err
	}

	return header + "\n\n" + table, nil
}

func collectRows(options Options) ([]row, error) {
	counters, err := gnet.IOCounters(true)
	if err != nil {
		return nil, err
	}

	rows := make([]row, 0, len(counters))
	for _, counter := range counters {
		name := strings.TrimSpace(counter.Name)
		if name == "" {
			continue
		}
		if options.Interface != "" && name != options.Interface {
			continue
		}
		if options.Interface == "" && counter.BytesRecv == 0 && counter.BytesSent == 0 {
			continue
		}

		rows = append(rows, row{
			name:       name,
			bytesRecv:  counter.BytesRecv,
			bytesSent:  counter.BytesSent,
			packetsIn:  counter.PacketsRecv,
			packetsOut: counter.PacketsSent,
			errorsIn:   counter.Errin,
			errorsOut:  counter.Errout,
			dropsIn:    counter.Dropin,
			dropsOut:   counter.Dropout,
		})
	}

	sort.Slice(rows, func(i, j int) bool {
		return rows[i].bytesRecv+rows[i].bytesSent > rows[j].bytesRecv+rows[j].bytesSent
	})

	if options.Interface != "" && len(rows) == 0 {
		return nil, fmt.Errorf("network interface %q was not found", options.Interface)
	}

	return rows, nil
}

func rate(previous uint64, current uint64, seconds float64) uint64 {
	if current < previous {
		return 0
	}
	return uint64(float64(current-previous) / seconds)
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

func formatCount(value uint64) string {
	const (
		thousand = 1000
		million  = 1000 * thousand
		billion  = 1000 * million
	)

	switch {
	case value >= billion:
		return fmt.Sprintf("%.1fB", float64(value)/billion)
	case value >= million:
		return fmt.Sprintf("%.1fM", float64(value)/million)
	case value >= thousand:
		return fmt.Sprintf("%.1fK", float64(value)/thousand)
	default:
		return fmt.Sprintf("%d", value)
	}
}
