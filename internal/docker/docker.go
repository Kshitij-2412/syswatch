package docker

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/pterm/pterm"
)

var ErrDockerNotFound = errors.New("docker command was not found")

type Options struct {
	SortBy string
	Limit  int
}

type statsRow struct {
	ID       string `json:"ID"`
	Name     string `json:"Name"`
	CPUPerc  string `json:"CPUPerc"`
	MemUsage string `json:"MemUsage"`
	MemPerc  string `json:"MemPerc"`
	NetIO    string `json:"NetIO"`
	BlockIO  string `json:"BlockIO"`
	PIDs     string `json:"PIDs"`
}

type row struct {
	id      string
	name    string
	cpuText string
	cpuPct  float64
	memText string
	memPct  float64
	netIO   string
	blockIO string
	pids    string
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
			pterm.Info.Println("stopped live docker")
			return nil
		case <-time.After(interval):
		}
	}
}

func render(options Options, live bool) (string, error) {
	if options.SortBy == "" {
		options.SortBy = "cpu"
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

	title := fmt.Sprintf("running containers by %s", options.SortBy)
	if live {
		title = fmt.Sprintf("running containers by %s · refresh 2s · press Ctrl+C to stop", options.SortBy)
	}

	data := pterm.TableData{{"Container", "CPU", "Memory", "Net I/O", "Block I/O", "PIDs"}}
	for _, row := range rows {
		data = append(data, []string{
			trim(row.name, 28),
			row.cpuText,
			fmt.Sprintf("%s (%s)", row.memText, row.memPercentText()),
			row.netIO,
			row.blockIO,
			row.pids,
		})
	}

	if len(rows) == 0 {
		data = append(data, []string{"no running containers", "-", "-", "-", "-", "-"})
	}

	header := pterm.DefaultBox.
		WithTitle("syswatch docker").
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
	output += "\n\n" + pterm.Info.Sprint("uses Docker CLI stats; no root is requested by syswatch")
	return output, nil
}

func collectRows() ([]row, error) {
	if _, err := exec.LookPath("docker"); err != nil {
		return nil, ErrDockerNotFound
	}

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "docker", "stats", "--no-stream", "--format", "{{json .}}")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	output, err := cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return nil, fmt.Errorf("docker stats timed out; is Docker running")
	}
	if err != nil {
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = err.Error()
		}
		if looksLikeDockerDaemonError(message) {
			return nil, errors.New("Docker daemon is not reachable; start Docker Desktop or check your Docker socket permission")
		}
		return nil, fmt.Errorf("docker stats failed: %s", message)
	}

	scanner := bufio.NewScanner(bytes.NewReader(output))
	rows := []row{}
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var stat statsRow
		if err := json.Unmarshal([]byte(line), &stat); err != nil {
			return nil, fmt.Errorf("could not read docker stats output: %w", err)
		}

		name := strings.TrimSpace(stat.Name)
		if name == "" {
			name = shortID(stat.ID)
		}

		rows = append(rows, row{
			id:      stat.ID,
			name:    name,
			cpuText: cleanPercent(stat.CPUPerc),
			cpuPct:  parsePercent(stat.CPUPerc),
			memText: cleanMemory(stat.MemUsage),
			memPct:  parsePercent(stat.MemPerc),
			netIO:   emptyDash(stat.NetIO),
			blockIO: emptyDash(stat.BlockIO),
			pids:    emptyDash(stat.PIDs),
		})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return rows, nil
}

func looksLikeDockerDaemonError(message string) bool {
	lower := strings.ToLower(message)
	return strings.Contains(lower, "cannot connect to the docker daemon") ||
		strings.Contains(lower, "failed to connect to the docker api") ||
		strings.Contains(lower, "is the docker daemon running") ||
		strings.Contains(lower, "permission denied")
}

func sortRows(rows []row, sortBy string) {
	sort.Slice(rows, func(i, j int) bool {
		switch sortBy {
		case "memory":
			if rows[i].memPct == rows[j].memPct {
				return rows[i].cpuPct > rows[j].cpuPct
			}
			return rows[i].memPct > rows[j].memPct
		case "name":
			return strings.ToLower(rows[i].name) < strings.ToLower(rows[j].name)
		default:
			if rows[i].cpuPct == rows[j].cpuPct {
				return rows[i].memPct > rows[j].memPct
			}
			return rows[i].cpuPct > rows[j].cpuPct
		}
	})
}

func (r row) memPercentText() string {
	if strings.TrimSpace(r.memText) == "-" {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", r.memPct)
}

func parsePercent(value string) float64 {
	cleaned := strings.TrimSpace(strings.TrimSuffix(value, "%"))
	parsed, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0
	}
	return parsed
}

func cleanPercent(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "-"
	}
	return value
}

func cleanMemory(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "-"
	}
	parts := strings.Split(value, "/")
	if len(parts) == 0 {
		return value
	}
	return strings.TrimSpace(parts[0])
}

func emptyDash(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "-"
	}
	return value
}

func shortID(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 12 {
		return value
	}
	return value[:12]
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
