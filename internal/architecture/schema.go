package architecture

import "archsim/internal/components"

// Config is the wire-level (JSON) shape of an architecture submitted by a
// client. It is deliberately lenient (e.g. optional edge weight) — Validate
// turns it into a normalized Architecture or returns a descriptive error.
type Config struct {
	Nodes []NodeConfig `json:"nodes"`
	Edges []EdgeConfig `json:"edges"`
}

type NodeConfig struct {
	ID     string             `json:"id"`
	Type   string             `json:"type"`
	Name   string             `json:"name"`
	Config map[string]float64 `json:"config"`
}

type EdgeConfig struct {
	ID     string   `json:"id"`
	Source string   `json:"source"`
	Target string   `json:"target"`
	Weight *float64 `json:"weight,omitempty"`
}

// DefaultEdgeWeight is used when a client omits an edge's weight.
const DefaultEdgeWeight = 1.0

// Node is a normalized, fully-validated architecture node: its config has
// been checked against its component type's field specs and defaulted.
type Node struct {
	ID     string
	Type   components.Type
	Name   string
	Config map[string]float64
}

// Edge is a normalized, fully-validated edge with its weight resolved.
type Edge struct {
	ID     string
	Source string
	Target string
	Weight float64
}

// Architecture is a validated architecture: a DAG of Nodes/Edges with a
// confirmed entry point and no unreachable nodes.
type Architecture struct {
	Nodes       map[string]Node
	Edges       []Edge
	EntryNodeID string
}
