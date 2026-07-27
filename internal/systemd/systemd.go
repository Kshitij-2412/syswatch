package systemd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/pterm/pterm"
)

var (
	ErrUnsupportedOS      = errors.New("systemd checks are only available on Linux")
	ErrSystemctlNotFound  = errors.New("systemctl command was not found")
	ErrSystemdUnavailable = errors.New("systemd is not reachable; this Linux environment may use another init system, WSL without systemd, or a container")
)

type Options struct {
	FailedOnly bool
	Limit      int
}

type serviceRow struct {
	unit        string
	load        string
	active      string
	sub         string
	description string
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
			pterm.Info.Println("stopped live systemd")
			return nil
		case <-time.After(interval):
		}
	}
}

func render(options Options, live bool) (string, error) {
	if options.Limit <= 0 {
		options.Limit = 20
	}

	state, err := systemState()
	if err != nil {
		return "", err
	}

	rows, err := collectRows(options)
	if err != nil {
		return "", err
	}

	sortRows(rows)
	shownRows := rows
	if len(shownRows) > options.Limit {
		shownRows = shownRows[:options.Limit]
	}

	title := fmt.Sprintf("system state: %s · showing %d of %d services", state, len(shownRows), len(rows))
	if options.FailedOnly {
		title = fmt.Sprintf("system state: %s · failed services", state)
	}
	if live {
		title += " · refresh 2s · press Ctrl+C to stop"
	}

	data := pterm.TableData{{"Service", "Load", "State", "Detail", "Description"}}
	for _, row := range shownRows {
		data = append(data, []string{
			trim(row.unit, 36),
			emptyDash(row.load),
			formatActive(row.active),
			emptyDash(row.sub),
			trim(emptyDash(row.description), 48),
		})
	}

	if len(rows) == 0 {
		message := "no services found"
		if options.FailedOnly {
			message = "no failed services found"
		}
		data = append(data, []string{message, "-", "-", "-", "-"})
	}

	header := pterm.DefaultBox.
		WithTitle("syswatch systemd").
		WithTitleTopCenter().
		WithBoxStyle(pterm.NewStyle(pterm.FgCyan)).
		WithLeftPadding(2).
		WithRightPadding(2).
		Sprint(title)

	table, err := pterm.DefaultTable.WithHasHeader().WithBoxed().WithData(data).Srender()
	if err != nil {
		return "", err
	}

	output := header + "\n\n" + table
	output += "\n\n" + pterm.Info.Sprint("reads systemctl service state; no root is requested by syswatch")
	return output, nil
}

func systemState() (string, error) {
	output, err := runSystemctl("is-system-running", "--no-pager")
	state := strings.TrimSpace(string(output))
	if state == "" {
		state = "unknown"
	}
	if err != nil {
		if errors.Is(err, ErrUnsupportedOS) || errors.Is(err, ErrSystemctlNotFound) {
			return "", err
		}
		if looksLikeSystemdUnavailable(state) {
			return "", ErrSystemdUnavailable
		}
	}
	return state, nil
}

func collectRows(options Options) ([]serviceRow, error) {
	args := []string{"list-units", "--type=service", "--all", "--no-legend", "--no-pager", "--plain"}
	if options.FailedOnly {
		args = append(args, "--state=failed")
	}

	output, err := runSystemctl(args...)
	message := strings.TrimSpace(string(output))
	if err != nil {
		if errors.Is(err, ErrUnsupportedOS) || errors.Is(err, ErrSystemctlNotFound) {
			return nil, err
		}
		if looksLikeSystemdUnavailable(message) {
			return nil, ErrSystemdUnavailable
		}
		if message == "" {
			message = err.Error()
		}
		return nil, fmt.Errorf("systemctl list-units failed: %s", message)
	}

	rows := []serviceRow{}
	for _, line := range strings.Split(string(output), "\n") {
		row, ok := parseServiceLine(line)
		if !ok {
			continue
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func runSystemctl(args ...string) ([]byte, error) {
	if runtime.GOOS != "linux" {
		return nil, ErrUnsupportedOS
	}
	if _, err := exec.LookPath("systemctl"); err != nil {
		return nil, ErrSystemctlNotFound
	}

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "systemctl", args...)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return output.Bytes(), errors.New("systemctl timed out")
	}
	return output.Bytes(), err
}

func parseServiceLine(line string) (serviceRow, bool) {
	line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "●"))
	if line == "" {
		return serviceRow{}, false
	}

	fields := strings.Fields(line)
	if len(fields) < 4 || !strings.HasSuffix(fields[0], ".service") {
		return serviceRow{}, false
	}

	description := "-"
	if len(fields) > 4 {
		description = strings.Join(fields[4:], " ")
	}

	return serviceRow{
		unit:        fields[0],
		load:        fields[1],
		active:      fields[2],
		sub:         fields[3],
		description: description,
	}, true
}

func sortRows(rows []serviceRow) {
	sort.Slice(rows, func(i, j int) bool {
		leftRank := stateRank(rows[i].active)
		rightRank := stateRank(rows[j].active)
		if leftRank == rightRank {
			return rows[i].unit < rows[j].unit
		}
		return leftRank < rightRank
	})
}

func stateRank(state string) int {
	switch state {
	case "failed":
		return 0
	case "activating", "deactivating", "reloading":
		return 1
	case "active":
		return 2
	case "inactive":
		return 3
	default:
		return 4
	}
}

func formatActive(state string) string {
	switch state {
	case "failed":
		return pterm.Red(state)
	case "active":
		return pterm.Green(state)
	case "activating", "deactivating", "reloading":
		return pterm.Yellow(state)
	case "inactive":
		return pterm.Gray(state)
	default:
		return emptyDash(state)
	}
}

func looksLikeSystemdUnavailable(message string) bool {
	lower := strings.ToLower(message)
	return strings.Contains(lower, "system has not been booted with systemd") ||
		strings.Contains(lower, "failed to connect to bus") ||
		strings.Contains(lower, "host is down") ||
		strings.Contains(lower, "no such file or directory")
}

func emptyDash(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "-"
	}
	return value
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
