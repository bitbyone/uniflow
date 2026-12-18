// Package metrics reads how the host is doing.
package metrics

import (
	"context"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"

	"github.com/bitbyone/uniflow/internal/protocol"
)

// Read samples CPU, memory and the disk holding path. What cannot be read
// stays zero.
func Read(ctx context.Context, path string) protocol.Metrics {
	var m protocol.Metrics
	if p, err := cpu.PercentWithContext(ctx, 0, false); err == nil && len(p) > 0 {
		m.CPUPercent = p[0]
	}
	if v, err := mem.VirtualMemoryWithContext(ctx); err == nil {
		m.MemUsedBytes, m.MemTotalBytes = v.Used, v.Total
	}
	if d, err := disk.UsageWithContext(ctx, path); err == nil {
		m.DiskUsedBytes, m.DiskTotalBytes = d.Used, d.Total
	}
	return m
}
