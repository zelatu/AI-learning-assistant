package config

import "os"

type Config struct {
	AppName  string
	GRPCPort string
}

func Default() Config {
	return Config{
		AppName:  getenv("USER_SERVICE_APP_NAME", "user-service"),
		GRPCPort: getenv("USER_SERVICE_GRPC_PORT", "9091"),
	}
}

func (c Config) GRPCAddress() string {
	return ":" + c.GRPCPort
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
