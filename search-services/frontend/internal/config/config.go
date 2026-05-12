package config

import (
	"os"
)

// Config содержит runtime-настройки frontend service.
type Config struct {
	Address    string
	APIBaseURL string
}

// FromEnv читает конфигурацию frontend из переменных окружения.
func FromEnv() Config {
	return Config{
		Address:    envString("FRONTEND_ADDRESS", ":8080"),
		APIBaseURL: envString("API_BASE_URL", "http://api:8080"),
	}
}

// envString возвращает значение переменной окружения или fallback, если оно пустое.
func envString(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
