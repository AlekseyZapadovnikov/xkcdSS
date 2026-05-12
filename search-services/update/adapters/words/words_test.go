package words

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
	"yadro.com/course/update/core"
	"yadro.com/course/update/mocks"
	wordspb "yadro.com/course/update/proto/words"
)

func dummyLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestClient_Norm(t *testing.T) {
	t.Parallel()
	wordsClient := mocks.NewMockWordsClient(t)
	client := &Client{log: dummyLogger(), client: wordsClient}

	wordsClient.EXPECT().Norm(mock.Anything, mock.MatchedBy(func(req *wordspb.WordsRequest) bool {
		return req.GetPhrase() == "some phrase"
	})).Return(&wordspb.WordsReply{Words: []string{"some", "phrase"}}, nil)

	normalized, err := client.Norm(context.Background(), "some phrase")

	require.NoError(t, err)
	assert.Equal(t, []string{"some", "phrase"}, normalized)
}

func TestClient_NormMapsResourceExhaustedToBadArguments(t *testing.T) {
	t.Parallel()
	wordsClient := mocks.NewMockWordsClient(t)
	client := &Client{log: dummyLogger(), client: wordsClient}

	wordsClient.EXPECT().Norm(mock.Anything, mock.Anything).Return(nil, status.Error(codes.ResourceExhausted, "too large"))

	normalized, err := client.Norm(context.Background(), "some phrase")

	require.ErrorIs(t, err, core.ErrBadArguments)
	assert.Nil(t, normalized)
}

func TestClient_NormReturnsGenericError(t *testing.T) {
	t.Parallel()
	wordsClient := mocks.NewMockWordsClient(t)
	client := &Client{log: dummyLogger(), client: wordsClient}
	expectedErr := errors.New("grpc error")

	wordsClient.EXPECT().Norm(mock.Anything, mock.Anything).Return(nil, expectedErr)

	normalized, err := client.Norm(context.Background(), "some phrase")

	require.ErrorIs(t, err, expectedErr)
	assert.Nil(t, normalized)
}
