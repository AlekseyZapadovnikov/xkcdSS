package core_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"yadro.com/course/search/core"
	"yadro.com/course/search/mocks"
)

func dummyLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestService_Search(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	words := mocks.NewMockWords(t)
	index := mocks.NewMockIndexStorage(t)
	svc := core.NewService(dummyLogger(), db, words, index)
	ctx := context.Background()

	words.EXPECT().Norm(ctx, "hello world").Return([]string{"hello", "world"}, nil)
	db.EXPECT().Search(ctx, []string{"hello", "world"}, 10).Return([]core.ComicsSearchInfo{
		{Id: 1, Url: "https://xkcd.test/1.png"},
		{Id: 2, Url: "https://xkcd.test/2.png"},
	}, nil)

	result, err := svc.Search(ctx, 10, "hello world")

	require.NoError(t, err)
	assert.Equal(t, 2, result.Total)
	assert.Equal(t, []core.ComicsSearchInfo{
		{Id: 1, Url: "https://xkcd.test/1.png"},
		{Id: 2, Url: "https://xkcd.test/2.png"},
	}, result.Comics)
}

func TestService_SearchReturnsEmptyResultForEmptyWords(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	words := mocks.NewMockWords(t)
	index := mocks.NewMockIndexStorage(t)
	svc := core.NewService(dummyLogger(), db, words, index)
	ctx := context.Background()

	words.EXPECT().Norm(ctx, "   ").Return([]string{}, nil)

	result, err := svc.Search(ctx, 10, "   ")

	require.NoError(t, err)
	assert.Empty(t, result.Comics)
	assert.Zero(t, result.Total)
}

func TestService_SearchReturnsWordsError(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	words := mocks.NewMockWords(t)
	index := mocks.NewMockIndexStorage(t)
	svc := core.NewService(dummyLogger(), db, words, index)
	ctx := context.Background()
	expectedErr := errors.New("norm failed")

	words.EXPECT().Norm(ctx, "hello").Return(nil, expectedErr)

	result, err := svc.Search(ctx, 10, "hello")

	require.ErrorIs(t, err, expectedErr)
	assert.Zero(t, result)
}

func TestService_SearchReturnsDBError(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	words := mocks.NewMockWords(t)
	index := mocks.NewMockIndexStorage(t)
	svc := core.NewService(dummyLogger(), db, words, index)
	ctx := context.Background()
	expectedErr := errors.New("search failed")

	words.EXPECT().Norm(ctx, "hello").Return([]string{"hello"}, nil)
	db.EXPECT().Search(ctx, []string{"hello"}, 10).Return(nil, expectedErr)

	result, err := svc.Search(ctx, 10, "hello")

	require.ErrorIs(t, err, expectedErr)
	assert.Zero(t, result)
}

func TestService_ISearch(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	words := mocks.NewMockWords(t)
	index := mocks.NewMockIndexStorage(t)
	svc := core.NewService(dummyLogger(), db, words, index)
	ctx := context.Background()

	words.EXPECT().Norm(ctx, "hello world").Return([]string{"hello", "world"}, nil)
	index.EXPECT().Search(mock.MatchedBy(func(got []string) bool {
		return assert.ObjectsAreEqual([]string{"hello", "world"}, got)
	}), 5).Return([]core.ComicMatch{
		{ID: 3, URL: "https://xkcd.test/3.png", Matches: 2},
		{ID: 4, URL: "https://xkcd.test/4.png", Matches: 1},
	})

	result, err := svc.ISearch(ctx, 5, "hello world")

	require.NoError(t, err)
	assert.Equal(t, 2, result.Total)
	assert.Equal(t, []core.ComicsSearchInfo{
		{Id: 3, Url: "https://xkcd.test/3.png"},
		{Id: 4, Url: "https://xkcd.test/4.png"},
	}, result.Comics)
}

func TestService_ISearchReturnsEmptyResultForEmptyWords(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	words := mocks.NewMockWords(t)
	index := mocks.NewMockIndexStorage(t)
	svc := core.NewService(dummyLogger(), db, words, index)
	ctx := context.Background()

	words.EXPECT().Norm(ctx, "").Return([]string{}, nil)

	result, err := svc.ISearch(ctx, 5, "")

	require.NoError(t, err)
	assert.Zero(t, result)
}

func TestService_ISearchReturnsWordsError(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	words := mocks.NewMockWords(t)
	index := mocks.NewMockIndexStorage(t)
	svc := core.NewService(dummyLogger(), db, words, index)
	ctx := context.Background()
	expectedErr := errors.New("norm failed")

	words.EXPECT().Norm(ctx, "hello").Return(nil, expectedErr)

	result, err := svc.ISearch(ctx, 5, "hello")

	require.ErrorIs(t, err, expectedErr)
	assert.Zero(t, result)
}
