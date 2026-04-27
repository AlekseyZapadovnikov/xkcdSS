package grpc

import (
	"context"
	"log/slog"

	"google.golang.org/protobuf/types/known/emptypb"
	"yadro.com/course/search/core"
	searchpb "yadro.com/course/search/proto/search"
)

type SearchPort interface {
	Search(ctx context.Context, limit int64, query string) (core.SearchResult, error)
	ISearch(ctx context.Context, limit int64, query string) (core.SearchResult, error)
}

func NewServer(log *slog.Logger, usecase SearchPort) *Server {
	return &Server{log: log, usecase: usecase}
}

type Server struct {
	searchpb.UnimplementedSearchServer

	log     *slog.Logger
	usecase SearchPort
}

func (s *Server) Ping(_ context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *Server) Search(ctx context.Context, req *searchpb.SearchRequest) (*searchpb.SearchResponse, error) {
	results, err := s.usecase.Search(ctx, req.Limit, req.Phrase)

	if err != nil {
		s.log.Error("failed to search from DB", "err", err)
		return nil, err
	}

	number := len(results.Comics)
	resList := make([]*searchpb.Comic, 0, number)
	for _, c := range results.Comics {
		resList = append(resList, &searchpb.Comic{Id: int64(c.Id), Url: c.Url})
	}

	s.log.Info("search comic from db completed", "phrase", req.Phrase, "count", number)
	return &searchpb.SearchResponse{Comics: resList, Total: int64(number)}, nil
}

func (s *Server) ISearch(ctx context.Context, req *searchpb.SearchRequest) (*searchpb.SearchResponse, error) {
	results, err := s.usecase.ISearch(ctx, req.Limit, req.Phrase)
	if err != nil {
		s.log.Error("failed to search from index", "err", err)
		return nil, err
	}

	number := len(results.Comics)
	resList := make([]*searchpb.Comic, 0, number)
	for _, c := range results.Comics {
		resList = append(resList, &searchpb.Comic{Id: int64(c.Id), Url: c.Url})
	}

	s.log.Info("search comic from index completed", "phrase", req.Phrase, "count", number)
	return &searchpb.SearchResponse{Comics: resList, Total: int64(number)}, nil
}
