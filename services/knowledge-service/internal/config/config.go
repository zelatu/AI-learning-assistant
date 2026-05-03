package config

type Config struct {
	AppName  string
	GRPCPort string
}

func Default() Config {
	return Config{
		AppName:  "knowledge-service",
		GRPCPort: "9092",
	}
}
