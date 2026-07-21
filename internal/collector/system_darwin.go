//go:build darwin

package collector

import (
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func ReadSnapshot() (Snapshot, error) {
	cpuPercent, loadAverage, err := readCPUAndLoad()
	if err != nil {
		return Snapshot{}, err
	}

	memory, err := readMemory()
	if err != nil {
		return Snapshot{}, err
	}

	uptime, err := readUptime()
	if err != nil {
		return Snapshot{}, err
	}

	return Snapshot{
		CPUPercent:    cpuPercent,
		MemoryPercent: memory.percent,
		MemoryUsed:    memory.used,
		MemoryTotal:   memory.total,
		LoadAverage:   loadAverage,
		LogicalCPUs:   logicalCPUs(),
		Uptime:        uptime,
	}, nil
}

func readCPUAndLoad() (float64, string, error) {
	output, err := exec.Command("iostat", "-c", "2", "-w", "1").Output()
	if err != nil {
		return 0, "", err
	}

	lines := nonEmptyLines(string(output))
	if len(lines) < 3 {
		return 0, "", errors.New("unexpected iostat output")
	}

	fields := strings.Fields(lines[len(lines)-1])
	if len(fields) < 6 {
		return 0, "", fmt.Errorf("unexpected iostat data line: %q", lines[len(lines)-1])
	}

	idlePercent, err := strconv.ParseFloat(fields[len(fields)-4], 64)
	if err != nil {
		return 0, "", err
	}

	loadAverage := strings.Join(fields[len(fields)-3:], " ")
	return 100 - idlePercent, loadAverage, nil
}

type memoryStats struct {
	percent float64
	used    uint64
	total   uint64
}

func readMemory() (memoryStats, error) {
	totalBytes, err := readTotalMemoryBytes()
	if err != nil {
		return memoryStats{}, err
	}

	output, err := exec.Command("vm_stat").Output()
	if err != nil {
		return memoryStats{}, err
	}

	pageSize, err := parsePageSize(string(output))
	if err != nil {
		return memoryStats{}, err
	}

	pages := parseVMPages(string(output))
	availablePages := pages["Pages free"] + pages["Pages inactive"] + pages["Pages speculative"]
	availableBytes := availablePages * pageSize

	if totalBytes == 0 {
		return memoryStats{}, errors.New("total memory is zero")
	}
	if availableBytes > totalBytes {
		availableBytes = totalBytes
	}

	usedBytes := totalBytes - availableBytes
	return memoryStats{
		percent: float64(usedBytes) * 100 / float64(totalBytes),
		used:    usedBytes,
		total:   totalBytes,
	}, nil
}

func readTotalMemoryBytes() (uint64, error) {
	output, err := exec.Command("sysctl", "-n", "hw.memsize").Output()
	if err != nil {
		return 0, err
	}

	return strconv.ParseUint(strings.TrimSpace(string(output)), 10, 64)
}

func readUptime() (time.Duration, error) {
	output, err := exec.Command("sysctl", "-n", "kern.boottime").Output()
	if err != nil {
		return 0, err
	}

	re := regexp.MustCompile(`sec = ([0-9]+)`)
	matches := re.FindStringSubmatch(string(output))
	if len(matches) != 2 {
		return 0, fmt.Errorf("unexpected kern.boottime output: %q", strings.TrimSpace(string(output)))
	}

	bootSeconds, err := strconv.ParseInt(matches[1], 10, 64)
	if err != nil {
		return 0, err
	}

	return time.Since(time.Unix(bootSeconds, 0)), nil
}

func parsePageSize(output string) (uint64, error) {
	re := regexp.MustCompile(`page size of ([0-9]+) bytes`)
	matches := re.FindStringSubmatch(output)
	if len(matches) != 2 {
		return 0, errors.New("could not find page size in vm_stat output")
	}

	return strconv.ParseUint(matches[1], 10, 64)
}

func parseVMPages(output string) map[string]uint64 {
	pages := map[string]uint64{}

	for _, line := range strings.Split(output, "\n") {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}

		valueText := strings.TrimSpace(strings.TrimSuffix(parts[1], "."))
		value, err := strconv.ParseUint(valueText, 10, 64)
		if err != nil {
			continue
		}

		pages[strings.TrimSpace(parts[0])] = value
	}

	return pages
}

func nonEmptyLines(output string) []string {
	var lines []string
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}
