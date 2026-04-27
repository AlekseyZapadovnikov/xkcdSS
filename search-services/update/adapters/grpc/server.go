package grpc

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"yadro.com/course/update/core"
	updatepb "yadro.com/course/update/proto/update"
)

var (
	ErrMessageInternalError = "internal server error"
)

func NewServer(service core.Updater, log *slog.Logger) *Server {
	return &Server{service: service, log: log}
}

type Server struct {
	log *slog.Logger
	updatepb.UnimplementedUpdateServer
	service core.Updater
}

func (s *Server) Ping(_ context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *Server) Status(ctx context.Context, _ *emptypb.Empty) (*updatepb.StatusReply, error) {
	serviceStatus, err := s.service.Status(ctx)
	if err != nil {
		s.log.Error("get status", "error", err)
		return nil, status.Error(codes.Internal, ErrMessageInternalError)
	}

	var ansStatus updatepb.Status
	switch serviceStatus {
	case core.StatusIdle:
		ansStatus = updatepb.Status_STATUS_IDLE
	case core.StatusRunning:
		ansStatus = updatepb.Status_STATUS_RUNNING
	default:
		ansStatus = updatepb.Status_STATUS_UNSPECIFIED
	}

	return &updatepb.StatusReply{Status: ansStatus}, nil
}

func (s *Server) Update(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	if err := s.service.Update(ctx); err != nil {
		if errors.Is(err, core.ErrAlreadyRunning) {
			return &emptypb.Empty{}, status.Error(codes.AlreadyExists, "already running")
		}
		s.log.Error("update failed", "error", err)
		return &emptypb.Empty{}, status.Error(codes.Internal, ErrMessageInternalError)
	}
	s.log.Info("update completed successfully")
	return &emptypb.Empty{}, nil
}

func (s *Server) Stats(ctx context.Context, _ *emptypb.Empty) (*updatepb.StatsReply, error) {
	stats, err := s.service.Stats(ctx)
	if err != nil {
		s.log.Error("get stats", "error", err)
		return nil, status.Error(codes.Internal, ErrMessageInternalError)
	}

	return &updatepb.StatsReply{
		WordsTotal:    int64(stats.WordsTotal),
		WordsUnique:   int64(stats.WordsUnique),
		ComicsTotal:   int64(stats.ComicsTotal),
		ComicsFetched: int64(stats.ComicsFetched),
	}, nil
}

func (s *Server) Drop(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	if err := s.service.Drop(ctx); err != nil {
		if errors.Is(err, core.ErrAlreadyRunning) {
			return &emptypb.Empty{}, status.Error(codes.AlreadyExists, "already running")
		}
		s.log.Error("drop", "error", err)
		return nil, status.Error(codes.Internal, ErrMessageInternalError)
	}
	s.log.Info("drop completed successfully")
	return &emptypb.Empty{}, nil
}
