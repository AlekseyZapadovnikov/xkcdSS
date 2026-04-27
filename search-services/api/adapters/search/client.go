package search

import (
	"context"
	"errors"
	"fmt"
	"time"

	grpc_timeout "github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/timeout"
	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"yadro.com/course/api/config"
	"yadro.com/course/api/core"
	searchpb "yadro.com/course/api/proto/search"
)

const opSearchRPC = "search rpc"

type Client struct {
	conn   *grpc.ClientConn
	client searchpb.SearchClient
}

func NewClient(cfg config.SearchClientConfig) (*Client, error) {
	conn, err := grpc.NewClient(
		cfg.Address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithConnectParams(grpc.ConnectParams{
			Backoff: backoff.Config{
				BaseDelay:  1 * time.Second,
				Multiplier: 1.6,
				MaxDelay:   10 * time.Second,
			},
			MinConnectTimeout: 10 * time.Second,
		}),
		grpc.WithUnaryInterceptor(grpc_timeout.UnaryClientInterceptor(cfg.Timeout)),
	)
	if err != nil {
		return nil, fmt.Errorf("create search grpc client: %w", err)
	}
	return &Client{
		conn:   conn,
		client: searchpb.NewSearchClient(conn),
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

func (c *Client) Search(ctx context.Context, limit int64, query string) (core.SearchResult, error) {
	resp, err := c.client.Search(ctx, &searchpb.SearchRequest{
		Phrase: query,
		Limit:  limit,
	})

	if err != nil {
		return core.SearchResult{}, mapSearchError(ctx, err)
	}

	comicsInfo := make([]core.ComicsSearchInfo, 0, len(resp.Comics))
	for _, comic := range resp.Comics {
		comicsInfo = append(comicsInfo, core.ComicsSearchInfo{
			Id:  int(comic.Id),
			Url: comic.Url,
		})
	}
	return core.SearchResult{
		Comics: comicsInfo,
		Total:  len(comicsInfo),
	}, nil
}

func (c *Client) ISearch(ctx context.Context, limit int64, query string) (core.SearchResult, error) {
	resp, err := c.client.ISearch(ctx, &searchpb.SearchRequest{
		Phrase: query,
		Limit:  limit,
	})

	if err != nil {
		return core.SearchResult{}, mapSearchError(ctx, err)
	}

	comicsInfo := make([]core.ComicsSearchInfo, 0, len(resp.Comics))
	for _, comic := range resp.Comics {
		comicsInfo = append(comicsInfo, core.ComicsSearchInfo{
			Id:  int(comic.Id),
			Url: comic.Url,
		})
	}
	return core.SearchResult{
		Comics: comicsInfo,
		Total:  len(comicsInfo),
	}, nil
}

func mapSearchError(ctx context.Context, err error) error {
	if errors.Is(ctx.Err(), context.Canceled) {
		return fmt.Errorf("%s: %w", opSearchRPC, context.Canceled)
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("%s: %w", opSearchRPC, context.DeadlineExceeded)
	}

	st, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("%s: %w", opSearchRPC, err)
	}

	switch st.Code() {
	case codes.ResourceExhausted:
		return fmt.Errorf("%s: %w", opSearchRPC, core.ErrBadArguments)

	case codes.Canceled:
		return fmt.Errorf("%s: %w", opSearchRPC, core.ErrUpstreamCanceled)
	case codes.DeadlineExceeded:
		return fmt.Errorf("%s: %w", opSearchRPC, core.ErrUpstreamTimeout)

	default:
		return fmt.Errorf("%s: %w", opSearchRPC, err)
	}
}
