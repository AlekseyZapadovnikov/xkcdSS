package main

import (
	"context"
	"flag"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"yadro.com/course/search/adapters/brocker"
	"yadro.com/course/search/adapters/db"
	grpcadapter "yadro.com/course/search/adapters/grpc"
	"yadro.com/course/search/adapters/index"
	"yadro.com/course/search/adapters/words"
	"yadro.com/course/search/config"
	"yadro.com/course/search/core"
	"yadro.com/course/search/logger"
	searchpb "yadro.com/course/search/proto/search"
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

	// logger
	log, err := logger.Setup(cfg.LogLevel)
	if err != nil {
		slog.Error("setup logger failed", "error", err)
		return exitCodeError
	}
	log.Debug("debug messages are enabled")

	// Database adapter
	storage, err := db.New(log, cfg.DB.Address)
	if err != nil {
		log.Error("create db adapter failed", "error", err)
		return exitCodeError
	}
	defer storage.Close()

	// Words client
	wordsClient, err := words.NewClient(cfg.Words.Address, log)
	if err != nil {
		log.Error("create words client failed", "error", err)
		return exitCodeError
	}
	defer func() {
		if closeErr := wordsClient.Close(); closeErr != nil {
			log.Warn("close words client failed", "error", closeErr)
		}
	}()

	// Index adapter
	idx := index.New(log, storage)

	// Broker consumer for event-driven index updates
	consumer, err := brocker.NewConsumer(log, cfg.Broker.Address, cfg.Broker.Topic, idx)
	if err != nil {
		log.Error("create broker consumer failed", "error", err)
		return exitCodeError
	}
	defer closeOrLog(consumer)

	go func() {
		if err := consumer.Start(ctx); err != nil {
			log.Error("broker consumer stopped with error", "error", err)
		}
	}()

	// Initiator as fallback periodic rebuild
	initiator := index.NewInitiator(log, idx, cfg.Index.TTL)
	stopIndex := initiator.Start(ctx)
	defer stopIndex()

	// Core service
	service := core.NewService(log, storage, wordsClient, idx)

	// gRPC server
	grpcServer := grpc.NewServer()
	searchpb.RegisterSearchServer(grpcServer, grpcadapter.NewServer(log, service))
	reflection.Register(grpcServer)

	listener, err := net.Listen("tcp", cfg.GRPC.Address)
	if err != nil {
		log.Error("create listener failed", "error", err)
		return exitCodeError
	}

	serveErrCh := make(chan error, 1)
	go func() {
		log.Info("starting gRPC server", "address", cfg.GRPC.Address)
		serveErrCh <- grpcServer.Serve(listener)
	}()

	select {
	case <-ctx.Done():
		log.Info("shutdown signal received")

		done := make(chan struct{})
		go func() {
			grpcServer.GracefulStop()
			close(done)
		}()

		select {
		case <-done:
			log.Info("server stopped gracefully")
		case err := <-serveErrCh:
			log.Error("server stopped with error", "error", err)
			return exitCodeError
		}

		return exitCodeOK

	case err := <-serveErrCh:
		if err != nil {
			log.Error("server failed", "error", err)
			return exitCodeError
		}
		return exitCodeOK
	}
}

func parseConfigPath() string {
	var configPath string
	flag.StringVar(&configPath, "config", "", "path to config file")
	flag.Parse()
	return configPath
}

func closeOrLog(c io.Closer) {
	if err := c.Close(); err != nil {
		slog.Error("close failed", "error", err)
	}
}
