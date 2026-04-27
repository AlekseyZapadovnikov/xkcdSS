package norm

import (
	"context"
	"errors"
	"fmt"

	grpc_timeout "github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/timeout"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	emptypb "google.golang.org/protobuf/types/known/emptypb"

	"yadro.com/course/api/config"
	"yadro.com/course/api/core"
	wordspb "yadro.com/course/api/proto/words"
)

const (
	opWordsNormRPC = "words norm rpc"
)

type Client struct {
	conn   *grpc.ClientConn
	client wordspb.WordsClient
}

func NewClient(cfg config.WordsClientConfig) (*Client, error) {
	conn, err := grpc.NewClient(
		cfg.Address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpc_timeout.UnaryClientInterceptor(cfg.Timeout)),
	)
	if err != nil {
		return nil, fmt.Errorf("create grpc client: %w", err)
	}

	return &Client{
		conn:   conn,
		client: wordspb.NewWordsClient(conn),
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) Ping(ctx context.Context) error {
	if _, err := c.client.Ping(ctx, &emptypb.Empty{}); err != nil {
		return fmt.Errorf("words ping rpc: %w", err)
	}

	return nil
}

func (c *Client) Norm(ctx context.Context, phrase string) ([]string, error) {
	reply, err := c.client.Norm(ctx, &wordspb.WordsRequest{Phrase: phrase})
	if err != nil {
		return nil, mapNormError(ctx, err)
	}

	return append([]string(nil), reply.GetWords()...), nil
}

func mapNormError(ctx context.Context, err error) error {
	if errors.Is(ctx.Err(), context.Canceled) {
		return fmt.Errorf("%s: %w", opWordsNormRPC, context.Canceled)
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("%s: %w", opWordsNormRPC, context.DeadlineExceeded)
	}

	st, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("%s: %w", opWordsNormRPC, err)
	}

	switch st.Code() {
	case codes.ResourceExhausted:
		return fmt.Errorf("%s: %w", opWordsNormRPC, core.ErrBadArguments)

	case codes.Canceled:
		return fmt.Errorf("%s: %w", opWordsNormRPC, core.ErrUpstreamCanceled)
	case codes.DeadlineExceeded:
		return fmt.Errorf("%s: %w", opWordsNormRPC, core.ErrUpstreamTimeout)

	default:
		return fmt.Errorf("%s: %w", opWordsNormRPC, err)
	}
}

var _ core.WordsPort = (*Client)(nil)
