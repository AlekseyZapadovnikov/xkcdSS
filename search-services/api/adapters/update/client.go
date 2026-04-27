package update

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	emptypb "google.golang.org/protobuf/types/known/emptypb"

	"yadro.com/course/api/config"
	"yadro.com/course/api/core"
	updatepb "yadro.com/course/api/proto/update"
)

const (
	opUpdatePingRPC   = "update ping rpc"
	opUpdateStatusRPC = "update status rpc"
	opUpdateStatsRPC  = "update stats rpc"
	opUpdateRunRPC    = "update run rpc"
	opUpdateDropRPC   = "update drop rpc"
)

type Client struct {
	conn   *grpc.ClientConn
	client updatepb.UpdateClient
}

func NewClient(cfg config.UpdateClientConfig) (*Client, error) {
	conn, err := grpc.NewClient(
		cfg.Address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("create grpc client: %w", err)
	}

	return &Client{
		conn:   conn,
		client: updatepb.NewUpdateClient(conn),
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) Ping(ctx context.Context) error {
	if _, err := c.client.Ping(ctx, &emptypb.Empty{}); err != nil {
		return mapUpdateError(ctx, opUpdatePingRPC, err)
	}
	return nil
}

func (c *Client) Status(ctx context.Context) (core.UpdateStatus, error) {
	reply, err := c.client.Status(ctx, &emptypb.Empty{})
	if err != nil {
		return "", mapUpdateError(ctx, opUpdateStatusRPC, err)
	}

	statusValue, err := mapStatus(reply.GetStatus())
	if err != nil {
		return "", fmt.Errorf("%s: %w", opUpdateStatusRPC, core.ErrInternal)
	}

	return statusValue, nil
}

func mapStatus(status updatepb.Status) (core.UpdateStatus, error) {
	switch status {
	case updatepb.Status_STATUS_IDLE:
		return core.StatusIdle, nil
	case updatepb.Status_STATUS_RUNNING:
		return core.StatusRunning, nil
	default:
		return "", fmt.Errorf("unknown update status: %s", status.String())
	}
}

func (c *Client) Stats(ctx context.Context) (core.UpdateStats, error) {
	reply, err := c.client.Stats(ctx, &emptypb.Empty{})
	if err != nil {
		return core.UpdateStats{}, mapUpdateError(ctx, opUpdateStatsRPC, err)
	}

	return core.UpdateStats{
		WordsTotal:    reply.GetWordsTotal(),
		WordsUnique:   reply.GetWordsUnique(),
		ComicsTotal:   reply.GetComicsTotal(),
		ComicsFetched: reply.GetComicsFetched(),
	}, nil
}

func (c *Client) Update(ctx context.Context) error {
	if _, err := c.client.Update(ctx, &emptypb.Empty{}); err != nil {
		return mapUpdateError(ctx, opUpdateRunRPC, err)
	}

	return nil
}

func (c *Client) Drop(ctx context.Context) error {
	if _, err := c.client.Drop(ctx, &emptypb.Empty{}); err != nil {
		return mapUpdateError(ctx, opUpdateDropRPC, err)
	}

	return nil
}

func mapUpdateError(ctx context.Context, op string, err error) error {
	if errors.Is(ctx.Err(), context.Canceled) {
		return fmt.Errorf("%s: %w", op, context.Canceled)
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("%s: %w", op, context.DeadlineExceeded)
	}

	st, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("%s: %w", op, err)
	}

	switch st.Code() {
	case codes.AlreadyExists:
		return fmt.Errorf("%s: %w", op, core.ErrAlreadyRunning)

	case codes.Canceled:
		return fmt.Errorf("%s: %w", op, core.ErrUpstreamCanceled)
	case codes.DeadlineExceeded:
		return fmt.Errorf("%s: %w", op, core.ErrUpstreamTimeout)

	default:
		return fmt.Errorf("%s: %w", op, err)
	}
}

var _ core.UpdatePort = (*Client)(nil)
