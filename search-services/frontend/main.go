package main

import (
	"log/slog"
	"net/http"
	"os"

	"yadro.com/course/frontend/internal/config"
	"yadro.com/course/frontend/internal/handlers"
)

func main() {
	cfg := config.FromEnv()
	server := handlers.NewServer(cfg.APIBaseURL)

	slog.Info("frontend starting", "address", cfg.Address, "api_base_url", cfg.APIBaseURL)
	if err := http.ListenAndServe(cfg.Address, server.Routes()); err != nil {
		slog.Error("frontend stopped", "error", err)
		os.Exit(1)
	}
}
