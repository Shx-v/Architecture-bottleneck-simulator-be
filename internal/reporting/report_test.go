package reporting

import (
	"math"
	"testing"

	"archsim/internal/architecture"
	"archsim/internal/bottleneck"
	"archsim/internal/components"
	"archsim/internal/simulation"
)

func TestBuild_SummaryAggregatesAcrossSteps(t *testing.T) {
	result := &simulation.Result{Steps: []simulation.StepResult{
		{Second: 0, OfferedRPS: 100, AchievedRPS: 100, EndToEndLatencyMS: 10, Nodes: map[string]components.NodeStats{}},
		{Second: 1, OfferedRPS: 100, AchievedRPS: 100, EndToEndLatencyMS: 20, Nodes: map[string]components.NodeStats{}},
		{Second: 2, OfferedRPS: 100, AchievedRPS: 100, EndToEndLatencyMS: 30, Nodes: map[string]components.NodeStats{}},
	}}

	report := Build(result, bottleneck.Explanation{}, nil)

	if report.Summary.OverallThroughputRPS != 100 {
		t.Errorf("throughput: got %v, want 100", report.Summary.OverallThroughputRPS)
	}
	if report.Summary.MaxLatencyMS != 30 {
		t.Errorf("max latency: got %v, want 30", report.Summary.MaxLatencyMS)
	}
	if report.Summary.DurationSeconds != 3 {
		t.Errorf("duration: got %d, want 3", report.Summary.DurationSeconds)
	}
	if len(report.Timeseries) != 3 {
		t.Errorf("timeseries length: got %d, want 3", len(report.Timeseries))
	}
}

func TestBuild_ReplacesInfiniteLatencyWithFiniteSentinel(t *testing.T) {
	result := &simulation.Result{Steps: []simulation.StepResult{
		{
			Second:            0,
			EndToEndLatencyMS: math.Inf(1),
			Nodes: map[string]components.NodeStats{
				"db": {LatencyMS: math.Inf(1), Saturated: true},
			},
		},
	}}

	report := Build(result, bottleneck.Explanation{}, nil)

	if math.IsInf(report.Timeseries[0].EndToEndLatencyMS, 1) {
		t.Error("expected end-to-end latency to be replaced with a finite sentinel")
	}
	if math.IsInf(report.Timeseries[0].Nodes["db"].LatencyMS, 1) {
		t.Error("expected node latency to be replaced with a finite sentinel")
	}
}

func TestPercentile_P50AndP95(t *testing.T) {
	vals := []float64{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	if got := percentile(vals, 0.50); got != 50 {
		t.Errorf("p50: got %v, want 50", got)
	}
	if got := percentile(vals, 0.95); got != 100 {
		t.Errorf("p95: got %v, want 100", got)
	}
}

func TestWarnOnSuspiciousConfig_FlagsZeroHitRatioCache(t *testing.T) {
	arch := &architecture.Architecture{
		Nodes: map[string]architecture.Node{
			"cache-1": {
				ID:   "cache-1",
				Type: components.TypeCache,
				Config: map[string]float64{
					components.FieldHitRatio: 0,
				},
			},
		},
	}

	warnings := WarnOnSuspiciousConfig(arch)
	if len(warnings) != 1 {
		t.Fatalf("expected 1 warning, got %d: %v", len(warnings), warnings)
	}
}

func TestWarnOnSuspiciousConfig_NoWarningForHealthyHitRatio(t *testing.T) {
	arch := &architecture.Architecture{
		Nodes: map[string]architecture.Node{
			"cache-1": {
				ID:   "cache-1",
				Type: components.TypeCache,
				Config: map[string]float64{
					components.FieldHitRatio: 0.8,
				},
			},
		},
	}

	warnings := WarnOnSuspiciousConfig(arch)
	if len(warnings) != 0 {
		t.Fatalf("expected no warnings, got %v", warnings)
	}
}
