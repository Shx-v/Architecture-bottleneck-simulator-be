package components

import "math"

// NodeStats is the per-node, per-time-step result of running the queueing
// model for one node given its arrival rate.
type NodeStats struct {
	ArrivalRPS  float64 // offered load reaching this node
	OutflowRPS  float64 // what the node actually forwards downstream (capped at capacity)
	Utilization float64 // rho = arrival / (servers * serviceRate)
	QueueingMS  float64 // Wq, the queueing delay component
	LatencyMS   float64 // own base/effective service time + QueueingMS
	Saturated   bool    // rho >= 1
	DroppedRPS  float64 // arrival - outflow, only nonzero when saturated
}

// Evaluate runs the queueing model for a node of type t with normalized
// config (as returned by ValidateConfig) against an arrival rate in req/s.
func Evaluate(t Type, config map[string]float64, arrivalRPS float64) NodeStats {
	servers, serviceRate, baseLatencyMS := effectiveCapacity(t, config)

	capacityRPS := servers * serviceRate
	utilization := 0.0
	if capacityRPS > 0 {
		utilization = arrivalRPS / capacityRPS
	}

	saturated := utilization >= 1
	outflow := arrivalRPS
	dropped := 0.0
	if saturated {
		outflow = capacityRPS
		dropped = arrivalRPS - capacityRPS
	}

	queueingMS := queueingDelayMS(servers, serviceRate, arrivalRPS, utilization, saturated)

	return NodeStats{
		ArrivalRPS:  arrivalRPS,
		OutflowRPS:  outflow,
		Utilization: utilization,
		QueueingMS:  queueingMS,
		LatencyMS:   baseLatencyMS + queueingMS,
		Saturated:   saturated,
		DroppedRPS:  dropped,
	}
}

// effectiveCapacity returns (server count, per-server service rate req/s,
// fixed/base latency ms before queueing) for a node of type t.
func effectiveCapacity(t Type, config map[string]float64) (servers, serviceRate, baseLatencyMS float64) {
	switch t {
	case TypeLoadBalancer:
		return 1, config[FieldMaxThroughputRPS], config[FieldOverheadMS]
	case TypeAPIServer:
		return config[FieldInstances], config[FieldCapacityPerInstanceRPS], config[FieldBaseLatencyMS]
	case TypeDatabase:
		return 1, config[FieldMaxThroughputRPS], config[FieldBaseLatencyMS]
	case TypeCache:
		hitRatio := config[FieldHitRatio]
		missLatencyMS := config[FieldLatencyMS] * 3 // simplifying constant: a miss costs ~3x a hit
		effectiveLatencyMS := hitRatio*config[FieldLatencyMS] + (1-hitRatio)*missLatencyMS
		return 1, config[FieldMaxThroughputRPS], effectiveLatencyMS
	case TypeWorker:
		return config[FieldInstances], config[FieldCapacityPerInstanceRPS], config[FieldBaseLatencyMS]
	case TypeExternalAPI:
		return 1, config[FieldMaxThroughputRPS], config[FieldBaseLatencyMS]
	case TypeMessageQueue:
		// Queue capacity doesn't change the per-step utilization/latency math
		// (still a single consumer with a throughput ceiling) — it's used only
		// in the bottleneck explanation to describe how much burst the queue
		// can absorb before messages back up, since modeling actual backlog
		// accumulation across time steps would need a stateful, discrete-event
		// engine rather than this per-step snapshot model.
		return 1, config[FieldMaxThroughputRPS], config[FieldLatencyMS]
	default:
		return 1, 0, 0
	}
}

// queueingDelayMS computes the queueing-theory waiting time in milliseconds.
// For a single server (c == 1) it's the exact M/M/1 formula. For multiple
// servers (c > 1, i.e. api_server instances) it uses the Sakasegawa
// approximation for M/M/c, which is far simpler than exact Erlang-C and
// close enough for an estimation tool.
func queueingDelayMS(servers, serviceRate, arrivalRPS, rho float64, saturated bool) float64 {
	if saturated || serviceRate <= 0 {
		return math.Inf(1)
	}
	if arrivalRPS <= 0 {
		return 0
	}

	if servers <= 1 {
		wqSeconds := rho / (serviceRate - arrivalRPS)
		return wqSeconds * 1000
	}

	// Sakasegawa approximation: Wq ~= rho^sqrt(2*(c+1)) / (c*(1-rho)) * (1/mu)
	exponent := math.Sqrt(2 * (servers + 1))
	wqSeconds := math.Pow(rho, exponent) / (servers * (1 - rho)) / serviceRate
	return wqSeconds * 1000
}
