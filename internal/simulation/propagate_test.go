package simulation

import (
	"math"
	"testing"

	"archsim/internal/architecture"
	"archsim/internal/components"
	"archsim/internal/graph"
)

// fanOutArch builds api -> {cache (weight 0.8), db (weight 1.0)}, with
// capacities high enough that only the api node's own capacity constrains
// flow (set per test).
func fanOutArch(apiCapacityRPS float64) (*architecture.Architecture, *graph.Graph, []string) {
	arch := &architecture.Architecture{
		EntryNodeID: "api",
		Nodes: map[string]architecture.Node{
			"api": {
				ID: "api", Type: components.TypeAPIServer,
				Config: map[string]float64{
					components.FieldInstances:              1,
					components.FieldCapacityPerInstanceRPS: apiCapacityRPS,
					components.FieldBaseLatencyMS:          0,
				},
			},
			"cache": {
				ID: "cache", Type: components.TypeCache,
				Config: map[string]float64{
					components.FieldMaxThroughputRPS: 1_000_000,
					components.FieldLatencyMS:        0,
					components.FieldHitRatio:         1,
				},
			},
			"db": {
				ID: "db", Type: components.TypeDatabase,
				Config: map[string]float64{
					components.FieldMaxThroughputRPS: 1_000_000,
					components.FieldBaseLatencyMS:    0,
				},
			},
		},
		Edges: []architecture.Edge{
			{ID: "e1", Source: "api", Target: "cache", Weight: 0.8},
			{ID: "e2", Source: "api", Target: "db", Weight: 1.0},
		},
	}

	g, err := graph.New([]string{"api", "cache", "db"}, []graph.Edge{
		{From: "api", To: "cache"},
		{From: "api", To: "db"},
	})
	if err != nil {
		panic(err)
	}
	order, err := g.TopoOrder()
	if err != nil {
		panic(err)
	}
	return arch, g, order
}

func TestRunStep_FanOutSplitsArrivalByIndependentWeights(t *testing.T) {
	arch, g, order := fanOutArch(1_000_000) // api capacity far above offered load
	step := runStep(arch, g, order, 100, 0)

	if math.Abs(step.Nodes["cache"].ArrivalRPS-80) > 1e-9 {
		t.Errorf("cache arrival: got %v, want 80 (100 * 0.8)", step.Nodes["cache"].ArrivalRPS)
	}
	if math.Abs(step.Nodes["db"].ArrivalRPS-100) > 1e-9 {
		t.Errorf("db arrival: got %v, want 100 (100 * 1.0)", step.Nodes["db"].ArrivalRPS)
	}
}

func TestRunStep_SaturatedUpstreamCapsDownstreamArrival(t *testing.T) {
	arch, g, order := fanOutArch(50) // api can only forward 50 rps even though offered 100
	step := runStep(arch, g, order, 100, 0)

	if !step.Nodes["api"].Saturated {
		t.Fatal("expected api to be saturated")
	}
	if math.Abs(step.Nodes["api"].OutflowRPS-50) > 1e-9 {
		t.Fatalf("api outflow: got %v, want 50 (capped at capacity)", step.Nodes["api"].OutflowRPS)
	}
	if math.Abs(step.Nodes["cache"].ArrivalRPS-40) > 1e-9 {
		t.Errorf("cache arrival: got %v, want 40 (capped 50 * 0.8), not 80", step.Nodes["cache"].ArrivalRPS)
	}
	if math.Abs(step.Nodes["db"].ArrivalRPS-50) > 1e-9 {
		t.Errorf("db arrival: got %v, want 50 (capped 50 * 1.0), not 100", step.Nodes["db"].ArrivalRPS)
	}
}

func TestAttributeLatency_FanOutUsesMaxOfChildrenNotSum(t *testing.T) {
	arch, g, order := fanOutArch(1_000_000)
	step := runStep(arch, g, order, 10, 0)

	dbLatency := step.Nodes["db"].LatencyMS
	cacheLatency := step.Nodes["cache"].LatencyMS
	apiLatency := step.Nodes["api"].LatencyMS

	wantEndToEnd := apiLatency + math.Max(dbLatency, cacheLatency)
	if math.Abs(step.EndToEndLatencyMS-wantEndToEnd) > 1e-9 {
		t.Errorf("end-to-end latency: got %v, want %v (api + max(cache,db), not sum)", step.EndToEndLatencyMS, wantEndToEnd)
	}
}
