package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"yadro.com/course/words/internal/config"
	"yadro.com/course/words/internal/service/normalize"
	grpcwords "yadro.com/course/words/internal/transport/grpc"

	wordspb "yadro.com/course/words/proto/words"
)

const (
	shutdownTimeout = 5 * time.Second

	exitCodeOK    = 0
	exitCodeError = 1
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var useConfig bool
	flag.BoolVar(&useConfig, "config", false, "read config from config.yaml")
	flag.Parse()

	cfg, err := config.Load(useConfig)
	if err != nil {
		slog.Error("load config failed", "error", err)
		return exitCodeError
	}

	addr := fmt.Sprintf(":%d", cfg.Words.GRPCPort)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		slog.Error("listen failed", "addr", addr, "error", err)
		return exitCodeError
	}
	defer func() {
		if err := lis.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			slog.Warn("listener close failed", "error", err)
		}
	}()

	normalizer := normalize.NewService()

	wordsServer, err := grpcwords.NewServer(normalizer)
	if err != nil {
		slog.Error("create words server failed", "error", err)
		return exitCodeError
	}

	grpcServer := grpc.NewServer()
	wordspb.RegisterWordsServer(grpcServer, wordsServer)

	serveErrCh := make(chan error, 1)

	go func() {
		slog.Info("grpc server started", "addr", addr)

		if err := grpcServer.Serve(lis); err != nil && !errors.Is(err, net.ErrClosed) {
			serveErrCh <- err
			return
		}

		serveErrCh <- nil
	}()

	select {
	case <-ctx.Done():
		slog.Info("shutdown signal received")

		shutdownGRPCServer(grpcServer)

		if err := <-serveErrCh; err != nil {
			slog.Error("grpc server stopped with error", "error", err)
			return exitCodeError
		}

		slog.Info("grpc server stopped")
		return exitCodeOK

	case err := <-serveErrCh:
		if err != nil {
			slog.Error("grpc server failed", "error", err)
			return exitCodeError
		}

		slog.Info("grpc server stopped")
		return exitCodeOK
	}
}

func shutdownGRPCServer(server *grpc.Server) {
	done := make(chan struct{})

	go func() {
		server.GracefulStop()
		close(done)
	}()

	timer := time.NewTimer(shutdownTimeout)
	defer timer.Stop()

	select {
	case <-done:
		slog.Info("grpc server stopped gracefully")
	case <-timer.C:
		slog.Warn("graceful shutdown timed out, forcing stop")
		server.Stop()
		<-done
	}
}
