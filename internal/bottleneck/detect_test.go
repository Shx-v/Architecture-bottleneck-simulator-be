package bottleneck

import (
	"testing"

	"archsim/internal/components"
	"archsim/internal/simulation"
)

func stepWith(second int, offeredRPS float64, nodes map[string]components.NodeStats) simulation.StepResult {
	return simulation.StepResult{Second: second, OfferedRPS: offeredRPS, Nodes: nodes}
}

func TestDetect_PicksHighestPeakUtilizationAsPrimary(t *testing.T) {
	result := &simulation.Result{Steps: []simulation.StepResult{
		stepWith(0, 100, map[string]components.NodeStats{
			"api": {Utilization: 0.3},
			"db":  {Utilization: 0.9},
		}),
	}}

	det := Detect(result)
	if det.BottleneckNodeID != "db" {
		t.Fatalf("expected db to be the primary bottleneck, got %q", det.BottleneckNodeID)
	}
	if det.Severity != SeverityNearCapacity {
		t.Errorf("expected near_capacity severity at 0.9 utilization, got %s", det.Severity)
	}
}

func TestDetect_TiesBrokenByEarliestSaturation(t *testing.T) {
	result := &simulation.Result{Steps: []simulation.StepResult{
		stepWith(0, 100, map[string]components.NodeStats{
			"api": {Utilization: 1.0, Saturated: true},
			"db":  {Utilization: 0.5, Saturated: false},
		}),
		stepWith(1, 200, map[string]components.NodeStats{
			"api": {Utilization: 1.0, Saturated: true},
			"db":  {Utilization: 1.0, Saturated: true}, // db saturates one second later
		}),
	}}

	det := Detect(result)
	if det.BottleneckNodeID != "api" {
		t.Fatalf("expected api (saturated first) to win the tie, got %q", det.BottleneckNodeID)
	}
	if det.FirstSaturatedAtSecond != 0 {
		t.Errorf("expected first saturation at second 0, got %d", det.FirstSaturatedAtSecond)
	}
}

func TestDetect_NoSaturation_FallsBackToClosestToCapacity(t *testing.T) {
	result := &simulation.Result{Steps: []simulation.StepResult{
		stepWith(0, 10, map[string]components.NodeStats{
			"api": {Utilization: 0.1},
			"db":  {Utilization: 0.05},
		}),
	}}

	det := Detect(result)
	if det.BottleneckNodeID != "api" {
		t.Fatalf("expected api (higher utilization) to be reported, got %q", det.BottleneckNodeID)
	}
	if det.Severity != SeverityHealthy {
		t.Errorf("expected healthy severity, got %s", det.Severity)
	}
	if det.FirstSaturatedAtSecond != -1 {
		t.Errorf("expected no saturation recorded, got second %d", det.FirstSaturatedAtSecond)
	}
}

func TestDetect_RankedNodesSortedDescending(t *testing.T) {
	result := &simulation.Result{Steps: []simulation.StepResult{
		stepWith(0, 100, map[string]components.NodeStats{
			"a": {Utilization: 0.2},
			"b": {Utilization: 0.9},
			"c": {Utilization: 0.5},
		}),
	}}

	det := Detect(result)
	if len(det.RankedNodes) != 3 {
		t.Fatalf("expected 3 ranked nodes, got %d", len(det.RankedNodes))
	}
	for i := 1; i < len(det.RankedNodes); i++ {
		if det.RankedNodes[i-1].PeakUtilization < det.RankedNodes[i].PeakUtilization {
			t.Fatalf("expected descending order, got %v", det.RankedNodes)
		}
	}
}

func TestDetect_EarliestSaturationWinsOverLaterHigherUtilization(t *testing.T) {
	// Mirrors a real ramp-up past total system capacity: the entry node has
	// nothing upstream to cap its own arrival, so its utilization keeps
	// climbing indefinitely and eventually exceeds every other node's —
	// but a downstream node with less capacity saturated first and is the
	// true root-cause bottleneck.
	result := &simulation.Result{Steps: []simulation.StepResult{
		stepWith(0, 400, map[string]components.NodeStats{
			"entry": {Utilization: 0.4},
			"db":    {Utilization: 0.8},
		}),
		stepWith(1, 600, map[string]components.NodeStats{
			"entry": {Utilization: 0.6},
			"db":    {Utilization: 1.0, Saturated: true}, // db saturates first
		}),
		stepWith(2, 2000, map[string]components.NodeStats{
			"entry": {Utilization: 2.0, Saturated: true}, // entry eventually far exceeds db's utilization
			"db":    {Utilization: 1.2, Saturated: true},
		}),
	}}

	det := Detect(result)
	if det.BottleneckNodeID != "db" {
		t.Fatalf("expected db (saturated first) to be the primary bottleneck despite lower eventual peak utilization, got %q (peak entry=%v, peak db=%v)",
			det.BottleneckNodeID, 2.0, 1.2)
	}
	if det.FirstSaturatedAtSecond != 1 {
		t.Errorf("expected first saturation at second 1, got %d", det.FirstSaturatedAtSecond)
	}
}

func TestDetect_EmptyResult(t *testing.T) {
	det := Detect(&simulation.Result{})
	if det.Severity != SeverityHealthy {
		t.Errorf("expected healthy severity for empty result, got %s", det.Severity)
	}
	if det.FirstSaturatedAtSecond != -1 {
		t.Errorf("expected -1 for empty result, got %d", det.FirstSaturatedAtSecond)
	}
}
