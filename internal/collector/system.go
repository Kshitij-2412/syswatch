package collector

import (
	"fmt"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
)

type Snapshot struct {
	CPUPercent    float64
	MemoryPercent float64
	MemoryUsed    uint64
	MemoryTotal   uint64
	Disk          DiskUsage
	LoadAverage   LoadAverage
	LogicalCPUs   int
	Uptime        time.Duration
}

type DiskUsage struct {
	MountPoint string
	Used       uint64
	Total      uint64
	Percent    float64
}

type LoadAverage struct {
	OneMinute      float64
	FiveMinutes    float64
	FifteenMinutes float64
}

func ReadSnapshot() (Snapshot, error) {
	cpuPercent, err := readCPUPercent()
	if err != nil {
		return Snapshot{}, err
	}

	memory, err := readMemory()
	if err != nil {
		return Snapshot{}, err
	}

	diskUsage, err := readDiskUsage("/")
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

	logicalCPUs, err := cpu.Counts(true)
	if err != nil || logicalCPUs == 0 {
		logicalCPUs = 1
	}

	return Snapshot{
		CPUPercent:    cpuPercent,
		MemoryPercent: memory.percent,
		MemoryUsed:    memory.used,
		MemoryTotal:   memory.total,
		Disk:          diskUsage,
		LoadAverage:   loadAverage,
		LogicalCPUs:   logicalCPUs,
		Uptime:        uptime,
	}, nil
}

func readCPUPercent() (float64, error) {
	values, err := cpu.Percent(time.Second, false)
	if err != nil {
		return 0, err
	}
	if len(values) == 0 {
		return 0, fmt.Errorf("cpu percent sample was empty")
	}
	return values[0], nil
}

type memoryStats struct {
	percent float64
	used    uint64
	total   uint64
}

func readMemory() (memoryStats, error) {
	stats, err := mem.VirtualMemory()
	if err != nil {
		return memoryStats{}, err
	}

	return memoryStats{
		percent: stats.UsedPercent,
		used:    stats.Used,
		total:   stats.Total,
	}, nil
}

func readDiskUsage(mountPoint string) (DiskUsage, error) {
	usage, err := disk.Usage(mountPoint)
	if err != nil {
		return DiskUsage{}, err
	}

	return DiskUsage{
		MountPoint: usage.Path,
		Used:       usage.Used,
		Total:      usage.Total,
		Percent:    usage.UsedPercent,
	}, nil
}

func readLoadAverage() (LoadAverage, error) {
	avg, err := load.Avg()
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "not implemented") {
			return LoadAverage{}, nil
		}
		return LoadAverage{}, err
	}

	return LoadAverage{
		OneMinute:      avg.Load1,
		FiveMinutes:    avg.Load5,
		FifteenMinutes: avg.Load15,
	}, nil
}

func readUptime() (time.Duration, error) {
	seconds, err := host.Uptime()
	if err != nil {
		return 0, err
	}
	return time.Duration(seconds) * time.Second, nil
}
