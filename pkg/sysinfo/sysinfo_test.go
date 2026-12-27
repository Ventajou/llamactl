package sysinfo

import (
	"os"
	"testing"
)

func TestReadHostMemory(t *testing.T) {
	host, err := ReadHostMemory()
	if err != nil {
		t.Fatalf("ReadHostMemory() error = %v", err)
	}
	if host.TotalBytes == 0 {
		t.Error("expected non-zero total memory")
	}
	if host.AvailableBytes > host.TotalBytes {
		t.Errorf("available %d exceeds total %d", host.AvailableBytes, host.TotalBytes)
	}
	if host.UsedPercent < 0 || host.UsedPercent > 100 {
		t.Errorf("used percent %v out of range", host.UsedPercent)
	}
}

func TestProcessRSS_Self(t *testing.T) {
	rss, err := ProcessRSS(int32(os.Getpid()))
	if err != nil {
		t.Fatalf("ProcessRSS(self) error = %v", err)
	}
	if rss == 0 {
		t.Error("expected non-zero RSS for self")
	}
}

func TestProcessRSS_InvalidPID(t *testing.T) {
	if _, err := ProcessRSS(0); err == nil {
		t.Error("expected error for pid 0")
	}
	if _, err := ProcessRSS(-1); err == nil {
		t.Error("expected error for negative pid")
	}
	// A pid that cannot exist: far above any plausible pid_max.
	if _, err := ProcessRSS(1 << 30); err == nil {
		t.Error("expected error for nonexistent pid")
	}
}
