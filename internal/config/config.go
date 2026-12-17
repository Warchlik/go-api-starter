// Package config
package config

type Config struct {
	Port        int
	AllowedIPS  []string
	DatabaseURL string
	Timeout     int
}

func LoadConfig() (*Config, error) {
	return &Config{}, nil
}
