package components

import (
	"fmt"
	"sort"
)

// registry is the single source of truth for component metadata, used both
// to serve GET /api/components and to validate/normalize node configs
// server-side, so the two can never drift apart.
var registry = map[Type]Metadata{
	TypeLoadBalancer: loadBalancerMetadata,
	TypeAPIServer:    apiServerMetadata,
	TypeDatabase:     databaseMetadata,
	TypeCache:        cacheMetadata,
	TypeMessageQueue: messageQueueMetadata,
	TypeExternalAPI:  externalAPIMetadata,
	TypeWorker:       workerMetadata,
}

// All returns metadata for every supported component type, sorted by type
// name for a stable response shape.
func All() []Metadata {
	out := make([]Metadata, 0, len(registry))
	for _, m := range registry {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Type < out[j].Type })
	return out
}

// Lookup returns the metadata for t, or false if t is not a supported type.
func Lookup(t Type) (Metadata, bool) {
	m, ok := registry[t]
	return m, ok
}

// ValidateConfig checks raw against t's field specs and returns a fully
// populated config map: every field key present, using raw's value where
// given (after bounds-checking) and the field's default otherwise. Unknown
// keys in raw are rejected so client and server config never silently
// diverge.
func ValidateConfig(t Type, raw map[string]float64) (map[string]float64, error) {
	meta, ok := Lookup(t)
	if !ok {
		return nil, fmt.Errorf("unknown component type %q", t)
	}

	known := make(map[string]FieldSpec, len(meta.Fields))
	for _, f := range meta.Fields {
		known[f.Key] = f
	}

	for key := range raw {
		if _, ok := known[key]; !ok {
			return nil, fmt.Errorf("unknown config field %q for component type %q", key, t)
		}
	}

	out := make(map[string]float64, len(meta.Fields))
	for _, f := range meta.Fields {
		val, provided := raw[f.Key]
		if !provided {
			val = f.Default
		} else if val < f.Min || val > f.Max {
			return nil, fmt.Errorf("config field %q for component type %q must be between %v and %v, got %v", f.Key, t, f.Min, f.Max, val)
		}
		out[f.Key] = val
	}
	return out, nil
}
