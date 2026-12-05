package components

var cacheMetadata = Metadata{
	Type:        TypeCache,
	DisplayName: "Cache",
	Description: "Serves frequently accessed data quickly; a miss falls through to whatever it's configured to protect.",
	Fields: []FieldSpec{
		{Key: FieldMaxThroughputRPS, Label: "Max Throughput (req/s)", Input: "number", Min: 1, Max: 1_000_000, Default: 8000},
		{Key: FieldLatencyMS, Label: "Latency (ms)", Input: "number", Min: 0, Max: 10_000, Default: 2},
		{Key: FieldHitRatio, Label: "Cache Hit Ratio", Input: "number", Min: 0, Max: 1, Default: 0.8},
	},
}
