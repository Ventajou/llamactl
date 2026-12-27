// Package sysinfo reports host RAM and per-process memory usage for the
// Web UI. It is intentionally read-only and best-effort: callers treat any
// error as "unavailable" rather than a failure.
package sysinfo

import (
	"context"
	"errors"

	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/process"
)

// HostMemory is a snapshot of the host's RAM.
type HostMemory struct {
	TotalBytes     uint64  `json:"total_bytes"`
	AvailableBytes uint64  `json:"available_bytes"`
	UsedBytes      uint64  `json:"used_bytes"`
	UsedPercent    float64 `json:"used_percent"`
}

// ReadHostMemory returns the host's RAM totals. Available is the amount
// the system can allocate without swapping (MemAvailable on Linux).
func ReadHostMemory() (HostMemory, error) {
	vm, err := mem.VirtualMemory()
	if err != nil {
		return HostMemory{}, err
	}
	return HostMemory{
		TotalBytes:     vm.Total,
		AvailableBytes: vm.Available,
		UsedBytes:      vm.Used,
		UsedPercent:    vm.UsedPercent,
	}, nil
}

// ProcessRSS returns the resident set size of pid plus all of its
// descendants. Summing the tree matters for backends that spawn worker
// processes (e.g. vLLM's engine core); counting only the leader would
// under-report. A process that exits mid-read yields an error.
func ProcessRSS(pid int32) (uint64, error) {
	if pid <= 0 {
		return 0, errors.New("invalid pid")
	}
	ctx := context.Background()
	root, err := process.NewProcessWithContext(ctx, pid)
	if err != nil {
		return 0, err
	}

	var total uint64
	seen := map[int32]bool{}
	var walk func(p *process.Process) error
	walk = func(p *process.Process) error {
		if seen[p.Pid] {
			return nil
		}
		seen[p.Pid] = true

		info, err := p.MemoryInfoWithContext(ctx)
		if err != nil {
			// A child that died between enumeration and read is not
			// fatal; only the root's failure is.
			if p.Pid == pid {
				return err
			}
			return nil
		}
		total += info.RSS

		children, err := p.ChildrenWithContext(ctx)
		if err != nil {
			if p.Pid == pid {
				return err
			}
			return nil
		}
		for _, child := range children {
			if err := walk(child); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(root); err != nil {
		return 0, err
	}
	return total, nil
}
