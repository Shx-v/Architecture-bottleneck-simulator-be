package components

import (
	"math"
	"testing"
)

func TestEvaluate_MM1_TextbookQueueingDelay(t *testing.T) {
	// Classic queueing theory example: lambda=8, mu=10 -> Wq = 0.8/(10-8) = 0.4s = 400ms.
	config := map[string]float64{
		FieldMaxThroughputRPS: 10,
		FieldBaseLatencyMS:    0,
	}
	stats := Evaluate(TypeDatabase, config, 8)

	if math.Abs(stats.Utilization-0.8) > 1e-9 {
		t.Errorf("utilization: got %v, want 0.8", stats.Utilization)
	}
	if math.Abs(stats.QueueingMS-400) > 1e-6 {
		t.Errorf("queueing delay: got %v ms, want 400 ms", stats.QueueingMS)
	}
	if stats.Saturated {
		t.Error("did not expect saturation at rho=0.8")
	}
}

func TestEvaluate_APIServer_MultiInstance_BelowCapacity(t *testing.T) {
	config := map[string]float64{
		FieldInstances:              2,
		FieldCapacityPerInstanceRPS: 100,
		FieldBaseLatencyMS:          20,
	}
	stats := Evaluate(TypeAPIServer, config, 150) // capacity = 200

	if math.Abs(stats.Utilization-0.75) > 1e-9 {
		t.Errorf("utilization: got %v, want 0.75", stats.Utilization)
	}
	if stats.Saturated {
		t.Error("did not expect saturation at rho=0.75")
	}
	if stats.OutflowRPS != 150 {
		t.Errorf("outflow: got %v, want 150 (no capping below capacity)", stats.OutflowRPS)
	}
	if stats.LatencyMS <= 20 {
		t.Errorf("expected latency above base 20ms once queueing is added, got %v", stats.LatencyMS)
	}
}

func TestEvaluate_APIServer_AtCapacity_IsSaturated(t *testing.T) {
	config := map[string]float64{
		FieldInstances:              2,
		FieldCapacityPerInstanceRPS: 100,
		FieldBaseLatencyMS:          20,
	}
	stats := Evaluate(TypeAPIServer, config, 200) // exactly at capacity

	if !stats.Saturated {
		t.Error("expected saturation at rho=1.0")
	}
	if stats.OutflowRPS != 200 {
		t.Errorf("outflow: got %v, want 200 (capped at capacity)", stats.OutflowRPS)
	}
	if stats.DroppedRPS != 0 {
		t.Errorf("dropped: got %v, want 0 at exactly capacity", stats.DroppedRPS)
	}
}

func TestEvaluate_APIServer_OverCapacity_CapsOutflowAndReportsDropped(t *testing.T) {
	config := map[string]float64{
		FieldInstances:              2,
		FieldCapacityPerInstanceRPS: 100,
		FieldBaseLatencyMS:          20,
	}
	stats := Evaluate(TypeAPIServer, config, 250) // capacity = 200

	if !stats.Saturated {
		t.Fatal("expected saturation above capacity")
	}
	if stats.OutflowRPS != 200 {
		t.Errorf("outflow: got %v, want 200 (capped)", stats.OutflowRPS)
	}
	if math.Abs(stats.DroppedRPS-50) > 1e-9 {
		t.Errorf("dropped: got %v, want 50", stats.DroppedRPS)
	}
	if !math.IsInf(stats.QueueingMS, 1) {
		t.Errorf("expected queueing delay to be reported as unbounded (+Inf) when saturated, got %v", stats.QueueingMS)
	}
}

