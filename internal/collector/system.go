package collector

import (
	"errors"
	"runtime"
	"time"
)

var ErrUnsupportedOS = errors.New("unsupported operating system")

type Snapshot struct {
	CPUPercent    float64
	MemoryPercent float64
	MemoryUsed    uint64
	MemoryTotal   uint64
	LoadAverage   string
	LogicalCPUs   int
	Uptime        time.Duration
}

func logicalCPUs() int {
	return runtime.NumCPU()
}
