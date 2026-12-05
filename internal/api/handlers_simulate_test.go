package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func doSimulate(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/simulate", strings.NewReader(body))
	rec := httptest.NewRecorder()
	handleSimulate(rec, req)
	return rec
}

// canonicalRequestJSON is the doc's own example: LB -> API -> {cache, DB},
// with a constant traffic pattern.
const canonicalRequestJSON = `{
  "architecture": {
    "nodes": [
      {"id": "lb-1", "type": "load_balancer", "name": "Edge LB", "config": {}},
      {"id": "api-1", "type": "api_server", "name": "API Server", "config": {"instances": 3}},
      {"id": "cache-1", "type": "cache", "name": "Redis Cache", "config": {}},
      {"id": "db-1", "type": "database", "name": "Postgres Primary", "config": {}}
    ],
    "edges": [
      {"id": "e1", "source": "lb-1", "target": "api-1"},
      {"id": "e2", "source": "api-1", "target": "cache-1", "weight": 0.8},
      {"id": "e3", "source": "api-1", "target": "db-1"}
    ]
  },
  "entry_node_id": "lb-1",
  "traffic": {
    "pattern": "constant",
    "duration_seconds": 5,
    "step_seconds": 1,
    "params": {"rps": 100}
  }
}`

func TestHandleSimulate_CanonicalExample_Returns200WithReport(t *testing.T) {
	rec := doSimulate(t, canonicalRequestJSON)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var report struct {
		Summary struct {
			OverallThroughputRPS float64 `json:"overall_throughput_rps"`
		} `json:"summary"`
		Timeseries []map[string]any `json:"timeseries"`
		Bottleneck struct {
			BottleneckNodeID string `json:"bottleneck_node_id"`
		} `json:"bottleneck"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &report); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(report.Timeseries) != 5 {
		t.Errorf("expected 5 timeseries points, got %d", len(report.Timeseries))
	}
	if report.Bottleneck.BottleneckNodeID == "" {
		t.Error("expected a bottleneck node to be identified")
	}
}

func TestHandleSimulate_MalformedJSON_Returns400(t *testing.T) {
	rec := doSimulate(t, `{not valid json`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandleSimulate_UnknownComponentType_Returns400(t *testing.T) {
	body := `{
      "architecture": {"nodes": [{"id": "a", "type": "blob_storage"}]},
      "entry_node_id": "a",
      "traffic": {"pattern": "constant", "duration_seconds": 5, "step_seconds": 1, "params": {"rps": 10}}
    }`
	rec := doSimulate(t, body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestHandleSimulate_CyclicGraph_Returns422(t *testing.T) {
	body := `{
      "architecture": {
        "nodes": [{"id": "a", "type": "cache"}, {"id": "b", "type": "database"}],
        "edges": [{"id": "e1", "source": "a", "target": "b"}, {"id": "e2", "source": "b", "target": "a"}]
      },
      "entry_node_id": "a",
      "traffic": {"pattern": "constant", "duration_seconds": 5, "step_seconds": 1, "params": {"rps": 10}}
    }`
	rec := doSimulate(t, body)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestHandleSimulate_InvalidTrafficPattern_Returns400(t *testing.T) {
	body := `{
      "architecture": {"nodes": [{"id": "a", "type": "cache"}]},
      "entry_node_id": "a",
      "traffic": {"pattern": "bogus", "duration_seconds": 5, "step_seconds": 1}
    }`
	rec := doSimulate(t, body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestHandleSimulate_DurationExceedsMax_Returns400(t *testing.T) {
	body := `{
      "architecture": {"nodes": [{"id": "a", "type": "cache"}]},
      "entry_node_id": "a",
      "traffic": {"pattern": "constant", "duration_seconds": 100000, "step_seconds": 1, "params": {"rps": 10}}
    }`
	rec := doSimulate(t, body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestHandleSimulate_OversizedBody_Returns400(t *testing.T) {
	huge := bytes.Repeat([]byte("a"), 300*1024)
	body := `{"architecture": {"nodes": [{"id": "` + string(huge) + `", "type": "cache"}]}}`
	rec := doSimulate(t, body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for oversized body, got %d", rec.Code)
	}
}

func TestHandleComponents_Returns200WithSevenTypes(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/components", nil)
	rec := httptest.NewRecorder()
	handleComponents(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var resp ComponentsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(resp.Components) != 7 {
		t.Errorf("expected 7 component types, got %d", len(resp.Components))
	}
}

func TestHandleHealth_Returns200(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	handleHealth(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}
