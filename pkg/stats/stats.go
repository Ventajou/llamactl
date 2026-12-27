// Package stats scrapes Prometheus /metrics from running backends and
// turns cumulative token counters into prompt/generation tok/s rates.
// Only llama.cpp and vLLM expose such an endpoint; MLX and custom
// backends report unavailable.
package stats

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"llamactl/pkg/backends"
)

// Counters are cumulative token totals since the backend started.
type Counters struct {
	PromptTotal     float64
	GenerationTotal float64
}

// Rate is a tok/s delta between two counter samples.
type Rate struct {
	PromptToksPerSec     float64 `json:"prompt_toks_per_sec"`
	GenerationToksPerSec float64 `json:"generation_toks_per_sec"`
	Available            bool    `json:"available"`
}

// metricNames maps a backend to the counter names carrying prompt and
// generation totals. Both current and legacy names are accepted; values
// are summed across labels (e.g. vLLM's model_name).
var metricNames = map[backends.BackendType][2][]string{
	backends.BackendTypeLlamaCpp: {
		{"llamacpp:prompt_tokens_total", "llama_prompt_tokens_total"},
		{"llamacpp:tokens_predicted_total", "llama_predicted_tokens_total"},
	},
	backends.BackendTypeVllm: {
		{"vllm:prompt_tokens_total", "vllm:prompt_tokens"},
		{"vllm:generation_tokens_total", "vllm:generation_tokens"},
	},
}

// ParseMetrics extracts prompt/generation counters from a Prometheus
// exposition body. It returns false when neither counter family is
// present (e.g. metrics disabled or an unexpected payload).
func ParseMetrics(body []byte, backend backends.BackendType) (Counters, bool) {
	names, ok := metricNames[backend]
	if !ok {
		return Counters{}, false
	}

	var counters Counters
	found := false
	for _, line := range strings.Split(string(body), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Format: name{labels} value  or  name value
		name := line
		if idx := strings.IndexByte(line, '{'); idx >= 0 {
			name = line[:idx]
		} else if idx := strings.IndexByte(line, ' '); idx >= 0 {
			name = line[:idx]
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		value, err := strconv.ParseFloat(fields[len(fields)-1], 64)
		if err != nil {
			continue
		}
		for _, promptName := range names[0] {
			if name == promptName {
				counters.PromptTotal += value
				found = true
			}
		}
		for _, genName := range names[1] {
			if name == genName {
				counters.GenerationTotal += value
				found = true
			}
		}
	}
	return counters, found
}

// Scrape fetches the current counters from a backend at baseURL
// (scheme://host:port). For llama.cpp router mode, a plain /metrics
// request returns 400; in that case the model list is fetched and
// /metrics?model=<id> is queried per model and summed.
func Scrape(ctx context.Context, client *http.Client, baseURL string, backend backends.BackendType, apiKey string) (Counters, error) {
	if _, ok := metricNames[backend]; !ok {
		return Counters{}, fmt.Errorf("backend %s has no metrics endpoint", backend)
	}
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}

	counters, err := fetchMetrics(ctx, client, baseURL+"/metrics", backend, apiKey)
	if err == nil {
		return counters, nil
	}
	if backend != backends.BackendTypeLlamaCpp {
		return Counters{}, err
	}

	// Router mode: enumerate models and aggregate per-model counters.
	models, listErr := fetchModelIDs(ctx, client, baseURL+"/models", apiKey)
	if listErr != nil {
		return Counters{}, err
	}
	var total Counters
	for _, model := range models {
		perModel, mErr := fetchMetrics(ctx, client, baseURL+"/metrics?model="+url.QueryEscape(model), backend, apiKey)
		if mErr != nil {
			return Counters{}, mErr
		}
		total.PromptTotal += perModel.PromptTotal
		total.GenerationTotal += perModel.GenerationTotal
	}
	return total, nil
}

func fetchMetrics(ctx context.Context, client *http.Client, rawURL string, backend backends.BackendType, apiKey string) (Counters, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return Counters{}, err
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	resp, err := client.Do(req)
	if err != nil {
		return Counters{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Counters{}, fmt.Errorf("GET %s: status %d", rawURL, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return Counters{}, err
	}
	counters, ok := ParseMetrics(body, backend)
	if !ok {
		return Counters{}, fmt.Errorf("no token counters in %s response", rawURL)
	}
	return counters, nil
}

func fetchModelIDs(ctx context.Context, client *http.Client, rawURL, apiKey string) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: status %d", rawURL, resp.StatusCode)
	}
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload); err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(payload.Data))
	for _, m := range payload.Data {
		if m.ID != "" {
			ids = append(ids, m.ID)
		}
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("no models listed at %s", rawURL)
	}
	return ids, nil
}

// Tracker converts successive counter samples into delta rates. It is
// safe for concurrent use; the server keeps one per process.
type Tracker struct {
	mu      sync.Mutex
	samples map[string]sample
}

type sample struct {
	counters Counters
	at       time.Time
}

// NewTracker creates an empty Tracker.
func NewTracker() *Tracker {
	return &Tracker{samples: make(map[string]sample)}
}

// Update records counters for name and returns the rate since the
// previous sample. Available is false on the first sample (no baseline)
// and when a counter decreased (backend restarted).
func (t *Tracker) Update(name string, counters Counters, now time.Time) Rate {
	t.mu.Lock()
	defer t.mu.Unlock()

	prev, ok := t.samples[name]
	t.samples[name] = sample{counters: counters, at: now}
	if !ok {
		return Rate{}
	}
	elapsed := now.Sub(prev.at).Seconds()
	if elapsed <= 0 || counters.PromptTotal < prev.counters.PromptTotal || counters.GenerationTotal < prev.counters.GenerationTotal {
		return Rate{}
	}
	return Rate{
		PromptToksPerSec:     (counters.PromptTotal - prev.counters.PromptTotal) / elapsed,
		GenerationToksPerSec: (counters.GenerationTotal - prev.counters.GenerationTotal) / elapsed,
		Available:            true,
	}
}

// Prune drops samples for instances no longer present.
func (t *Tracker) Prune(keep map[string]struct{}) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for name := range t.samples {
		if _, ok := keep[name]; !ok {
			delete(t.samples, name)
		}
	}
}
