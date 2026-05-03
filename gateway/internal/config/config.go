package config

type Config struct {
	AppName  string
	HTTPPort string
}

func Default() Config {
	return Config{
		AppName:  "gateway",
		HTTPPort: "8080",
	}
}
