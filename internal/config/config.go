package config

import "os"

// Config holds runtime options
type Config struct {
	UseMock bool
	DSN     string
}

func LoadFromEnv() *Config {
	useMock := false
	if os.Getenv("USE_MOCK") == "1" {
		useMock = true
	}

	return &Config{
		UseMock: useMock,
		DSN:     os.Getenv("DATABASE_DSN"),
	}
}
