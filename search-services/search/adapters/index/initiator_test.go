package index_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"yadro.com/course/search/adapters/index"
	"yadro.com/course/search/mocks"
)

func TestInitiator_StartRebuildsImmediately(t *testing.T) {
	t.Parallel()
	storage := mocks.NewMockStorage(t)
	initiator := index.NewInitiator(dummyLogger(), storage, time.Hour)
	storage.EXPECT().Rebuild(mock.Anything).Return(nil).Once()

	stop := initiator.Start(context.Background())
	require.NotNil(t, stop)

	stop()
}
