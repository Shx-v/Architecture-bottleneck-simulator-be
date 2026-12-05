package components

var messageQueueMetadata = Metadata{
	Type:        TypeMessageQueue,
	DisplayName: "Message Queue",
	Description: "Buffers messages between producers and consumers; absorbs bursts up to its queue capacity before messages back up.",
	Fields: []FieldSpec{
		{Key: FieldMaxThroughputRPS, Label: "Consume Throughput (msg/s)", Input: "number", Min: 1, Max: 1_000_000, Default: 1000},
		{Key: FieldLatencyMS, Label: "Publish/Dequeue Latency (ms)", Input: "number", Min: 0, Max: 10_000, Default: 5},
		{Key: FieldQueueCapacity, Label: "Queue Capacity (messages)", Input: "number", Min: 1, Max: 10_000_000, Default: 10_000},
	},
}
