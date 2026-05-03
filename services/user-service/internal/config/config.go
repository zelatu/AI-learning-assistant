package config

type Config struct {
	AppName  string
	GRPCPort string
}

func Default() Config {
	return Config{
		AppName:  "user-service",
		GRPCPort: "9091",
	}
}
