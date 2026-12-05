package architecture

import (
	"testing"

	"archsim/internal/components"
)

func weightPtr(w float64) *float64 { return &w }

// canonicalConfig returns the doc's own example: LB -> API -> {cache, DB}.
func canonicalConfig() Config {
	return Config{
		Nodes: []NodeConfig{
			{ID: "lb-1", Type: "load_balancer", Name: "Edge LB", Config: map[string]float64{}},
			{ID: "api-1", Type: "api_server", Name: "API Server", Config: map[string]float64{"instances": 3}},
			{ID: "cache-1", Type: "cache", Name: "Redis Cache", Config: map[string]float64{}},
			{ID: "db-1", Type: "database", Name: "Postgres Primary", Config: map[string]float64{}},
		},
		Edges: []EdgeConfig{
			{ID: "e1", Source: "lb-1", Target: "api-1"},
			{ID: "e2", Source: "api-1", Target: "cache-1", Weight: weightPtr(0.8)},
			{ID: "e3", Source: "api-1", Target: "db-1"},
		},
	}
}

func TestValidate_CanonicalExample_InfersEntryNode(t *testing.T) {
	arch, err := Validate(canonicalConfig(), "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if arch.EntryNodeID != "lb-1" {
		t.Errorf("expected inferred entry node lb-1, got %q", arch.EntryNodeID)
	}
	if len(arch.Nodes) != 4 {
		t.Errorf("expected 4 nodes, got %d", len(arch.Nodes))
	}
	if arch.Nodes["api-1"].Config[components.FieldInstances] != 3 {
		t.Errorf("expected api-1 instances=3, got %v", arch.Nodes["api-1"].Config[components.FieldInstances])
	}
}

func TestValidate_ExplicitEntryNodeAccepted(t *testing.T) {
	arch, err := Validate(canonicalConfig(), "lb-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if arch.EntryNodeID != "lb-1" {
		t.Errorf("expected entry node lb-1, got %q", arch.EntryNodeID)
	}
}

func TestValidate_RejectsEmptyArchitecture(t *testing.T) {
	_, err := Validate(Config{}, "")
	assertKind(t, err, ErrMalformedInput)
}

func TestValidate_RejectsTooManyNodes(t *testing.T) {
	cfg := Config{}
	for i := 0; i < MaxNodes+1; i++ {
		cfg.Nodes = append(cfg.Nodes, NodeConfig{ID: idFor(i), Type: "cache"})
	}
	_, err := Validate(cfg, "")
	assertKind(t, err, ErrMalformedInput)
}

func TestValidate_RejectsDuplicateNodeID(t *testing.T) {
	cfg := Config{Nodes: []NodeConfig{
		{ID: "a", Type: "cache"},
		{ID: "a", Type: "database"},
	}}
	_, err := Validate(cfg, "")
	assertKind(t, err, ErrMalformedInput)
}

func TestValidate_RejectsUnknownComponentType(t *testing.T) {
	cfg := Config{Nodes: []NodeConfig{{ID: "a", Type: "blob_storage"}}}
	_, err := Validate(cfg, "")
	assertKind(t, err, ErrMalformedInput)
}

func TestValidate_RejectsEdgeToUnknownNode(t *testing.T) {
	cfg := Config{
		Nodes: []NodeConfig{{ID: "a", Type: "cache"}},
		Edges: []EdgeConfig{{ID: "e1", Source: "a", Target: "ghost"}},
	}
	_, err := Validate(cfg, "")
	assertKind(t, err, ErrMalformedInput)
}

func TestValidate_RejectsOutOfRangeEdgeWeight(t *testing.T) {
	cfg := Config{
		Nodes: []NodeConfig{{ID: "a", Type: "cache"}, {ID: "b", Type: "database"}},
		Edges: []EdgeConfig{{ID: "e1", Source: "a", Target: "b", Weight: weightPtr(1.5)}},
	}
	_, err := Validate(cfg, "")
	assertKind(t, err, ErrMalformedInput)
}

func TestValidate_RejectsSelfLoop(t *testing.T) {
	cfg := Config{
		Nodes: []NodeConfig{{ID: "a", Type: "cache"}},
		Edges: []EdgeConfig{{ID: "e1", Source: "a", Target: "a"}},
	}
	_, err := Validate(cfg, "")
	assertKind(t, err, ErrInvalidGraph)
}

func TestValidate_RejectsCycle(t *testing.T) {
	cfg := Config{
		Nodes: []NodeConfig{{ID: "a", Type: "cache"}, {ID: "b", Type: "database"}},
		Edges: []EdgeConfig{
			{ID: "e1", Source: "a", Target: "b"},
			{ID: "e2", Source: "b", Target: "a"},
		},
	}
	_, err := Validate(cfg, "")
	assertKind(t, err, ErrInvalidGraph)
}

func TestValidate_RejectsDisconnectedNode(t *testing.T) {
	cfg := Config{
		Nodes: []NodeConfig{
			{ID: "a", Type: "load_balancer"},
			{ID: "b", Type: "database"},
			{ID: "orphan", Type: "cache"},
		},
		Edges: []EdgeConfig{{ID: "e1", Source: "a", Target: "b"}},
	}
	_, err := Validate(cfg, "a")
	assertKind(t, err, ErrInvalidGraph)
}

func TestValidate_RejectsAmbiguousEntryNode(t *testing.T) {
	// Two zero-indegree nodes, no entryNodeID given.
	cfg := Config{
		Nodes: []NodeConfig{
			{ID: "a", Type: "load_balancer"},
			{ID: "b", Type: "load_balancer"},
			{ID: "c", Type: "database"},
		},
		Edges: []EdgeConfig{
			{ID: "e1", Source: "a", Target: "c"},
			{ID: "e2", Source: "b", Target: "c"},
		},
	}
	_, err := Validate(cfg, "")
	assertKind(t, err, ErrInvalidGraph)
}

func TestValidate_RejectsEntryNodeWithIncomingEdges(t *testing.T) {
	cfg := canonicalConfig()
	_, err := Validate(cfg, "api-1") // api-1 has an incoming edge from lb-1
	assertKind(t, err, ErrInvalidGraph)
}

func TestValidate_RejectsUnknownExplicitEntryNode(t *testing.T) {
	_, err := Validate(canonicalConfig(), "does-not-exist")
	assertKind(t, err, ErrMalformedInput)
}

func assertKind(t *testing.T, err error, want ErrorKind) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected a %s error, got nil", want)
	}
	ve, ok := err.(*ValidationError)
	if !ok {
		t.Fatalf("expected *ValidationError, got %T: %v", err, err)
	}
	if ve.Kind != want {
		t.Fatalf("expected error kind %s, got %s (%v)", want, ve.Kind, ve.Message)
	}
}

func idFor(i int) string {
	return "n" + string(rune('A'+i%26)) + string(rune('0'+i/26))
}
