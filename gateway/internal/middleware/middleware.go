package middleware

type Chain struct {
	Names []string
}

func Default() Chain {
	return Chain{Names: []string{"request_id", "logging"}}
}
