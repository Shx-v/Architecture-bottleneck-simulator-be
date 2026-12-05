package components

var workerMetadata = Metadata{
	Type:        TypeWorker,
	DisplayName: "Worker",
	Description: "Processes jobs asynchronously (typically pulled from a queue); scales horizontally via worker count.",
	Fields: []FieldSpec{
		{Key: FieldInstances, Label: "Worker Count", Input: "number", Min: 1, Max: 1000, Default: 1},
		{Key: FieldCapacityPerInstanceRPS, Label: "Capacity per Worker (jobs/s)", Input: "number", Min: 1, Max: 100_000, Default: 50},
		{Key: FieldBaseLatencyMS, Label: "Processing Time (ms)", Input: "number", Min: 0, Max: 60_000, Default: 200},
	},
}
