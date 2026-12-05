package components

var externalAPIMetadata = Metadata{
	Type:        TypeExternalAPI,
	DisplayName: "External API",
	Description: "A third-party dependency called over the network; limited by its own rate limit and response time.",
	Fields: []FieldSpec{
		{Key: FieldMaxThroughputRPS, Label: "Rate Limit (req/s)", Input: "number", Min: 1, Max: 1_000_000, Default: 100},
		{Key: FieldBaseLatencyMS, Label: "Response Time (ms)", Input: "number", Min: 0, Max: 60_000, Default: 150},
	},
}
