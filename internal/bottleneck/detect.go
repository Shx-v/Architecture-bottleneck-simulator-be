// Package bottleneck ranks an architecture's nodes by saturation across a
// full simulation run and builds a structured (not free-text/LLM-generated)
// explanation of the primary bottleneck and what to try instead.
package bottleneck

import (
	"sort"

	"archsim/internal/simulation"
)

type Severity string

const (
	SeveritySaturated    Severity = "saturated"
	SeverityNearCapacity Severity = "near_capacity"
	SeverityHealthy      Severity = "healthy"
)

// RankedNode is one node's peak-utilization summary across the run.
type RankedNode struct {
	NodeID          string
	PeakUtilization float64
}

// Detection is the result of ranking every node in a simulation run.
type Detection struct {
	BottleneckNodeID       string
	Severity               Severity
	PeakUtilization        float64
	FirstSaturatedAtRPS    float64      // 0 if never saturated
	FirstSaturatedAtSecond int          // -1 if never saturated
	RankedNodes            []RankedNode // descending by peak utilization
}

type nodeTrack struct {
	peakUtilization        float64
	firstSaturatedAtRPS    float64
	firstSaturatedAtSecond int
}

// Detect scans every step of result and ranks nodes by peak utilization.
// The primary bottleneck is the node that saturates earliest (lowest
// first-saturated second), tie-broken by peak utilization: once traffic is
// pushed well past total system capacity, a node with nothing upstream to
// cap its own arrival rate (e.g. the entry node) will keep climbing in
// utilization indefinitely, which would make "highest peak utilization"
// alone misleadingly point at that node instead of whichever one actually
// ran out of capacity first and is the true root cause. If no node ever
// reaches saturation, the node closest to it is still reported so
// low-traffic runs produce a useful result, just with a lower severity.
func Detect(result *simulation.Result) Detection {
	tracks := make(map[string]*nodeTrack)

	for _, step := range result.Steps {
		for nodeID, stats := range step.Nodes {
			tr, ok := tracks[nodeID]
			if !ok {
				tr = &nodeTrack{firstSaturatedAtSecond: -1}
				tracks[nodeID] = tr
			}
			if stats.Utilization > tr.peakUtilization {
				tr.peakUtilization = stats.Utilization
			}
			if stats.Saturated && tr.firstSaturatedAtSecond == -1 {
				tr.firstSaturatedAtSecond = step.Second
				tr.firstSaturatedAtRPS = step.OfferedRPS
			}
		}
	}

	ranked := make([]RankedNode, 0, len(tracks))
	for id, tr := range tracks {
		ranked = append(ranked, RankedNode{NodeID: id, PeakUtilization: tr.peakUtilization})
	}
	sort.Slice(ranked, func(i, j int) bool {
		return ranked[i].PeakUtilization > ranked[j].PeakUtilization
	})

	if len(ranked) == 0 {
		return Detection{Severity: SeverityHealthy, FirstSaturatedAtSecond: -1}
	}

	primary := pickPrimary(ranked, tracks)
	tr := tracks[primary]

	return Detection{
		BottleneckNodeID:       primary,
		Severity:               severityFor(tr.peakUtilization),
		PeakUtilization:        tr.peakUtilization,
		FirstSaturatedAtRPS:    tr.firstSaturatedAtRPS,
		FirstSaturatedAtSecond: tr.firstSaturatedAtSecond,
		RankedNodes:            ranked,
	}
}

// pickPrimary picks the bottleneck: whichever node saturated earliest (by
// time step), tie-broken by peak utilization. If no node ever saturated,
// falls back to ranked[0], the highest peak-utilization node.
func pickPrimary(ranked []RankedNode, tracks map[string]*nodeTrack) string {
	best := ranked[0].NodeID
	bestTrack := tracks[best]

	for _, rn := range ranked[1:] {
		tr := tracks[rn.NodeID]
		switch {
		case tr.firstSaturatedAtSecond == -1:
			continue // never saturated, can't be a better (earlier) bottleneck
		case bestTrack.firstSaturatedAtSecond == -1:
			best, bestTrack = rn.NodeID, tr // first saturated candidate found
		case tr.firstSaturatedAtSecond < bestTrack.firstSaturatedAtSecond:
			best, bestTrack = rn.NodeID, tr // saturated strictly earlier
		case tr.firstSaturatedAtSecond == bestTrack.firstSaturatedAtSecond && tr.peakUtilization > bestTrack.peakUtilization:
			best, bestTrack = rn.NodeID, tr // same time, higher utilization wins the tie
		}
	}
	return best
}

func severityFor(peakUtilization float64) Severity {
	switch {
	case peakUtilization >= 1:
		return SeveritySaturated
	case peakUtilization >= 0.7:
		return SeverityNearCapacity
	default:
		return SeverityHealthy
	}
}
