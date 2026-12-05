// Package reporting assembles the final JSON-serializable report from a
// completed simulation run and its bottleneck detection, including the
// percentile summary figures derived from the sampled timeseries.
package reporting

import (
	"math"
	"sort"

	"archsim/internal/architecture"
	"archsim/internal/bottleneck"
	"archsim/internal/components"
	"archsim/internal/simulation"
)

type NodeStepStats struct {
	ArrivalRPS  float64 `json:"arrival_rps"`
	Utilization float64 `json:"utilization"`
	LatencyMS   float64 `json:"latency_ms"`
	Saturated   bool    `json:"saturated"`
}

type TimeseriesPoint struct {
	Second            int                      `json:"second"`
	OfferedRPS        float64                  `json:"offered_rps"`
	AchievedRPS       float64                  `json:"achieved_rps"`
	EndToEndLatencyMS float64                  `json:"end_to_end_latency_ms"`
	Nodes             map[string]NodeStepStats `json:"nodes"`
}

type Summary struct {
	OverallThroughputRPS float64 `json:"overall_throughput_rps"`
	LatencyMSP50         float64 `json:"latency_ms_p50"`
	LatencyMSP95         float64 `json:"latency_ms_p95"`
	MaxLatencyMS         float64 `json:"max_latency_ms"`
	DurationSeconds      int     `json:"duration_seconds"`
}

type RankedNode struct {
	NodeID          string  `json:"node_id"`
	PeakUtilization float64 `json:"peak_utilization"`
}

type Bottleneck struct {
	BottleneckNodeID       string       `json:"bottleneck_node_id"`
	BottleneckNodeName     string       `json:"bottleneck_node_name"`
	Severity               string       `json:"severity"`
	PeakUtilization        float64      `json:"peak_utilization"`
	FirstSaturatedAtRPS    float64      `json:"first_saturated_at_rps"`
	FirstSaturatedAtSecond int          `json:"first_saturated_at_second"`
	Reason                 string       `json:"reason"`
	Suggestions            []string     `json:"suggestions"`
	RankedNodes            []RankedNode `json:"ranked_nodes"`
}

type Report struct {
	Summary    Summary           `json:"summary"`
	Timeseries []TimeseriesPoint `json:"timeseries"`
	Bottleneck Bottleneck        `json:"bottleneck"`
	Warnings   []string          `json:"warnings"`
}

// Build assembles the final Report from a completed simulation run, its
// bottleneck detection/explanation, and any soft (non-fatal) warnings
// accumulated during request handling.
func Build(result *simulation.Result, exp bottleneck.Explanation, warnings []string) Report {
	timeseries := make([]TimeseriesPoint, 0, len(result.Steps))
	latencies := make([]float64, 0, len(result.Steps))
	var totalThroughput, maxLatency float64
	durationSeconds := 0

	for _, step := range result.Steps {
		nodeStats := make(map[string]NodeStepStats, len(step.Nodes))
		for id, s := range step.Nodes {
			nodeStats[id] = NodeStepStats{
				ArrivalRPS:  s.ArrivalRPS,
				Utilization: s.Utilization,
				LatencyMS:   finiteOrSentinel(s.LatencyMS),
				Saturated:   s.Saturated,
			}
		}

		e2e := finiteOrSentinel(step.EndToEndLatencyMS)
		timeseries = append(timeseries, TimeseriesPoint{
			Second:            step.Second,
			OfferedRPS:        step.OfferedRPS,
			AchievedRPS:       step.AchievedRPS,
			EndToEndLatencyMS: e2e,
			Nodes:             nodeStats,
		})

		latencies = append(latencies, e2e)
		totalThroughput += step.AchievedRPS
		if e2e > maxLatency {
			maxLatency = e2e
		}
		if step.Second+1 > durationSeconds {
			durationSeconds = step.Second + 1
		}
	}

	avgThroughput := 0.0
	if len(result.Steps) > 0 {
		avgThroughput = totalThroughput / float64(len(result.Steps))
	}

	return Report{
		Summary: Summary{
			OverallThroughputRPS: avgThroughput,
			LatencyMSP50:         percentile(latencies, 0.50),
			LatencyMSP95:         percentile(latencies, 0.95),
			MaxLatencyMS:         maxLatency,
			DurationSeconds:      durationSeconds,
		},
		Timeseries: timeseries,
		Bottleneck: toBottleneckDTO(exp),
		Warnings:   warnings,
	}
}

func toBottleneckDTO(exp bottleneck.Explanation) Bottleneck {
	ranked := make([]RankedNode, 0, len(exp.RankedNodes))
	for _, rn := range exp.RankedNodes {
		ranked = append(ranked, RankedNode{NodeID: rn.NodeID, PeakUtilization: rn.PeakUtilization})
	}
	return Bottleneck{
		BottleneckNodeID:       exp.NodeID,
		BottleneckNodeName:     exp.NodeName,
		Severity:               string(exp.Severity),
		PeakUtilization:        exp.PeakUtilization,
		FirstSaturatedAtRPS:    exp.FirstSaturatedAtRPS,
		FirstSaturatedAtSecond: exp.FirstSaturatedAtSecond,
		Reason:                 exp.Reason,
		Suggestions:            exp.Suggestions,
		RankedNodes:            ranked,
	}
}

// finiteOrSentinel replaces +Inf (a saturated node's queueing delay is
// reported as unbounded internally) with a large finite sentinel, since
// +Inf is not valid JSON.
func finiteOrSentinel(v float64) float64 {
	if math.IsInf(v, 1) {
		return 999_999
	}
	return v
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	vals := append([]float64(nil), sorted...)
	sort.Float64s(vals)
	idx := int(math.Ceil(p*float64(len(vals)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(vals) {
		idx = len(vals) - 1
	}
	return vals[idx]
}

// WarnOnSuspiciousConfig returns soft warnings for technically-valid but
// likely-mistaken configuration, e.g. a cache with hit_ratio 0.
func WarnOnSuspiciousConfig(arch *architecture.Architecture) []string {
	var warnings []string
	for id, node := range arch.Nodes {
		if node.Type == components.TypeCache && node.Config[components.FieldHitRatio] == 0 {
			warnings = append(warnings, "node "+id+" is a cache configured with hit_ratio=0, making it a pure pass-through; consider setting a realistic hit ratio")
		}
	}
	return warnings
}
