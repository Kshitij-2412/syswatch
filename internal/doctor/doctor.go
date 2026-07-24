package doctor

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/pterm/pterm"

	"github.com/Kshitij-2412/syswatch/internal/collector"
)

type Level string

const (
	LevelOK       Level = "OK"
	LevelWarning  Level = "WARNING"
	LevelCritical Level = "CRITICAL"
	LevelUnknown  Level = "UNKNOWN"
)

type Signal struct {
	Area   string
	Level  Level
	Metric string
	Reason string
	Action string
}

func Print() error {
	output, err := render(false)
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
		output, err := render(true)
		if err != nil {
			return err
		}
		area.Update(output)

		select {
		case <-ctx.Done():
			pterm.Println()
			pterm.Info.Println("stopped live doctor")
			return nil
		case <-time.After(interval):
		}
	}
}

func render(live bool) (string, error) {
	snapshot, err := collector.ReadSnapshot()
	if err != nil {
		return "", err
	}

	signals := Evaluate(snapshot)
	title := summary(signals)
	if live {
		title += " · refresh 2s · press Ctrl+C to stop"
	}

	header := pterm.DefaultBox.
		WithTitle("syswatch doctor").
		WithTitleTopCenter().
		WithBoxStyle(pterm.NewStyle(pterm.FgCyan)).
		WithLeftPadding(2).
		WithRightPadding(2).
		Sprint(title)

	data := pterm.TableData{{"Area", "State", "Metric", "Reason", "Next step"}}
	for _, signal := range signals {
		data = append(data, []string{
			signal.Area,
			levelText(signal.Level),
			signal.Metric,
			signal.Reason,
			signal.Action,
		})
	}

	table, err := pterm.DefaultTable.WithHasHeader().WithBoxed().WithData(data).Srender()
	if err != nil {
		return "", err
	}

	return header + "\n\n" + table + "\n\n" + pterm.Gray("States follow Nagios-style OK/WARNING/CRITICAL naming; thresholds are syswatch defaults."), nil
}

func Evaluate(snapshot collector.Snapshot) []Signal {
	return []Signal{
		evaluateCPU(snapshot),
		evaluateMemory(snapshot),
		evaluateDisk(snapshot),
		evaluateLoad(snapshot),
	}
}

func evaluateCPU(snapshot collector.Snapshot) Signal {
	percent := snapshot.CPUPercent
	signal := percentSignal("CPU", percent, 70, 90)
	signal.Metric = fmt.Sprintf("%.1f%% busy", percent)
	signal.Action = "syswatch processes --sort cpu"

	switch signal.Level {
	case LevelCritical:
		signal.Reason = "CPU is saturated right now"
	case LevelWarning:
		signal.Reason = "CPU activity is high"
	default:
		signal.Reason = "CPU has headroom"
		signal.Action = "no action needed"
	}

	return signal
}

func evaluateMemory(snapshot collector.Snapshot) Signal {
	percent := snapshot.MemoryPercent
	signal := percentSignal("Memory", percent, 75, 90)
	signal.Metric = fmt.Sprintf("%.1f%% used", percent)
	signal.Action = "syswatch processes --sort memory"

	switch signal.Level {
	case LevelCritical:
		signal.Reason = "memory usage is near the limit"
	case LevelWarning:
		signal.Reason = "memory usage is elevated"
	default:
		signal.Reason = "memory has headroom"
		signal.Action = "no action needed"
	}

	return signal
}

func evaluateDisk(snapshot collector.Snapshot) Signal {
	percent := snapshot.Disk.Percent
	signal := percentSignal("Disk "+snapshot.Disk.MountPoint, percent, 80, 90)
	signal.Metric = fmt.Sprintf("%.1f%% used", percent)
	signal.Action = "check large files or old logs"

	switch signal.Level {
	case LevelCritical:
		signal.Reason = "filesystem is close to full"
	case LevelWarning:
		signal.Reason = "filesystem usage is high"
	default:
		signal.Reason = "filesystem has free space"
		signal.Action = "no action needed"
	}

	return signal
}

func evaluateLoad(snapshot collector.Snapshot) Signal {
	cpuCount := float64(snapshot.LogicalCPUs)
	if cpuCount <= 0 {
		return Signal{Area: "Load", Level: LevelUnknown, Metric: "unknown", Reason: "CPU count unavailable", Action: "run syswatch status"}
	}

	loadPercent := snapshot.LoadAverage.OneMinute / cpuCount * 100
	signal := percentSignal("Load", loadPercent, 70, 100)
	signal.Metric = fmt.Sprintf("%.2f on %d CPUs", snapshot.LoadAverage.OneMinute, snapshot.LogicalCPUs)
	signal.Action = "syswatch processes --sort cpu"

	switch signal.Level {
	case LevelCritical:
		signal.Reason = "1-minute load is at or above CPU capacity"
	case LevelWarning:
		signal.Reason = "1-minute load is getting close to CPU capacity"
	default:
		signal.Reason = "load is below CPU capacity"
		signal.Action = "no action needed"
	}

	return signal
}

func percentSignal(area string, value float64, warning float64, critical float64) Signal {
	level := LevelOK
	if value >= critical {
		level = LevelCritical
	} else if value >= warning {
		level = LevelWarning
	}

	return Signal{Area: area, Level: level}
}

func summary(signals []Signal) string {
	critical := 0
	warning := 0
	unknown := 0

	for _, signal := range signals {
		switch signal.Level {
		case LevelCritical:
			critical++
		case LevelWarning:
			warning++
		case LevelUnknown:
			unknown++
		}
	}

	if critical == 0 && warning == 0 && unknown == 0 {
		return "all checks look OK"
	}

	return fmt.Sprintf("%d critical · %d warning · %d unknown", critical, warning, unknown)
}

func levelText(level Level) string {
	switch level {
	case LevelCritical:
		return pterm.NewStyle(pterm.FgRed).Sprint(string(level))
	case LevelWarning:
		return pterm.NewStyle(pterm.FgYellow).Sprint(string(level))
	case LevelUnknown:
		return pterm.NewStyle(pterm.FgLightWhite).Sprint(string(level))
	default:
		return pterm.NewStyle(pterm.FgGreen).Sprint(string(level))
	}
}
