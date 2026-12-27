package backends_test

import (
	"testing"

	"llamactl/pkg/backends"
	"llamactl/pkg/testutil"
)

func TestLlamaCppBuildCommandArgs_AutoMetrics(t *testing.T) {
	t.Run("metrics enabled by default", func(t *testing.T) {
		opts := backends.LlamaServerOptions{}
		args := opts.BuildCommandArgs()
		if !testutil.Contains(args, "--metrics") {
			t.Errorf("expected --metrics to be auto-enabled, got %v", args)
		}
	})

	t.Run("metrics set explicitly appears once", func(t *testing.T) {
		opts := backends.LlamaServerOptions{Metrics: true}
		args := opts.BuildCommandArgs()
		count := 0
		for _, arg := range args {
			if arg == "--metrics" {
				count++
			}
		}
		if count != 1 {
			t.Errorf("expected exactly one --metrics, got %d in %v", count, args)
		}
	})

	t.Run("extra args metrics not duplicated", func(t *testing.T) {
		opts := backends.LlamaServerOptions{ExtraArgs: map[string]string{"metrics": ""}}
		args := opts.BuildCommandArgs()
		count := 0
		for _, arg := range args {
			if arg == "--metrics" {
				count++
			}
		}
		if count != 1 {
			t.Errorf("expected exactly one --metrics, got %d in %v", count, args)
		}
	})
}
