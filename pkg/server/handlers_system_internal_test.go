package server

import (
	"testing"

	"llamactl/pkg/backends"
	"llamactl/pkg/config"
	"llamactl/pkg/instance"
	"llamactl/pkg/stats"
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
	rates := map[string]stats.Rate{
		"stopped-one": {PromptToksPerSec: 10, GenerationToksPerSec: 20, Available: true},
	}
	stats := buildMemoryStats([]*instance.Instance{stopped}, host, rates)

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
	if entry.Stats == nil || entry.Stats.PromptToksPerSec != 10 || entry.Stats.GenerationToksPerSec != 20 {
		t.Errorf("entry stats = %+v, want prompt 10 generation 20", entry.Stats)
	}
}

func TestBuildMemoryStats_Empty(t *testing.T) {
	stats := buildMemoryStats(nil, sysinfo.HostMemory{}, nil)
	if stats.Instances == nil {
		t.Error("instances should be an empty array, not null")
	}
}
