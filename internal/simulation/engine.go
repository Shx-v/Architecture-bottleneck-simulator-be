package simulation

import (
	"fmt"

	"archsim/internal/architecture"
	"archsim/internal/graph"
	"archsim/internal/traffic"
)

// Result is the full output of a simulation run: one StepResult per time
// step, in order.
type Result struct {
	Steps []StepResult
}

// Simulate runs trafficCfg's sampled arrival rate through arch, step by
// step, and returns the full per-step result series.
func Simulate(arch *architecture.Architecture, trafficCfg traffic.Config) (*Result, error) {
	nodeIDs := make([]string, 0, len(arch.Nodes))
	for id := range arch.Nodes {
		nodeIDs = append(nodeIDs, id)
	}
	graphEdges := make([]graph.Edge, 0, len(arch.Edges))
	for _, e := range arch.Edges {
		graphEdges = append(graphEdges, graph.Edge{From: e.Source, To: e.Target})
	}

	g, err := graph.New(nodeIDs, graphEdges)
	if err != nil {
		return nil, fmt.Errorf("rebuilding graph from validated architecture: %w", err)
	}
	topoOrder, err := g.TopoOrder()
	if err != nil {
		return nil, fmt.Errorf("rebuilding topo order from validated architecture: %w", err)
	}

	steps := trafficCfg.Steps()
	result := &Result{Steps: make([]StepResult, 0, steps)}

	for i := 0; i < steps; i++ {
		second := i * trafficCfg.StepSeconds
		offeredRPS, err := trafficCfg.Sample(second)
		if err != nil {
			return nil, err
		}
		result.Steps = append(result.Steps, runStep(arch, g, topoOrder, offeredRPS, second))
	}

	return result, nil
}
