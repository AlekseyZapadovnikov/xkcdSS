package words

import (
	"context"
	"errors"
	"log/slog"

	wordspb "yadro.com/course/words/proto/words"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

const maxRequestSizeBytes = 4096

type Normalizer interface {
	Normalize(ctx context.Context, phrase string) ([]string, error)
}

type Server struct {
	wordspb.UnimplementedWordsServer

	normalizer Normalizer
}

func NewServer(normalizer Normalizer) (*Server, error) {
	if normalizer == nil {
		return nil, errors.New("normalizer is nil")
	}

	return &Server{
		normalizer: normalizer,
	}, nil
}

func (s *Server) Ping(_ context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	slog.Debug("grpc ping handled")

	return &emptypb.Empty{}, nil
}

func (s *Server) Norm(ctx context.Context, req *wordspb.WordsRequest) (*wordspb.WordsReply, error) {
	const op = "transport.grpc.Norm"

	if err := validateNormRequest(req); err != nil {
		return nil, err
	}

	words, err := s.normalizer.Normalize(ctx, req.GetPhrase())
	if err != nil {
		slog.Error(
			"grpc norm failed",
			"op", op,
			"phrase_len", len(req.GetPhrase()),
			"error", err,
		)

		return nil, status.Error(codes.Internal, "failed to normalize phrase")
	}

	slog.Info(
		"grpc norm handled",
		"words_count", len(words),
	)

	return &wordspb.WordsReply{
		Words: words,
	}, nil
}

func validateNormRequest(req *wordspb.WordsRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, "request is nil")
	}

	if phraseSize(req.GetPhrase()) > maxRequestSizeBytes {
		return status.Errorf(
			codes.ResourceExhausted,
			"request size exceeds %d bytes",
			maxRequestSizeBytes,
		)
	}

	return nil
}

func phraseSize(phrase string) int {
	return len([]byte(phrase))
}
