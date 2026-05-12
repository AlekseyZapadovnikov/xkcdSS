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
	"yadro.com/course/search/mocks"
	wordspb "yadro.com/course/search/proto/words"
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

	words, err := client.Norm(context.Background(), "some phrase")

	require.NoError(t, err)
	assert.Equal(t, []string{"some", "phrase"}, words)
}

func TestClient_NormReturnsError(t *testing.T) {
	t.Parallel()
	wordsClient := mocks.NewMockWordsClient(t)
	client := &Client{log: dummyLogger(), client: wordsClient}
	expectedErr := errors.New("grpc error")

	wordsClient.EXPECT().Norm(mock.Anything, mock.Anything).Return(nil, expectedErr)

	words, err := client.Norm(context.Background(), "some phrase")

	require.ErrorIs(t, err, expectedErr)
	assert.Nil(t, words)
}
