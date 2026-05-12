package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
)

const topic = "xkcd.db.updated"

type Publisher struct {
	nc NATSConn
}

type NATSConn interface {
	Publish(subj string, data []byte) error
	Flush() error
	Close()
}

func NewPublisher(address string) (*Publisher, error) {
	nc, err := nats.Connect(address,
		nats.Timeout(5*time.Second),
		nats.MaxReconnects(3),
	)
	if err != nil {
		return nil, fmt.Errorf("connect to broker: %w", err)
	}

	return &Publisher{nc: nc}, nil
}

type SendData struct {
	Signal string `json:"signal"`
	IDs    []int  `json:"ids"`
}

func (p *Publisher) Publish(ctx context.Context, signal string, ids []int) error {
	data, err := json.Marshal(SendData{Signal: signal, IDs: ids})
	if err != nil {
		return fmt.Errorf("fail to marshal data: %w", err)
	}

	var lastErr error
	for range 3 {
		lastErr = p.nc.Publish(topic, data)
		if lastErr == nil {
			if err := p.nc.Flush(); err != nil {
				return fmt.Errorf("flush failed: %w", err)
			}
			return nil
		}
	}

	return fmt.Errorf("failed after 3 attempts: %w", lastErr)
}

func (p *Publisher) Close() {
	p.nc.Close()
}
