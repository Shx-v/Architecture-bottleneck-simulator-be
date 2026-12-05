// Package graph provides pure, domain-agnostic directed graph algorithms
// (cycle detection, topological ordering, reachability) with no knowledge
// of architecture components or simulation semantics.
package graph

import "fmt"

// Edge is a directed edge from From to To.
type Edge struct {
	From string
	To   string
}

// Graph is a directed graph over a fixed set of node IDs.
type Graph struct {
	nodes    []string
	adj      map[string][]string
	indegree map[string]int
}

// New builds a Graph from a set of node IDs and directed edges. Every edge's
// From/To must be present in nodeIDs, and self-loops are rejected outright
// (degenerate cycles), since the caller's model never represents a node
// calling itself.
func New(nodeIDs []string, edges []Edge) (*Graph, error) {
	g := &Graph{
		nodes:    nodeIDs,
		adj:      make(map[string][]string, len(nodeIDs)),
		indegree: make(map[string]int, len(nodeIDs)),
	}

	known := make(map[string]bool, len(nodeIDs))
	for _, id := range nodeIDs {
		known[id] = true
		g.indegree[id] = 0
	}

	for _, e := range edges {
		if !known[e.From] {
			return nil, fmt.Errorf("edge references unknown node %q", e.From)
		}
		if !known[e.To] {
			return nil, fmt.Errorf("edge references unknown node %q", e.To)
		}
		if e.From == e.To {
			return nil, fmt.Errorf("self-loop on node %q is not allowed", e.From)
		}
		g.adj[e.From] = append(g.adj[e.From], e.To)
		g.indegree[e.To]++
	}

	return g, nil
}

// InDegree returns the number of incoming edges to id.
func (g *Graph) InDegree(id string) int {
	return g.indegree[id]
}

// TopoOrder returns the nodes in topological order (a valid processing order
// where every node appears after all of its predecessors). It returns an
// error if the graph contains a cycle.
func (g *Graph) TopoOrder() ([]string, error) {
	indegree := make(map[string]int, len(g.nodes))
	for id, d := range g.indegree {
		indegree[id] = d
	}

	queue := make([]string, 0, len(g.nodes))
	for _, id := range g.nodes {
		if indegree[id] == 0 {
			queue = append(queue, id)
		}
	}

	order := make([]string, 0, len(g.nodes))
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		order = append(order, id)

		for _, next := range g.adj[id] {
			indegree[next]--
			if indegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}

	if len(order) != len(g.nodes) {
		return nil, fmt.Errorf("graph contains a cycle")
	}
	return order, nil
}

// ReachableFrom returns the set of node IDs reachable from start by
// following directed edges forward, including start itself.
func (g *Graph) ReachableFrom(start string) map[string]bool {
	visited := map[string]bool{start: true}
	queue := []string{start}

	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, next := range g.adj[id] {
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	return visited
}
