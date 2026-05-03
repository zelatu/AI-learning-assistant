package config

type Config struct {
	AppName  string
	GRPCPort string
}

func Default() Config {
	return Config{
		AppName:  "agent-service",
		GRPCPort: "9093",
	}
}
