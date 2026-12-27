package stats

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"llamactl/pkg/backends"
)

func TestParseMetrics_LlamaCppCurrent(t *testing.T) {
	body := `# HELP llamacpp:prompt_tokens_total Number of prompt tokens processed.
# TYPE llamacpp:prompt_tokens_total counter
llamacpp:prompt_tokens_total 1200
llamacpp:tokens_predicted_total 3400
llamacpp:predicted_tokens_seconds 42.5
`
	counters, ok := ParseMetrics([]byte(body), backends.BackendTypeLlamaCpp)
	if !ok {
		t.Fatal("expected counters to be found")
	}
	if counters.PromptTotal != 1200 || counters.GenerationTotal != 3400 {
		t.Errorf("counters = %+v, want prompt 1200 generation 3400", counters)
	}
}

func TestParseMetrics_LlamaCppLegacy(t *testing.T) {
	body := "llama_prompt_tokens_total 100\nllama_predicted_tokens_total 250\n"
	counters, ok := ParseMetrics([]byte(body), backends.BackendTypeLlamaCpp)
	if !ok || counters.PromptTotal != 100 || counters.GenerationTotal != 250 {
		t.Errorf("counters = %+v ok=%v, want prompt 100 generation 250", counters, ok)
	}
}

func TestParseMetrics_VllmLabelled(t *testing.T) {
	body := `vllm:prompt_tokens_total{model_name="a"} 500
vllm:prompt_tokens_total{model_name="b"} 300
vllm:generation_tokens_total{model_name="a"} 900
vllm:generation_tokens_total{model_name="b"} 100
vllm:num_requests_running 2
`
	counters, ok := ParseMetrics([]byte(body), backends.BackendTypeVllm)
	if !ok || counters.PromptTotal != 800 || counters.GenerationTotal != 1000 {
		t.Errorf("counters = %+v ok=%v, want prompt 800 generation 1000 (summed across labels)", counters, ok)
	}
}

func TestParseMetrics_VllmLegacy(t *testing.T) {
	body := "vllm:prompt_tokens 42\nvllm:generation_tokens 84\n"
	counters, ok := ParseMetrics([]byte(body), backends.BackendTypeVllm)
	if !ok || counters.PromptTotal != 42 || counters.GenerationTotal != 84 {
		t.Errorf("counters = %+v ok=%v, want prompt 42 generation 84", counters, ok)
	}
}

func TestParseMetrics_NoCounters(t *testing.T) {
	if _, ok := ParseMetrics([]byte("# HELP x\nx 1\n"), backends.BackendTypeLlamaCpp); ok {
		t.Error("expected no counters for unrelated payload")
	}
	if _, ok := ParseMetrics([]byte("llamacpp:prompt_tokens_total 1\n"), backends.BackendTypeMlxLm); ok {
		t.Error("expected no counters for unsupported backend")
	}
}

func TestTracker_Rate(t *testing.T) {
	tracker := NewTracker()
	now := time.Now()

	if rate := tracker.Update("a", Counters{PromptTotal: 100, GenerationTotal: 200}, now); rate.Available {
		t.Error("first sample should have no rate (no baseline)")
	}
	rate := tracker.Update("a", Counters{PromptTotal: 400, GenerationTotal: 800}, now.Add(10*time.Second))
	if !rate.Available || rate.PromptToksPerSec != 30 || rate.GenerationToksPerSec != 60 {
		t.Errorf("rate = %+v, want prompt 30 generation 60", rate)
	}
}

func TestTracker_CounterReset(t *testing.T) {
	tracker := NewTracker()
	now := time.Now()
	tracker.Update("a", Counters{PromptTotal: 100, GenerationTotal: 200}, now)
	if rate := tracker.Update("a", Counters{PromptTotal: 10, GenerationTotal: 20}, now.Add(time.Second)); rate.Available {
		t.Error("counter decrease (restart) should reset the baseline")
	}
}

func TestTracker_Prune(t *testing.T) {
	tracker := NewTracker()
	now := time.Now()
	tracker.Update("gone", Counters{PromptTotal: 1, GenerationTotal: 1}, now)
	tracker.Prune(map[string]struct{}{"kept": {}})
	if rate := tracker.Update("gone", Counters{PromptTotal: 2, GenerationTotal: 2}, now.Add(time.Second)); rate.Available {
		t.Error("pruned instance should need a fresh baseline")
	}
}

func TestScrape_SingleModel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/metrics" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("llamacpp:prompt_tokens_total 10\nllamacpp:tokens_predicted_total 20\n"))
	}))
	defer server.Close()

	counters, err := Scrape(context.Background(), nil, server.URL, backends.BackendTypeLlamaCpp, "")
	if err != nil {
		t.Fatalf("Scrape() error = %v", err)
	}
	if counters.PromptTotal != 10 || counters.GenerationTotal != 20 {
		t.Errorf("counters = %+v, want prompt 10 generation 20", counters)
	}
}

func TestScrape_RouterModeAggregatesModels(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/metrics" && r.URL.Query().Get("model") == "":
			http.Error(w, "model required", http.StatusBadRequest)
		case r.URL.Path == "/metrics":
			switch r.URL.Query().Get("model") {
			case "model-a":
				_, _ = w.Write([]byte("llamacpp:prompt_tokens_total 100\nllamacpp:tokens_predicted_total 200\n"))
			case "model-b":
				_, _ = w.Write([]byte("llamacpp:prompt_tokens_total 50\nllamacpp:tokens_predicted_total 25\n"))
			default:
				http.NotFound(w, r)
			}
		case r.URL.Path == "/models":
			_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"model-a"},{"id":"model-b"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	counters, err := Scrape(context.Background(), nil, server.URL, backends.BackendTypeLlamaCpp, "")
	if err != nil {
		t.Fatalf("Scrape() error = %v", err)
	}
	if counters.PromptTotal != 150 || counters.GenerationTotal != 225 {
		t.Errorf("counters = %+v, want prompt 150 generation 225 (aggregated)", counters)
	}
}

func TestScrape_Vllm(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("vllm:prompt_tokens_total{model_name=\"m\"} 7\nvllm:generation_tokens_total{model_name=\"m\"} 9\n"))
	}))
	defer server.Close()

	counters, err := Scrape(context.Background(), nil, server.URL, backends.BackendTypeVllm, "")
	if err != nil {
		t.Fatalf("Scrape() error = %v", err)
	}
	if counters.PromptTotal != 7 || counters.GenerationTotal != 9 {
		t.Errorf("counters = %+v, want prompt 7 generation 9", counters)
	}
}

func TestScrape_UnsupportedBackend(t *testing.T) {
	if _, err := Scrape(context.Background(), nil, "http://127.0.0.1:1", backends.BackendTypeMlxLm, ""); err == nil {
		t.Error("expected error for MLX (no metrics endpoint)")
	}
}
