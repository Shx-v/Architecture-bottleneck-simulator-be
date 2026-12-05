package components

var databaseMetadata = Metadata{
	Type:        TypeDatabase,
	DisplayName: "Database",
	Description: "Stores and serves persistent data; limited by query capacity and connection pool size.",
	Fields: []FieldSpec{
		{Key: FieldMaxThroughputRPS, Label: "Max Query Throughput (req/s)", Input: "number", Min: 1, Max: 1_000_000, Default: 500},
		{Key: FieldBaseLatencyMS, Label: "Base Latency (ms)", Input: "number", Min: 0, Max: 10_000, Default: 10},
		{Key: FieldConnectionPoolSize, Label: "Connection Pool Size", Input: "number", Min: 1, Max: 100_000, Default: 50},
	},
}
