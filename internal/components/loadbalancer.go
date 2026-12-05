package components

var loadBalancerMetadata = Metadata{
	Type:        TypeLoadBalancer,
	DisplayName: "Load Balancer",
	Description: "Distributes incoming requests across downstream targets; adds minimal overhead.",
	Fields: []FieldSpec{
		{Key: FieldMaxThroughputRPS, Label: "Max Throughput (req/s)", Input: "number", Min: 1, Max: 1_000_000, Default: 1000},
		{Key: FieldOverheadMS, Label: "Overhead (ms)", Input: "number", Min: 0, Max: 1000, Default: 1},
	},
}
