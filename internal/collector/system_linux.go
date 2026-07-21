//go:build linux

package collector

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type cpuTimes struct {
	idle  uint64
	total uint64
}

func ReadSnapshot() (Snapshot, error) {
	first, err := readCPUTimes()
	if err != nil {
		return Snapshot{}, err
	}

	time.Sleep(250 * time.Millisecond)

	second, err := readCPUTimes()
	if err != nil {
		return Snapshot{}, err
	}

	memory, err := readMemory()
	if err != nil {
		return Snapshot{}, err
	}

	loadAverage, err := readLoadAverage()
	if err != nil {
		return Snapshot{}, err
	}

	uptime, err := readUptime()
	if err != nil {
		return Snapshot{}, err
	}

	return Snapshot{
		CPUPercent:    calculateCPUPercent(first, second),
		MemoryPercent: memory.percent,
		MemoryUsed:    memory.used,
		MemoryTotal:   memory.total,
		LoadAverage:   loadAverage,
		LogicalCPUs:   logicalCPUs(),
		Uptime:        uptime,
	}, nil
}

func readCPUTimes() (cpuTimes, error) {
	file, err := os.Open("/proc/stat")
	if err != nil {
		return cpuTimes{}, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return cpuTimes{}, errors.New("could not read cpu line from /proc/stat")
	}

	fields := strings.Fields(scanner.Text())
	if len(fields) < 5 || fields[0] != "cpu" {
		return cpuTimes{}, fmt.Errorf("unexpected /proc/stat cpu line: %q", scanner.Text())
	}

	var values []uint64
	for _, field := range fields[1:] {
		value, err := strconv.ParseUint(field, 10, 64)
		if err != nil {
			return cpuTimes{}, err
		}
		values = append(values, value)
	}

	var total uint64
	for _, value := range values {
		total += value
	}

	idle := values[3]
	if len(values) > 4 {
		idle += values[4]
	}

	return cpuTimes{idle: idle, total: total}, scanner.Err()
}

func calculateCPUPercent(first, second cpuTimes) float64 {
	totalDelta := second.total - first.total
	idleDelta := second.idle - first.idle
	if totalDelta == 0 {
		return 0
	}

	return float64(totalDelta-idleDelta) * 100 / float64(totalDelta)
}

type memoryStats struct {
	percent float64
	used    uint64
	total   uint64
}

func readMemory() (memoryStats, error) {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return memoryStats{}, err
	}
	defer file.Close()

	values := map[string]uint64{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}

		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			return memoryStats{}, err
		}
		values[strings.TrimSuffix(fields[0], ":")] = value * 1024
	}
	if err := scanner.Err(); err != nil {
		return memoryStats{}, err
	}

	total := values["MemTotal"]
	available := values["MemAvailable"]
	if total == 0 {
		return memoryStats{}, errors.New("MemTotal missing from /proc/meminfo")
	}

	used := total - available
	return memoryStats{
		percent: float64(used) * 100 / float64(total),
		used:    used,
		total:   total,
	}, nil
}

func readLoadAverage() (string, error) {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return "", err
	}

	fields := strings.Fields(string(data))
	if len(fields) < 3 {
		return "", errors.New("unexpected /proc/loadavg format")
	}

	return strings.Join(fields[:3], " "), nil
}

func readUptime() (time.Duration, error) {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0, err
	}

	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return 0, errors.New("unexpected /proc/uptime format")
	}

	seconds, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, err
	}

	return time.Duration(seconds * float64(time.Second)), nil
}
