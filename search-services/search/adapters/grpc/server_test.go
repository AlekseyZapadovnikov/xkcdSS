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
	"google.golang.org/protobuf/types/known/emptypb"
	"yadro.com/course/search/core"
	"yadro.com/course/search/mocks"
	searchpb "yadro.com/course/search/proto/search"
)

func dummyLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestServer_Ping(t *testing.T) {
	t.Parallel()
	server := NewServer(dummyLogger(), mocks.NewMockSearchPort(t))

	resp, err := server.Ping(context.Background(), &emptypb.Empty{})

	require.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestServer_Search(t *testing.T) {
	t.Parallel()
	usecase := mocks.NewMockSearchPort(t)
	server := NewServer(dummyLogger(), usecase)
	ctx := context.Background()

	usecase.EXPECT().Search(ctx, int64(10), "hello").Return(core.SearchResult{
		Comics: []core.ComicsSearchInfo{
			{Id: 1, Url: "https://xkcd.test/1.png"},
			{Id: 2, Url: "https://xkcd.test/2.png"},
		},
		Total: 2,
	}, nil)

	resp, err := server.Search(ctx, &searchpb.SearchRequest{Limit: 10, Phrase: "hello"})

	require.NoError(t, err)
	assert.Equal(t, int64(2), resp.GetTotal())
	assert.Equal(t, []*searchpb.Comic{
		{Id: 1, Url: "https://xkcd.test/1.png"},
		{Id: 2, Url: "https://xkcd.test/2.png"},
	}, resp.GetComics())
}

func TestServer_SearchReturnsUsecaseError(t *testing.T) {
	t.Parallel()
	usecase := mocks.NewMockSearchPort(t)
	server := NewServer(dummyLogger(), usecase)
	expectedErr := errors.New("search failed")

	usecase.EXPECT().Search(mock.Anything, int64(10), "hello").Return(core.SearchResult{}, expectedErr)

	resp, err := server.Search(context.Background(), &searchpb.SearchRequest{Limit: 10, Phrase: "hello"})

	require.ErrorIs(t, err, expectedErr)
	assert.Nil(t, resp)
}

func TestServer_ISearch(t *testing.T) {
	t.Parallel()
	usecase := mocks.NewMockSearchPort(t)
	server := NewServer(dummyLogger(), usecase)
	ctx := context.Background()

	usecase.EXPECT().ISearch(ctx, int64(5), "hello").Return(core.SearchResult{
		Comics: []core.ComicsSearchInfo{
			{Id: 3, Url: "https://xkcd.test/3.png"},
		},
		Total: 1,
	}, nil)

	resp, err := server.ISearch(ctx, &searchpb.SearchRequest{Limit: 5, Phrase: "hello"})

	require.NoError(t, err)
	assert.Equal(t, int64(1), resp.GetTotal())
	assert.Equal(t, []*searchpb.Comic{{Id: 3, Url: "https://xkcd.test/3.png"}}, resp.GetComics())
}

func TestServer_ISearchReturnsUsecaseError(t *testing.T) {
	t.Parallel()
	usecase := mocks.NewMockSearchPort(t)
	server := NewServer(dummyLogger(), usecase)
	expectedErr := errors.New("isearch failed")

	usecase.EXPECT().ISearch(mock.Anything, int64(5), "hello").Return(core.SearchResult{}, expectedErr)

	resp, err := server.ISearch(context.Background(), &searchpb.SearchRequest{Limit: 5, Phrase: "hello"})

	require.ErrorIs(t, err, expectedErr)
	assert.Nil(t, resp)
}
