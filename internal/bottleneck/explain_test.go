package bottleneck

import (
	"strings"
	"testing"

	"archsim/internal/architecture"
	"archsim/internal/components"
)

func archWith(nodeID string, t components.Type, name string, config map[string]float64) *architecture.Architecture {
	return &architecture.Architecture{
		Nodes: map[string]architecture.Node{
			nodeID: {ID: nodeID, Type: t, Name: name, Config: config},
		},
	}
}

func TestExplain_SaturatedDatabase_ReasonCitesNodeNameAndNumbers(t *testing.T) {
	arch := archWith("db-1", components.TypeDatabase, "Postgres Primary", map[string]float64{
		components.FieldMaxThroughputRPS:   500,
		components.FieldConnectionPoolSize: 50,
	})
	det := Detection{
		BottleneckNodeID:       "db-1",
		Severity:               SeveritySaturated,
		PeakUtilization:        1.12,
		FirstSaturatedAtRPS:    480,
		FirstSaturatedAtSecond: 34,
	}

	exp := Explain(arch, det)

	for _, want := range []string{"Postgres Primary", "112%", "480", "500", "50"} {
		if !strings.Contains(exp.Reason, want) {
			t.Errorf("reason %q does not contain expected substring %q", exp.Reason, want)
		}
	}
	if len(exp.Suggestions) == 0 {
		t.Error("expected at least one suggestion for a saturated database")
	}
}

func TestExplain_SuggestionsVaryByComponentType(t *testing.T) {
	cases := []struct {
		t        components.Type
		contains string
	}{
		{components.TypeDatabase, "connection pool"},
		{components.TypeAPIServer, "instances"},
		{components.TypeCache, "hit ratio"},
		{components.TypeLoadBalancer, "load balancer"},
		{components.TypeWorker, "workers"},
		{components.TypeExternalAPI, "rate limit"},
		{components.TypeMessageQueue, "queue"},
	}

	for _, c := range cases {
		suggestions := suggestionsFor(c.t)
		if len(suggestions) == 0 {
			t.Errorf("expected suggestions for type %s", c.t)
			continue
		}
		found := false
		for _, s := range suggestions {
			if strings.Contains(strings.ToLower(s), c.contains) {
				found = true
			}
		}
		if !found {
			t.Errorf("expected a suggestion for %s mentioning %q, got %v", c.t, c.contains, suggestions)
		}
	}
}

func TestExplain_HealthySeverity_DoesNotClaimSaturation(t *testing.T) {
	arch := archWith("cache-1", components.TypeCache, "Redis Cache", map[string]float64{
		components.FieldMaxThroughputRPS: 8000,
		components.FieldHitRatio:         0.8,
	})
	det := Detection{
		BottleneckNodeID: "cache-1",
		Severity:         SeverityHealthy,
		PeakUtilization:  0.1,
	}

	exp := Explain(arch, det)
	if strings.Contains(exp.Reason, "saturat") {
		t.Errorf("healthy explanation should not mention saturation, got %q", exp.Reason)
	}
}

func TestExplain_FallsBackToNodeIDWhenNameEmpty(t *testing.T) {
	arch := archWith("api-1", components.TypeAPIServer, "", map[string]float64{
		components.FieldInstances:              2,
		components.FieldCapacityPerInstanceRPS: 100,
	})
	det := Detection{BottleneckNodeID: "api-1", Severity: SeverityHealthy}

	exp := Explain(arch, det)
	if !strings.Contains(exp.Reason, "api-1") {
		t.Errorf("expected reason to fall back to node id, got %q", exp.Reason)
	}
}
