package api

import (
	"archsim/internal/architecture"
	"archsim/internal/traffic"
)

// SimulateRequest is the wire-level body of POST /api/simulate.
type SimulateRequest struct {
	Architecture architecture.Config `json:"architecture"`
	EntryNodeID  string              `json:"entry_node_id"`
	Traffic      traffic.Config      `json:"traffic"`
}

// ComponentsResponse is the body of GET /api/components.
type ComponentsResponse struct {
	Components []componentMetadataDTO `json:"components"`
}

type componentMetadataDTO struct {
	Type        string         `json:"type"`
	DisplayName string         `json:"display_name"`
	Description string         `json:"description"`
	Fields      []fieldSpecDTO `json:"fields"`
}

type fieldSpecDTO struct {
	Key     string  `json:"key"`
	Label   string  `json:"label"`
	Input   string  `json:"input"`
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
	Default float64 `json:"default"`
}

// ErrorResponse is the body returned for any 4xx/5xx response.
type ErrorResponse struct {
	Error string `json:"error"`
}
