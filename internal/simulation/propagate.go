// Package simulation orchestrates one simulation run: for each time step,
// it distributes arrival rate through the architecture graph (forward
// pass), evaluates each node's queueing model, then attributes end-to-end
// latency back through the graph (reverse pass, since parallel fan-out
// branches contribute their max, not their sum).
package simulation

import (
	"archsim/internal/architecture"
	"archsim/internal/components"
	"archsim/internal/graph"
)

// StepResult holds every node's stats for a single time step, plus the
// overall end-to-end figures for the architecture's entry node.
type StepResult struct {
	Second            int
	OfferedRPS        float64
	AchievedRPS       float64
	EndToEndLatencyMS float64
	Nodes             map[string]components.NodeStats
}

// runStep performs the forward (arrival-rate/utilization) and reverse
// (latency attribution) passes for one time step, given the entry node's
// offered arrival rate.
func runStep(arch *architecture.Architecture, g *graph.Graph, topoOrder []string, offeredRPS float64, second int) StepResult {
	arrival := make(map[string]float64, len(topoOrder))
	arrival[arch.EntryNodeID] = offeredRPS

	stats := make(map[string]components.NodeStats, len(topoOrder))

	for _, id := range topoOrder {
		node := arch.Nodes[id]
		nodeArrival := arrival[id] // zero if no incoming edges contributed (e.g. unreachable is already rejected at validation time)
		s := components.Evaluate(node.Type, node.Config, nodeArrival)
		stats[id] = s

		// Each outgoing edge's weight is an independent fraction of this
		// node's outflow forwarded down that edge (e.g. 80% of requests
		// also hit the cache, while 100% hit the database) — weights are
		// not normalized across sibling edges, since fan-out here models
		// "also calls" rather than mutually exclusive routing.
		for _, e := range arch.Edges {
			if e.Source != id {
				continue
			}
			arrival[e.Target] += s.OutflowRPS * e.Weight
		}
	}

	endToEnd := attributeLatency(arch, topoOrder, stats)

	return StepResult{
		Second:            second,
		OfferedRPS:        offeredRPS,
		AchievedRPS:       stats[arch.EntryNodeID].OutflowRPS,
		EndToEndLatencyMS: endToEnd[arch.EntryNodeID],
		Nodes:             stats,
	}
}

// attributeLatency walks topoOrder in reverse, computing each node's
// end-to-end latency as its own latency plus the max (not sum) end-to-end
// latency of its children, since fan-out children are called in parallel.
func attributeLatency(arch *architecture.Architecture, topoOrder []string, stats map[string]components.NodeStats) map[string]float64 {
	children := make(map[string][]string, len(arch.Nodes))
	for _, e := range arch.Edges {
		children[e.Source] = append(children[e.Source], e.Target)
	}

	endToEnd := make(map[string]float64, len(topoOrder))
	for i := len(topoOrder) - 1; i >= 0; i-- {
		id := topoOrder[i]
		maxChild := 0.0
		for _, child := range children[id] {
			if endToEnd[child] > maxChild {
				maxChild = endToEnd[child]
			}
		}
		endToEnd[id] = stats[id].LatencyMS + maxChild
	}
	return endToEnd
}
