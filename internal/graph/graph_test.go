package graph

import "testing"

func TestNew_RejectsUnknownNodeReference(t *testing.T) {
	_, err := New([]string{"a"}, []Edge{{From: "a", To: "b"}})
	if err == nil {
		t.Fatal("expected error for edge referencing unknown node")
	}
}

func TestNew_RejectsSelfLoop(t *testing.T) {
	_, err := New([]string{"a"}, []Edge{{From: "a", To: "a"}})
	if err == nil {
		t.Fatal("expected error for self-loop")
	}
}

func TestTopoOrder_LinearChain(t *testing.T) {
	g, err := New([]string{"a", "b", "c"}, []Edge{
		{From: "a", To: "b"},
		{From: "b", To: "c"},
	})
	if err != nil {
		t.Fatalf("unexpected error building graph: %v", err)
	}

	order, err := g.TopoOrder()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	pos := indexOf(order)
	if pos["a"] > pos["b"] || pos["b"] > pos["c"] {
		t.Fatalf("expected order a,b,c; got %v", order)
	}
}

func TestTopoOrder_FanOutFanIn(t *testing.T) {
	// api -> cache, api -> db, both feed into nothing further (sinks).
	g, err := New([]string{"api", "cache", "db"}, []Edge{
		{From: "api", To: "cache"},
		{From: "api", To: "db"},
	})
	if err != nil {
		t.Fatalf("unexpected error building graph: %v", err)
	}

	order, err := g.TopoOrder()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	pos := indexOf(order)
	if pos["api"] > pos["cache"] || pos["api"] > pos["db"] {
		t.Fatalf("expected api before cache and db; got %v", order)
	}
}

func TestTopoOrder_DetectsCycle(t *testing.T) {
	g, err := New([]string{"a", "b"}, []Edge{
		{From: "a", To: "b"},
		{From: "b", To: "a"},
	})
	if err != nil {
		t.Fatalf("unexpected error building graph: %v", err)
	}

	if _, err := g.TopoOrder(); err == nil {
		t.Fatal("expected cycle to be detected")
	}
}

func TestReachableFrom_FindsAllDownstreamNodes(t *testing.T) {
	g, err := New([]string{"lb", "api", "cache", "db", "orphan"}, []Edge{
		{From: "lb", To: "api"},
		{From: "api", To: "cache"},
		{From: "api", To: "db"},
	})
	if err != nil {
		t.Fatalf("unexpected error building graph: %v", err)
	}

	reachable := g.ReachableFrom("lb")
	for _, want := range []string{"lb", "api", "cache", "db"} {
		if !reachable[want] {
			t.Errorf("expected %q to be reachable from lb", want)
		}
	}
	if reachable["orphan"] {
		t.Error("did not expect orphan to be reachable from lb")
	}
}

func TestInDegree(t *testing.T) {
	g, err := New([]string{"a", "b", "c"}, []Edge{
		{From: "a", To: "c"},
		{From: "b", To: "c"},
	})
	if err != nil {
		t.Fatalf("unexpected error building graph: %v", err)
	}
	if g.InDegree("a") != 0 {
		t.Errorf("expected indegree(a)=0, got %d", g.InDegree("a"))
	}
	if g.InDegree("c") != 2 {
		t.Errorf("expected indegree(c)=2 (fan-in), got %d", g.InDegree("c"))
	}
}

func indexOf(order []string) map[string]int {
	pos := make(map[string]int, len(order))
	for i, id := range order {
		pos[id] = i
	}
	return pos
}