func TestEvaluate_Cache_HitRatioAffectsEffectiveLatency(t *testing.T) {
	baseConfig := map[string]float64{
		FieldMaxThroughputRPS: 8000,
		FieldLatencyMS:        2,
	}

	allHits := map[string]float64{FieldMaxThroughputRPS: 8000, FieldLatencyMS: 2, FieldHitRatio: 1}
	allMisses := map[string]float64{FieldMaxThroughputRPS: 8000, FieldLatencyMS: 2, FieldHitRatio: 0}
	_ = baseConfig

	hitStats := Evaluate(TypeCache, allHits, 0)
	missStats := Evaluate(TypeCache, allMisses, 0)

	if math.Abs(hitStats.LatencyMS-2) > 1e-6 {
		t.Errorf("all-hit latency: got %v, want ~2ms", hitStats.LatencyMS)
	}
	if math.Abs(missStats.LatencyMS-6) > 1e-6 {
		t.Errorf("all-miss latency: got %v, want ~6ms (3x the hit latency)", missStats.LatencyMS)
	}
}

func TestEvaluate_Worker_MultiInstance_SameShapeAsAPIServer(t *testing.T) {
	config := map[string]float64{
		FieldInstances:              4,
		FieldCapacityPerInstanceRPS: 50,
		FieldBaseLatencyMS:          200,
	}
	stats := Evaluate(TypeWorker, config, 150) // capacity = 200

	if math.Abs(stats.Utilization-0.75) > 1e-9 {
		t.Errorf("utilization: got %v, want 0.75", stats.Utilization)
	}
	if stats.Saturated {
		t.Error("did not expect saturation at rho=0.75")
	}
}

func TestEvaluate_ExternalAPI_SingleServer_RateLimitAsCapacity(t *testing.T) {
	config := map[string]float64{
		FieldMaxThroughputRPS: 100,
		FieldBaseLatencyMS:    150,
	}

	belowLimit := Evaluate(TypeExternalAPI, config, 50)
	if belowLimit.Saturated {
		t.Error("did not expect saturation below the rate limit")
	}
	if math.Abs(belowLimit.LatencyMS-belowLimit.QueueingMS-150) > 1e-6 {
		t.Errorf("expected base latency component to equal the configured response time, got latency=%v queueing=%v", belowLimit.LatencyMS, belowLimit.QueueingMS)
	}

	overLimit := Evaluate(TypeExternalAPI, config, 150)
	if !overLimit.Saturated {
		t.Error("expected saturation above the rate limit")
	}
	if math.Abs(overLimit.DroppedRPS-50) > 1e-9 {
		t.Errorf("dropped: got %v, want 50", overLimit.DroppedRPS)
	}
}

func TestEvaluate_MessageQueue_ConsumeThroughputAsCapacity(t *testing.T) {
	config := map[string]float64{
		FieldMaxThroughputRPS: 1000,
		FieldLatencyMS:        5,
		FieldQueueCapacity:    10_000,
	}

	stats := Evaluate(TypeMessageQueue, config, 800)
	if math.Abs(stats.Utilization-0.8) > 1e-9 {
		t.Errorf("utilization: got %v, want 0.8", stats.Utilization)
	}
	if stats.Saturated {
		t.Error("did not expect saturation below consume throughput")
	}

	overloaded := Evaluate(TypeMessageQueue, config, 1500)
	if !overloaded.Saturated {
		t.Error("expected saturation above consume throughput")
	}
	if math.Abs(overloaded.DroppedRPS-500) > 1e-9 {
		t.Errorf("dropped: got %v, want 500 (this is where queue capacity would start to matter)", overloaded.DroppedRPS)
	}
}

func TestEvaluate_ZeroArrival_NoQueueingDelay(t *testing.T) {
	config := map[string]float64{FieldMaxThroughputRPS: 1000, FieldBaseLatencyMS: 5}
	stats := Evaluate(TypeDatabase, config, 0)

	if stats.QueueingMS != 0 {
		t.Errorf("expected zero queueing delay at zero arrival, got %v", stats.QueueingMS)
	}
	if stats.LatencyMS != 5 {
		t.Errorf("expected latency to equal base latency at zero arrival, got %v", stats.LatencyMS)
	}
}
