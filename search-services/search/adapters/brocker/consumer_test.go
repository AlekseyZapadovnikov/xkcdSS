package brocker

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"yadro.com/course/search/mocks"
)

func dummyLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestConsumer_ConsumeUpdateSignal(t *testing.T) {
	t.Parallel()
	nc := mocks.NewMockNATSConn(t)
	index := mocks.NewMockIndex(t)
	consumer := &Consumer{log: dummyLogger(), topicName: "xkcd.db.updated", nc: nc, ind: index}

	index.EXPECT().UpdateWithIDs(mock.Anything, []int{1, 2}).Return(5, nil)
	nc.EXPECT().Subscribe("xkcd.db.updated", mock.Anything).RunAndReturn(
		func(subj string, cb nats.MsgHandler) (*nats.Subscription, error) {
			cb(&nats.Msg{Data: []byte(`{"signal":"update","ids":[1,2]}`)})
			return &nats.Subscription{}, nil
		},
	)

	consumer.consume()
}

func TestConsumer_ConsumeDropSignal(t *testing.T) {
	t.Parallel()
	nc := mocks.NewMockNATSConn(t)
	index := mocks.NewMockIndex(t)
	consumer := &Consumer{log: dummyLogger(), topicName: "xkcd.db.updated", nc: nc, ind: index}

	index.EXPECT().Drop(mock.Anything).Return()
	nc.EXPECT().Subscribe("xkcd.db.updated", mock.Anything).RunAndReturn(
		func(subj string, cb nats.MsgHandler) (*nats.Subscription, error) {
			cb(&nats.Msg{Data: []byte(`{"signal":"drop"}`)})
			return &nats.Subscription{}, nil
		},
	)

	consumer.consume()
}

func TestConsumer_ConsumeIgnoresInvalidJSON(t *testing.T) {
	t.Parallel()
	nc := mocks.NewMockNATSConn(t)
	index := mocks.NewMockIndex(t)
	consumer := &Consumer{log: dummyLogger(), topicName: "xkcd.db.updated", nc: nc, ind: index}

	nc.EXPECT().Subscribe("xkcd.db.updated", mock.Anything).RunAndReturn(
		func(subj string, cb nats.MsgHandler) (*nats.Subscription, error) {
			cb(&nats.Msg{Data: []byte(`{`)})
			return &nats.Subscription{}, nil
		},
	)

	consumer.consume()
}

func TestConsumer_ConsumeLogsSubscribeError(t *testing.T) {
	t.Parallel()
	nc := mocks.NewMockNATSConn(t)
	index := mocks.NewMockIndex(t)
	consumer := &Consumer{log: dummyLogger(), topicName: "xkcd.db.updated", nc: nc, ind: index}

	nc.EXPECT().Subscribe("xkcd.db.updated", mock.Anything).Return(nil, errors.New("subscribe failed"))

	consumer.consume()
}

func TestConsumer_Close(t *testing.T) {
	t.Parallel()
	nc := mocks.NewMockNATSConn(t)
	consumer := &Consumer{log: dummyLogger(), topicName: "xkcd.db.updated", nc: nc}
	expectedErr := errors.New("drain failed")

	nc.EXPECT().Drain().Return(expectedErr)

	err := consumer.Close()

	require.ErrorIs(t, err, expectedErr)
}

func TestConsumer_StartClosesOnContextDone(t *testing.T) {
	t.Parallel()
	nc := mocks.NewMockNATSConn(t)
	index := mocks.NewMockIndex(t)
	consumer := &Consumer{log: dummyLogger(), topicName: "xkcd.db.updated", nc: nc, ind: index}
	ctx, cancel := context.WithCancel(context.Background())
	subscribed := make(chan struct{})
	done := make(chan error, 1)

	nc.EXPECT().Subscribe("xkcd.db.updated", mock.Anything).RunAndReturn(
		func(subj string, cb nats.MsgHandler) (*nats.Subscription, error) {
			close(subscribed)
			return &nats.Subscription{}, nil
		},
	)
	nc.EXPECT().Drain().Return(nil)

	go func() {
		done <- consumer.Start(ctx)
	}()
	<-subscribed
	cancel()

	require.NoError(t, <-done)
}
