package service

type Aggregator struct {
	Downstreams []string
}

func Default() Aggregator {
	return Aggregator{Downstreams: []string{"user-service", "knowledge-service", "agent-service"}}
}
