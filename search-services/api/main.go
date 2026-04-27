package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"yadro.com/course/api/adapters/norm"
	"yadro.com/course/api/adapters/rest"
	"yadro.com/course/api/adapters/search"
	"yadro.com/course/api/adapters/update"
	"yadro.com/course/api/config"
	"yadro.com/course/api/core"
	"yadro.com/course/api/logger"
)

const (
	exitCodeOK    = 0
	exitCodeError = 1
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load(parseConfigPath())
	if err != nil {
		slog.Error("load config failed", "error", err)
		return exitCodeError
	}

	if _, err = logger.Setup(cfg.LogLevel); err != nil {
		slog.Error("setup logger failed", "error", err)
		return exitCodeError
	}
	slog.Debug("debug message enabled")

	wordsClient, err := norm.NewClient(cfg.Words)
	if err != nil {
		slog.Error("create words client failed", "address", cfg.Words.Address, "error", err)
		return exitCodeError
	}
	defer func() {
		if closeErr := wordsClient.Close(); closeErr != nil {
			slog.Warn("close words client failed", "error", closeErr)
		}
	}()

	updateClient, err := update.NewClient(cfg.Update)
	if err != nil {
		slog.Error("create update client failed", "address", cfg.Update.Address, "error", err)
		return exitCodeError
	}
	defer func() {
		if closeErr := updateClient.Close(); closeErr != nil {
			slog.Warn("close update client failed", "error", closeErr)
		}
	}()

	searchClient, err := search.NewClient(cfg.Search)
	if err != nil {
		slog.Error("create search client failed", "address", cfg.Search.Address, "error", err)
		return exitCodeError
	}
	defer func() {
		if closeErr := searchClient.Close(); closeErr != nil {
			slog.Warn("close search client failed", "error", closeErr)
		}
	}()

	searchUseCase, err := core.New(wordsClient, updateClient, searchClient)
	if err != nil {
		slog.Error("create use-case failed", "error", err)
		return exitCodeError
	}

	httpServer, err := rest.NewServer(searchUseCase, cfg.HTTPServer)
	if err != nil {
		slog.Error("create rest server failed", "error", err)
		return exitCodeError
	}

	serveErrCh := make(chan error, 1)

	go func() {
		serveErrCh <- httpServer.Start()
	}()

	select {
	case <-ctx.Done():
		slog.Info("shutdown signal received")

		if err = shutdownHTTPServer(httpServer, cfg.HTTPServer.ShutdownTimeout); err != nil {
			slog.Error("shutdown http server failed", "error", err)
			return exitCodeError
		}

		if err = <-serveErrCh; err != nil {
			slog.Error("http server stopped with error", "error", err)
			return exitCodeError
		}

		return exitCodeOK

	case err = <-serveErrCh:
		if err != nil {
			slog.Error("http server failed", "error", err)
			return exitCodeError
		}

		return exitCodeOK
	}
}

func shutdownHTTPServer(server *rest.Server, timeout time.Duration) error {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	return server.Shutdown(shutdownCtx)
}

func parseConfigPath() string {
	var configPath string

	flag.StringVar(&configPath, "config", "", "path to config file")
	flag.Parse()

	return configPath
}
