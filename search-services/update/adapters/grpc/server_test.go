package grpc

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"yadro.com/course/update/core"
	"yadro.com/course/update/mocks"
	updatepb "yadro.com/course/update/proto/update"
)

func dummyLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestServer_Ping(t *testing.T) {
	t.Parallel()
	srv := NewServer(mocks.NewMockUpdater(t), dummyLogger())

	resp, err := srv.Ping(context.Background(), &emptypb.Empty{})

	require.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestServer_Status(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		serviceStatus  core.ServiceStatus
		expectedStatus updatepb.Status
	}{
		{name: "idle", serviceStatus: core.StatusIdle, expectedStatus: updatepb.Status_STATUS_IDLE},
		{name: "running", serviceStatus: core.StatusRunning, expectedStatus: updatepb.Status_STATUS_RUNNING},
		{name: "unknown", serviceStatus: core.ServiceStatus("unknown"), expectedStatus: updatepb.Status_STATUS_UNSPECIFIED},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			updater := mocks.NewMockUpdater(t)
			srv := NewServer(updater, dummyLogger())
			updater.EXPECT().Status(mock.Anything).Return(tt.serviceStatus, nil)

			resp, err := srv.Status(context.Background(), &emptypb.Empty{})

			require.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.GetStatus())
		})
	}
}

func TestServer_StatusError(t *testing.T) {
	t.Parallel()
	updater := mocks.NewMockUpdater(t)
	srv := NewServer(updater, dummyLogger())
	updater.EXPECT().Status(mock.Anything).Return(core.ServiceStatus(""), errors.New("status error"))

	resp, err := srv.Status(context.Background(), &emptypb.Empty{})

	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Equal(t, codes.Internal, status.Code(err))
}

func TestServer_Update(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		serviceErr   error
		expectedCode codes.Code
	}{
		{name: "success", serviceErr: nil, expectedCode: codes.OK},
		{name: "already running", serviceErr: core.ErrAlreadyRunning, expectedCode: codes.AlreadyExists},
		{name: "internal", serviceErr: errors.New("update error"), expectedCode: codes.Internal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			updater := mocks.NewMockUpdater(t)
			srv := NewServer(updater, dummyLogger())
			updater.EXPECT().Update(mock.Anything).Return(tt.serviceErr)

			resp, err := srv.Update(context.Background(), &emptypb.Empty{})

			if tt.expectedCode == codes.OK {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
			assert.NotNil(t, resp)
			assert.Equal(t, tt.expectedCode, status.Code(err))
		})
	}
}

func TestServer_Stats(t *testing.T) {
	t.Parallel()
	updater := mocks.NewMockUpdater(t)
	srv := NewServer(updater, dummyLogger())
	updater.EXPECT().Stats(mock.Anything).Return(core.ServiceStats{
		DBStats: core.DBStats{
			WordsTotal:    10,
			WordsUnique:   4,
			ComicsFetched: 3,
		},
		ComicsTotal: 5,
	}, nil)

	resp, err := srv.Stats(context.Background(), &emptypb.Empty{})

	require.NoError(t, err)
	assert.Equal(t, int64(10), resp.GetWordsTotal())
	assert.Equal(t, int64(4), resp.GetWordsUnique())
	assert.Equal(t, int64(3), resp.GetComicsFetched())
	assert.Equal(t, int64(5), resp.GetComicsTotal())
}

func TestServer_StatsError(t *testing.T) {
	t.Parallel()
	updater := mocks.NewMockUpdater(t)
	srv := NewServer(updater, dummyLogger())
	updater.EXPECT().Stats(mock.Anything).Return(core.ServiceStats{}, errors.New("stats error"))

	resp, err := srv.Stats(context.Background(), &emptypb.Empty{})

	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Equal(t, codes.Internal, status.Code(err))
}

func TestServer_Drop(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		serviceErr   error
		expectedCode codes.Code
	}{
		{name: "success", serviceErr: nil, expectedCode: codes.OK},
		{name: "already running", serviceErr: core.ErrAlreadyRunning, expectedCode: codes.AlreadyExists},
		{name: "internal", serviceErr: errors.New("drop error"), expectedCode: codes.Internal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			updater := mocks.NewMockUpdater(t)
			srv := NewServer(updater, dummyLogger())
			updater.EXPECT().Drop(mock.Anything).Return(tt.serviceErr)

			resp, err := srv.Drop(context.Background(), &emptypb.Empty{})

			if tt.expectedCode == codes.OK {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
			assert.Equal(t, tt.expectedCode, status.Code(err))
			if tt.expectedCode == codes.Internal {
				assert.Nil(t, resp)
			} else {
				assert.NotNil(t, resp)
			}
		})
	}
}
