// Package components defines the supported architecture component types,
// their configurable fields, and the metadata used to both validate user
// input and drive the frontend's generic configuration forms.
package components

// Type identifies one of the supported component kinds.
type Type string

const (
	TypeLoadBalancer Type = "load_balancer"
	TypeAPIServer    Type = "api_server"
	TypeDatabase     Type = "database"
	TypeCache        Type = "cache"
	TypeMessageQueue Type = "message_queue"
	TypeExternalAPI  Type = "external_api"
	TypeWorker       Type = "worker"
)

// Valid reports whether t is one of the supported component types.
func (t Type) Valid() bool {
	switch t {
	case TypeLoadBalancer, TypeAPIServer, TypeDatabase, TypeCache, TypeMessageQueue, TypeExternalAPI, TypeWorker:
		return true
	default:
		return false
	}
}

// FieldSpec describes one configurable numeric field of a component type.
// The same spec drives server-side validation bounds and the frontend's
// generic config form (via GET /api/components), so the two can't drift.
type FieldSpec struct {
	Key     string  `json:"key"`
	Label   string  `json:"label"`
	Input   string  `json:"input"` // currently always "number"
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
	Default float64 `json:"default"`
}

// Metadata describes a component type: its display info and configurable fields.
type Metadata struct {
	Type        Type        `json:"type"`
	DisplayName string      `json:"display_name"`
	Description string      `json:"description"`
	Fields      []FieldSpec `json:"fields"`
}

// Config field keys. Declared once here (rather than per component file) so
// fields shared across types, such as max_throughput_rps, aren't redeclared.
const (
	FieldMaxThroughputRPS       = "max_throughput_rps"
	FieldOverheadMS             = "overhead_ms"
	FieldInstances              = "instances"
	FieldCapacityPerInstanceRPS = "capacity_per_instance_rps"
	FieldBaseLatencyMS          = "base_latency_ms"
	FieldLatencyMS              = "latency_ms"
	FieldHitRatio               = "hit_ratio"
	FieldConnectionPoolSize     = "connection_pool_size"
	FieldQueueCapacity          = "queue_capacity"
)
