package bottleneck

import (
	"fmt"

	"archsim/internal/architecture"
	"archsim/internal/components"
)

// Explanation is the structured bottleneck result returned to API clients.
// reason and suggestions are template-generated from known fields, not
// free text, so they're deterministic and unit-testable.
type Explanation struct {
	NodeID                 string
	NodeName               string
	Severity               Severity
	PeakUtilization        float64
	FirstSaturatedAtRPS    float64
	FirstSaturatedAtSecond int
	Reason                 string
	Suggestions            []string
	RankedNodes            []RankedNode
}

// Explain turns a Detection into a human-readable Explanation, using arch
// for node names/types/config so the reason text cites real numbers.
func Explain(arch *architecture.Architecture, det Detection) Explanation {
	exp := Explanation{
		NodeID:                 det.BottleneckNodeID,
		Severity:               det.Severity,
		PeakUtilization:        det.PeakUtilization,
		FirstSaturatedAtRPS:    det.FirstSaturatedAtRPS,
		FirstSaturatedAtSecond: det.FirstSaturatedAtSecond,
		RankedNodes:            det.RankedNodes,
	}

	node, ok := arch.Nodes[det.BottleneckNodeID]
	if !ok {
		exp.Reason = "No node ever received traffic in this run."
		return exp
	}

	exp.NodeName = node.Name
	exp.Reason = reasonFor(node, det)
	exp.Suggestions = suggestionsFor(node.Type)
	return exp
}

func reasonFor(node architecture.Node, det Detection) string {
	name := displayName(node)
	capacityDesc := capacityDescription(node)

	switch det.Severity {
	case SeveritySaturated:
		return fmt.Sprintf(
			"%s reaches %.0f%% utilization and saturates at %.0f req/s offered load, because it is configured with %s.",
			name, det.PeakUtilization*100, det.FirstSaturatedAtRPS, capacityDesc,
		)
	case SeverityNearCapacity:
		return fmt.Sprintf(
			"%s peaks at %.0f%% utilization, approaching its configured capacity (%s) without fully saturating during this run.",
			name, det.PeakUtilization*100, capacityDesc,
		)
	default:
		return fmt.Sprintf(
			"%s peaks at %.0f%% utilization, well within its configured capacity (%s); no component reaches its configured capacity limit during this run.",
			name, det.PeakUtilization*100, capacityDesc,
		)
	}
}

func displayName(node architecture.Node) string {
	if node.Name != "" {
		return node.Name
	}
	return node.ID
}

func capacityDescription(node architecture.Node) string {
	cfg := node.Config
	switch node.Type {
	case components.TypeAPIServer:
		instances := cfg[components.FieldInstances]
		perInstance := cfg[components.FieldCapacityPerInstanceRPS]
		return fmt.Sprintf("%.0f instance(s) at %.0f req/s each (%.0f req/s total)", instances, perInstance, instances*perInstance)
	case components.TypeDatabase:
		return fmt.Sprintf("a query capacity of %.0f req/s and a connection pool of %.0f", cfg[components.FieldMaxThroughputRPS], cfg[components.FieldConnectionPoolSize])
	case components.TypeCache:
		return fmt.Sprintf("a throughput capacity of %.0f req/s and a %.0f%% hit ratio", cfg[components.FieldMaxThroughputRPS], cfg[components.FieldHitRatio]*100)
	case components.TypeLoadBalancer:
		return fmt.Sprintf("a throughput capacity of %.0f req/s", cfg[components.FieldMaxThroughputRPS])
	case components.TypeWorker:
		workers := cfg[components.FieldInstances]
		perWorker := cfg[components.FieldCapacityPerInstanceRPS]
		return fmt.Sprintf("%.0f worker(s) at %.0f jobs/s each (%.0f jobs/s total)", workers, perWorker, workers*perWorker)
	case components.TypeExternalAPI:
		return fmt.Sprintf("a rate limit of %.0f req/s", cfg[components.FieldMaxThroughputRPS])
	case components.TypeMessageQueue:
		return fmt.Sprintf("a consume throughput of %.0f msg/s and a queue capacity of %.0f messages", cfg[components.FieldMaxThroughputRPS], cfg[components.FieldQueueCapacity])
	default:
		return "an unknown capacity"
	}
}

func suggestionsFor(t components.Type) []string {
	switch t {
	case components.TypeAPIServer:
		return []string{
			"Increase the number of API server instances",
			"Increase per-instance capacity if the underlying service can be made faster",
			"Reduce per-request processing time (base latency) if possible",
		}
	case components.TypeDatabase:
		return []string{
			"Increase database capacity (max throughput or connection pool size)",
			"Introduce or improve caching to reduce read load reaching the database",
			"Reduce the amount of database work performed per request",
		}
	case components.TypeCache:
		return []string{
			"Increase the cache's throughput capacity",
			"Improve the cache hit ratio so fewer requests fall through to what it protects",
			"Add additional cache capacity or shard the cache",
		}
	case components.TypeLoadBalancer:
		return []string{
			"Increase the load balancer's configured max throughput",
			"Distribute traffic across additional load balancers",
		}
	case components.TypeWorker:
		return []string{
			"Increase the number of workers",
			"Increase per-worker throughput if jobs can be processed faster",
			"Reduce per-job processing time",
		}
	case components.TypeExternalAPI:
		return []string{
			"Negotiate a higher rate limit with the provider, or shard traffic across multiple accounts/keys",
			"Add a cache in front of this dependency to reduce how often it's called",
			"Reduce the number of calls made to this dependency per request",
		}
	case components.TypeMessageQueue:
		return []string{
			"Add more consumers (workers) to drain the queue faster",
			"Increase the queue's consume throughput",
			"Increase queue capacity to absorb larger bursts, or reduce producer burstiness",
		}
	default:
		return nil
	}
}
