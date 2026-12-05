package components

var apiServerMetadata = Metadata{
	Type:        TypeAPIServer,
	DisplayName: "API Server",
	Description: "Processes application requests; scales horizontally via instance count.",
	Fields: []FieldSpec{
		{Key: FieldInstances, Label: "Instances", Input: "number", Min: 1, Max: 1000, Default: 1},
		{Key: FieldCapacityPerInstanceRPS, Label: "Capacity per Instance (req/s)", Input: "number", Min: 1, Max: 100_000, Default: 200},
		{Key: FieldBaseLatencyMS, Label: "Base Latency (ms)", Input: "number", Min: 0, Max: 10_000, Default: 20},
	},
}
