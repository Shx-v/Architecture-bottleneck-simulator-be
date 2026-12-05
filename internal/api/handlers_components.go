package api

import (
	"net/http"

	"archsim/internal/components"
)

func handleComponents(w http.ResponseWriter, r *http.Request) {
	all := components.All()
	resp := ComponentsResponse{Components: make([]componentMetadataDTO, 0, len(all))}

	for _, meta := range all {
		fields := make([]fieldSpecDTO, 0, len(meta.Fields))
		for _, f := range meta.Fields {
			fields = append(fields, fieldSpecDTO{
				Key: f.Key, Label: f.Label, Input: f.Input,
				Min: f.Min, Max: f.Max, Default: f.Default,
			})
		}
		resp.Components = append(resp.Components, componentMetadataDTO{
			Type:        string(meta.Type),
			DisplayName: meta.DisplayName,
			Description: meta.Description,
			Fields:      fields,
		})
	}

	writeJSON(w, http.StatusOK, resp)
}
