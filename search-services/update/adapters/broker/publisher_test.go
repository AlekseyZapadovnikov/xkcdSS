package broker

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"yadro.com/course/update/mocks"
)

func TestPublisher_Publish(t *testing.T) {
	t.Parallel()
	conn := mocks.NewMockNATSConn(t)
	publisher := &Publisher{nc: conn}

	conn.EXPECT().Publish(topic, mock.MatchedBy(func(data []byte) bool {
		var decoded SendData
		if err := json.Unmarshal(data, &decoded); err != nil {
			return false
		}
		return decoded.Signal == "update" && assert.ObjectsAreEqual([]int{1, 2}, decoded.IDs)
	})).Return(nil).Once()
	conn.EXPECT().Flush().Return(nil).Once()

	err := publisher.Publish(context.Background(), "update", []int{1, 2})

	require.NoError(t, err)
}

func TestPublisher_PublishRetriesThreeTimes(t *testing.T) {
	t.Parallel()
	conn := mocks.NewMockNATSConn(t)
	publisher := &Publisher{nc: conn}
	expectedErr := errors.New("publish error")

	conn.EXPECT().Publish(topic, mock.Anything).Return(expectedErr).Times(3)

	err := publisher.Publish(context.Background(), "update", []int{1})

	require.Error(t, err)
	assert.ErrorContains(t, err, "failed after 3 attempts")
}

func TestPublisher_PublishReturnsFlushError(t *testing.T) {
	t.Parallel()
	conn := mocks.NewMockNATSConn(t)
	publisher := &Publisher{nc: conn}
	expectedErr := errors.New("flush error")

	conn.EXPECT().Publish(topic, mock.Anything).Return(nil).Once()
	conn.EXPECT().Flush().Return(expectedErr).Once()

	err := publisher.Publish(context.Background(), "update", []int{1})

	require.Error(t, err)
	assert.ErrorContains(t, err, "flush failed")
}

func TestPublisher_Close(t *testing.T) {
	t.Parallel()
	conn := mocks.NewMockNATSConn(t)
	publisher := &Publisher{nc: conn}
	conn.EXPECT().Close().Return().Once()

	publisher.Close()
}
