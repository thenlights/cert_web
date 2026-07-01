package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port      int
	HumAPIURL string
}

func Load() Config {
	port := 8080
	if v := os.Getenv("PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			port = p
		}
	}

	humapiURL := "http://localhost:8888"
	if v := os.Getenv("HUMAPI_URL"); v != "" {
		humapiURL = v
	}

	return Config{
		Port:      port,
		HumAPIURL: humapiURL,
	}
}
