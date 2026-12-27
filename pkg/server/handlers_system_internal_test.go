package server

import (
	"testing"

	"llamactl/pkg/backends"
	"llamactl/pkg/config"
	"llamactl/pkg/instance"
	"llamactl/pkg/sysinfo"
)

func TestBuildMemoryStats(t *testing.T) {
	cfg := config.AppConfig{}
	opts := &instance.Options{
		BackendOptions: backends.Options{
			BackendType:        backends.BackendTypeLlamaCpp,
			LlamaServerOptions: &backends.LlamaServerOptions{},
		},
	}
	stopped := instance.New("stopped-one", &cfg, opts, nil)

	host := sysinfo.HostMemory{TotalBytes: 16 << 30, AvailableBytes: 8 << 30, UsedBytes: 8 << 30, UsedPercent: 50}
	stats := buildMemoryStats([]*instance.Instance{stopped}, host)

	if stats.Host != host {
		t.Errorf("host = %+v, want %+v", stats.Host, host)
	}
	if len(stats.Instances) != 1 {
		t.Fatalf("instances = %d, want 1", len(stats.Instances))
	}
	entry := stats.Instances[0]
	if entry.Name != "stopped-one" || entry.Status != "stopped" {
		t.Errorf("entry = %+v, want name stopped-one status stopped", entry)
	}
	if entry.Available || entry.RSSBytes != nil {
		t.Errorf("stopped instance should be unavailable with nil RSS, got %+v", entry)
	}
}

func TestBuildMemoryStats_Empty(t *testing.T) {
	stats := buildMemoryStats(nil, sysinfo.HostMemory{})
	if stats.Instances == nil {
		t.Error("instances should be an empty array, not null")
	}
}
