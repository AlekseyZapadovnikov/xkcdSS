package brocker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
)

type Index interface {
	UpdateWithIDs(context.Context, []int) (int, error)
	Drop(context.Context)
}

type Consumer struct {
	log       *slog.Logger
	topicName string
	nc        NATSConn
	ind       Index
}

type NATSConn interface {
	Subscribe(subj string, cb nats.MsgHandler) (*nats.Subscription, error)
	Drain() error
}

func NewConsumer(log *slog.Logger, address string, topicName string, ind Index) (*Consumer, error) {
	nc, err := nats.Connect(address,
		nats.Timeout(5*time.Second),
		nats.MaxReconnects(3),
	)
	if err != nil {
		return nil, fmt.Errorf("connect to broker: %w", err)
	}
	return &Consumer{
		log:       log,
		topicName: topicName,
		nc:        nc,
		ind:       ind,
	}, nil
}

func (c *Consumer) Close() error {
	return c.nc.Drain()
}

func (c *Consumer) Start(ctx context.Context) error {
	go c.consume()

	<-ctx.Done()
	return c.Close()
}

type InData struct {
	Signal string `json:"signal"`
	IDs    []int  `json:"ids"`
}

func (c *Consumer) consume() {
	_, err := c.nc.Subscribe(c.topicName, func(msg *nats.Msg) {
		var data InData
		if err := json.Unmarshal(msg.Data, &data); err != nil {
			c.log.Error("error unmarshalling message", "error", err)
			return
		}

		if data.Signal == "drop" {
			c.log.Info("received drop signal, clearing index")
			c.ind.Drop(context.Background())
			return
		}

		comicsInIndex, err := c.ind.UpdateWithIDs(context.Background(), data.IDs)
		if err != nil {
			c.log.Error("error updating index", "comics in index", comicsInIndex, "error", err)
		}
		c.log.Info("index was updated", "comics_count", comicsInIndex)
	})
	if err != nil {
		c.log.Error("error subscribing to topic", "topic", c.topicName, "error", err)
	}
}
