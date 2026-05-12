package config

import (
	"testing"
)

func TestFromEnvUsesDefaults(t *testing.T) {
	t.Setenv("FRONTEND_ADDRESS", "")
	t.Setenv("API_BASE_URL", "")

	cfg := FromEnv()

	if cfg.Address != ":8080" {
		t.Fatalf("Address = %q", cfg.Address)
	}
	if cfg.APIBaseURL != "http://api:8080" {
		t.Fatalf("APIBaseURL = %q", cfg.APIBaseURL)
	}
}

func TestFromEnvReadsOverrides(t *testing.T) {
	t.Setenv("FRONTEND_ADDRESS", ":9090")
	t.Setenv("API_BASE_URL", "http://localhost:28080")

	cfg := FromEnv()

	if cfg.Address != ":9090" {
		t.Fatalf("Address = %q", cfg.Address)
	}
	if cfg.APIBaseURL != "http://localhost:28080" {
		t.Fatalf("APIBaseURL = %q", cfg.APIBaseURL)
	}
}
