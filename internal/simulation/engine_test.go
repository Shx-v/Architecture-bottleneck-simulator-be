package simulation

import (
	"math"
	"testing"

	"archsim/internal/architecture"
	"archsim/internal/traffic"
)

func TestSimulate_LinearChain_ConstantTraffic_SteadyStateEveryStep(t *testing.T) {
	cfg := architecture.Config{
		Nodes: []architecture.NodeConfig{
			{ID: "lb", Type: "load_balancer", Config: map[string]float64{"max_throughput_rps": 10000, "overhead_ms": 1}},
			{ID: "api", Type: "api_server", Config: map[string]float64{"instances": 1, "capacity_per_instance_rps": 1000, "base_latency_ms": 20}},
			{ID: "db", Type: "database", Config: map[string]float64{"max_throughput_rps": 500, "base_latency_ms": 10}},
		},
		Edges: []architecture.EdgeConfig{
			{ID: "e1", Source: "lb", Target: "api"},
			{ID: "e2", Source: "api", Target: "db"},
		},
	}
	arch, err := architecture.Validate(cfg, "")
	if err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}

	trafficCfg := traffic.Config{
		Pattern:         traffic.Constant,
		DurationSeconds: 3,
		StepSeconds:     1,
		Params:          traffic.Params{RPS: 100},
	}

	result, err := Simulate(arch, trafficCfg)
	if err != nil {
		t.Fatalf("unexpected simulation error: %v", err)
	}
	if len(result.Steps) != 3 {
		t.Fatalf("expected 3 steps, got %d", len(result.Steps))
	}

	// Hand-derived expected values for a linear chain at constant 100 rps,
	// none of the three nodes saturated:
	// lb:  rho=100/10000=0.01,  Wq_ms=(0.01/(10000-100))*1000
	// api: rho=100/1000=0.1,    Wq_ms=(0.1/(1000-100))*1000
	// db:  rho=100/500=0.2,     Wq_ms=(0.2/(500-100))*1000
	lbLatency := 1 + (0.01/(10000-100))*1000
	apiLatency := 20 + (0.1/(1000-100))*1000
	dbLatency := 10 + (0.2/(500-100))*1000
	wantEndToEnd := lbLatency + apiLatency + dbLatency // linear chain: sum, not max, since there's no fan-out

	for _, step := range result.Steps {
		if step.OfferedRPS != 100 {
			t.Errorf("second %d: offered=%v, want 100", step.Second, step.OfferedRPS)
		}
		if step.AchievedRPS != 100 {
			t.Errorf("second %d: achieved=%v, want 100 (nothing saturated)", step.Second, step.AchievedRPS)
		}
		if math.Abs(step.Nodes["lb"].LatencyMS-lbLatency) > 1e-6 {
			t.Errorf("second %d: lb latency=%v, want %v", step.Second, step.Nodes["lb"].LatencyMS, lbLatency)
		}
		if math.Abs(step.Nodes["api"].LatencyMS-apiLatency) > 1e-6 {
			t.Errorf("second %d: api latency=%v, want %v", step.Second, step.Nodes["api"].LatencyMS, apiLatency)
		}
		if math.Abs(step.Nodes["db"].LatencyMS-dbLatency) > 1e-6 {
			t.Errorf("second %d: db latency=%v, want %v", step.Second, step.Nodes["db"].LatencyMS, dbLatency)
		}
		if math.Abs(step.EndToEndLatencyMS-wantEndToEnd) > 1e-6 {
			t.Errorf("second %d: end-to-end=%v, want %v", step.Second, step.EndToEndLatencyMS, wantEndToEnd)
		}
	}
}

func TestSimulate_RampUp_ThroughputTracksOfferedLoadUntilSaturation(t *testing.T) {
	cfg := architecture.Config{
		Nodes: []architecture.NodeConfig{
			{ID: "api", Type: "api_server", Config: map[string]float64{"instances": 1, "capacity_per_instance_rps": 1000, "base_latency_ms": 5}},
		},
	}
	arch, err := architecture.Validate(cfg, "api")
	if err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}

	trafficCfg := traffic.Config{
		Pattern:         traffic.RampUp,
		DurationSeconds: 10,
		StepSeconds:     1,
		Params:          traffic.Params{StartRPS: 0, EndRPS: 2000}, // ramps past the 1000 rps capacity
	}

	result, err := Simulate(arch, trafficCfg)
	if err != nil {
		t.Fatalf("unexpected simulation error: %v", err)
	}

	sawSaturation := false
	for _, step := range result.Steps {
		if step.Nodes["api"].Saturated {
			sawSaturation = true
			if step.AchievedRPS > 1000+1e-9 {
				t.Errorf("second %d: achieved=%v exceeds capacity 1000 while saturated", step.Second, step.AchievedRPS)
			}
		} else if step.AchievedRPS != step.OfferedRPS {
			t.Errorf("second %d: not saturated but achieved(%v) != offered(%v)", step.Second, step.AchievedRPS, step.OfferedRPS)
		}
	}
	if !sawSaturation {
		t.Error("expected the api node to saturate at some point during the ramp from 0 to 2000 rps against 1000 rps capacity")
	}
}
