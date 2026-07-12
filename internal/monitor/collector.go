package monitor

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
)

type Snapshot struct {
	Timestamp   int64   `json:"timestamp"`
	CPUPercent  float64 `json:"cpu_percent"`
	RAMUsedMB   uint64  `json:"ram_used_mb"`
	RAMTotalMB  uint64  `json:"ram_total_mb"`
	RAMPercent  float64 `json:"ram_percent"`
	DiskUsedMB  uint64  `json:"disk_used_mb"`
	DiskTotalMB uint64  `json:"disk_total_mb"`
	DiskPercent float64 `json:"disk_percent"`
	Load1       float64 `json:"load_1"`
	Load5       float64 `json:"load_5"`
	Load15      float64 `json:"load_15"`
	UptimeSecs  uint64  `json:"uptime_secs"`
}

type Collector struct {
	mu       sync.RWMutex
	running  bool
	last     *Snapshot
	stopCh   chan struct{}
	interval time.Duration
	ringBuf  *RingBuffer
}

func NewCollector(intervalSecs int, historyHours int) *Collector {
	bufSize := (historyHours * 3600) / intervalSecs
	if bufSize < 1 {
		bufSize = 2880
	}
	return &Collector{
		interval: time.Duration(intervalSecs) * time.Second,
		ringBuf:  NewRingBuffer(bufSize),
	}
}

func (c *Collector) Start() {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return
	}
	c.running = true
	c.stopCh = make(chan struct{})
	c.mu.Unlock()

	// Immediate first collection
	c.collect()

	go func() {
		ticker := time.NewTicker(c.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				c.collect()
			case <-c.stopCh:
				return
			}
		}
	}()
}

func (c *Collector) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.running {
		c.running = false
		close(c.stopCh)
	}
}

func (c *Collector) Current() *Snapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.last
}

func (c *Collector) History() []Snapshot {
	return c.ringBuf.All()
}

func (c *Collector) collect() {
	s := &Snapshot{Timestamp: time.Now().Unix()}

	// CPU
	if percents, err := cpu.Percent(0, false); err == nil && len(percents) > 0 {
		s.CPUPercent = percents[0]
	}

	// RAM
	if vmem, err := mem.VirtualMemory(); err == nil {
		s.RAMUsedMB = vmem.Used / 1024 / 1024
		s.RAMTotalMB = vmem.Total / 1024 / 1024
		s.RAMPercent = vmem.UsedPercent
	}

	// Disk (root partition)
	if usage, err := disk.Usage("/"); err == nil {
		s.DiskUsedMB = usage.Used / 1024 / 1024
		s.DiskTotalMB = usage.Total / 1024 / 1024
		s.DiskPercent = usage.UsedPercent
	}

	// Load
	if l, err := load.Avg(); err == nil {
		s.Load1 = l.Load1
		s.Load5 = l.Load5
		s.Load15 = l.Load15
	}

	// Uptime
	// Simple: use /proc/uptime
	if uptimeData, err := readFile("/proc/uptime"); err == nil {
		var secs float64
		fmt.Sscanf(string(uptimeData), "%f", &secs)
		s.UptimeSecs = uint64(secs)
	}

	c.mu.Lock()
	c.last = s
	c.ringBuf.Push(*s)
	c.mu.Unlock()
}

func readFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	return string(data), err
}
