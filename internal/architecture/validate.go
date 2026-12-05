package architecture

import (
	"fmt"

	"archsim/internal/components"
	"archsim/internal/graph"
)

// ErrorKind distinguishes malformed input (400: bad JSON shape, unknown
// type/field, exceeding size limits) from a well-formed but semantically
// invalid graph (422: cycle, disconnected node, ambiguous entry point). The
// API layer maps these to HTTP status codes.
type ErrorKind string

const (
	ErrMalformedInput ErrorKind = "malformed_input"
	ErrInvalidGraph   ErrorKind = "invalid_graph"
)

// ValidationError is returned by Validate for any input/graph problem.
type ValidationError struct {
	Kind    ErrorKind
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func malformed(format string, args ...any) *ValidationError {
	return &ValidationError{Kind: ErrMalformedInput, Message: fmt.Sprintf(format, args...)}
}

func invalidGraph(format string, args ...any) *ValidationError {
	return &ValidationError{Kind: ErrInvalidGraph, Message: fmt.Sprintf(format, args...)}
}

// Validate checks cfg for structural and semantic validity and returns a
// normalized Architecture. entryNodeID may be empty, in which case it is
// inferred as the architecture's unique zero-indegree node — if there is
// no such unique node, the client must specify one explicitly.
func Validate(cfg Config, entryNodeID string) (*Architecture, error) {
	if len(cfg.Nodes) == 0 {
		return nil, malformed("architecture must contain at least one node")
	}
	if len(cfg.Nodes) > MaxNodes {
		return nil, malformed("architecture has %d nodes, exceeding the maximum of %d", len(cfg.Nodes), MaxNodes)
	}
	if len(cfg.Edges) > MaxEdges {
		return nil, malformed("architecture has %d edges, exceeding the maximum of %d", len(cfg.Edges), MaxEdges)
	}

	nodes := make(map[string]Node, len(cfg.Nodes))
	nodeIDs := make([]string, 0, len(cfg.Nodes))
	for _, n := range cfg.Nodes {
		if n.ID == "" {
			return nil, malformed("every node must have a non-empty id")
		}
		if _, dup := nodes[n.ID]; dup {
			return nil, malformed("duplicate node id %q", n.ID)
		}

		t := components.Type(n.Type)
		if !t.Valid() {
			return nil, malformed("node %q has unknown component type %q", n.ID, n.Type)
		}

		normalizedConfig, err := components.ValidateConfig(t, n.Config)
		if err != nil {
			return nil, malformed("node %q: %v", n.ID, err)
		}

		nodes[n.ID] = Node{ID: n.ID, Type: t, Name: n.Name, Config: normalizedConfig}
		nodeIDs = append(nodeIDs, n.ID)
	}

	edges := make([]Edge, 0, len(cfg.Edges))
	graphEdges := make([]graph.Edge, 0, len(cfg.Edges))
	for _, e := range cfg.Edges {
		if _, ok := nodes[e.Source]; !ok {
			return nil, malformed("edge %q references unknown source node %q", e.ID, e.Source)
		}
		if _, ok := nodes[e.Target]; !ok {
			return nil, malformed("edge %q references unknown target node %q", e.ID, e.Target)
		}
		if e.Source == e.Target {
			return nil, invalidGraph("edge %q is a self-loop on node %q, which is not allowed", e.ID, e.Source)
		}

		weight := DefaultEdgeWeight
		if e.Weight != nil {
			weight = *e.Weight
			if weight <= 0 || weight > 1 {
				return nil, malformed("edge %q weight must be greater than 0 and at most 1, got %v", e.ID, weight)
			}
		}

		edges = append(edges, Edge{ID: e.ID, Source: e.Source, Target: e.Target, Weight: weight})
		graphEdges = append(graphEdges, graph.Edge{From: e.Source, To: e.Target})
	}

	g, err := graph.New(nodeIDs, graphEdges)
	if err != nil {
		// graph.New only fails on conditions we've already checked above
		// (unknown node reference, self-loop), but handle defensively.
		return nil, invalidGraph("%v", err)
	}

	if _, err := g.TopoOrder(); err != nil {
		return nil, invalidGraph("architecture contains a cycle")
	}

	resolvedEntry, err := resolveEntryNode(g, nodeIDs, entryNodeID)
	if err != nil {
		return nil, err
	}

	reachable := g.ReachableFrom(resolvedEntry)
	for _, id := range nodeIDs {
		if !reachable[id] {
			return nil, invalidGraph("node %q is not reachable from entry node %q", id, resolvedEntry)
		}
	}

	return &Architecture{Nodes: nodes, Edges: edges, EntryNodeID: resolvedEntry}, nil
}

func resolveEntryNode(g *graph.Graph, nodeIDs []string, entryNodeID string) (string, error) {
	if entryNodeID != "" {
		found := false
		for _, id := range nodeIDs {
			if id == entryNodeID {
				found = true
				break
			}
		}
		if !found {
			return "", malformed("entry_node_id %q does not refer to any node in the architecture", entryNodeID)
		}
		if g.InDegree(entryNodeID) != 0 {
			return "", invalidGraph("entry node %q has incoming edges; the entry point must be a true source", entryNodeID)
		}
		return entryNodeID, nil
	}

	var candidates []string
	for _, id := range nodeIDs {
		if g.InDegree(id) == 0 {
			candidates = append(candidates, id)
		}
	}
	switch len(candidates) {
	case 1:
		return candidates[0], nil
	case 0:
		return "", invalidGraph("no node has zero incoming edges; specify entry_node_id explicitly")
	default:
		return "", invalidGraph("multiple nodes (%v) have zero incoming edges; specify entry_node_id explicitly", candidates)
	}
}
