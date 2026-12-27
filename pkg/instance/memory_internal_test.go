package instance

import (
	"os/exec"
	"testing"

	"llamactl/pkg/backends"
	"llamactl/pkg/config"
)

func newMemoryTestInstance(status Status, dockerEnabled bool) *Instance {
	inst := &Instance{Name: "mem-test"}
	inst.status = newStatus(status)
	inst.globalBackendSettings = &config.BackendConfig{
		LlamaCpp: config.BackendSettings{
			Command: "llama-server",
			Docker: &config.DockerSettings{
				Enabled: false,
				Image:   "ghcr.io/ggml-org/llama.cpp:server",
				Args:    []string{"run", "--rm"},
			},
		},
	}
	opts := &Options{
		BackendOptions: backends.Options{
			BackendType:        backends.BackendTypeLlamaCpp,
			LlamaServerOptions: &backends.LlamaServerOptions{},
		},
	}
	if dockerEnabled {
		opts.DockerEnabled = &dockerEnabled
	}
	inst.options = newOptions(opts)
	inst.process = newProcess(inst)
	return inst
}

func startSleepProcess(t *testing.T, inst *Instance) {
	t.Helper()
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Skipf("sleep unavailable: %v", err)
	}
	inst.process.cmd = cmd
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	})
}

func TestMemoryUsage_RunningNative(t *testing.T) {
	inst := newMemoryTestInstance(Running, false)
	startSleepProcess(t, inst)

	rss, ok := inst.MemoryUsage()
	if !ok {
		t.Fatal("expected memory usage for running native instance")
	}
	if rss == 0 {
		t.Error("expected non-zero RSS")
	}
}

func TestMemoryUsage_NotRunning(t *testing.T) {
	inst := newMemoryTestInstance(Stopped, false)
	startSleepProcess(t, inst)

	if _, ok := inst.MemoryUsage(); ok {
		t.Error("expected unavailable for stopped instance")
	}
}

func TestMemoryUsage_Docker(t *testing.T) {
	inst := newMemoryTestInstance(Running, true)
	startSleepProcess(t, inst)

	if _, ok := inst.MemoryUsage(); ok {
		t.Error("expected unavailable for Docker instance (PID is the docker client)")
	}
}

func TestMemoryUsage_NoProcess(t *testing.T) {
	// Remote instances have no process component.
	inst := &Instance{Name: "remote"}
	if _, ok := inst.MemoryUsage(); ok {
		t.Error("expected unavailable when process is nil")
	}
}
