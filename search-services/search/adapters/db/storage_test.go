package db

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"yadro.com/course/search/adapters/db/sqlc"
	"yadro.com/course/search/core"
	"yadro.com/course/search/mocks"
)

func dummyLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func newTestDB(queries Queries) *DB {
	return &DB{
		log:     dummyLogger(),
		queries: queries,
	}
}

func TestDB_Search(t *testing.T) {
	t.Parallel()
	queries := mocks.NewMockQueries(t)
	storage := newTestDB(queries)
	ctx := context.Background()

	queries.EXPECT().Search(ctx, sqlc.SearchParams{
		Column1: []string{"foo", "bar"},
		Limit:   10,
	}).Return([]sqlc.SearchRow{
		{ID: 1, Url: "https://xkcd.test/1.png"},
		{ID: 2, Url: "https://xkcd.test/2.png"},
	}, nil)

	result, err := storage.Search(ctx, []string{"foo", "bar"}, 10)

	require.NoError(t, err)
	assert.Equal(t, []core.ComicsSearchInfo{
		{Id: 1, Url: "https://xkcd.test/1.png"},
		{Id: 2, Url: "https://xkcd.test/2.png"},
	}, result)
}

func TestDB_SearchWrapsError(t *testing.T) {
	t.Parallel()
	queries := mocks.NewMockQueries(t)
	storage := newTestDB(queries)
	expectedErr := errors.New("query failed")

	queries.EXPECT().Search(mock.Anything, mock.Anything).Return(nil, expectedErr)

	result, err := storage.Search(context.Background(), []string{"foo"}, 10)

	require.ErrorIs(t, err, core.ErrSearchFailed)
	assert.ErrorIs(t, err, expectedErr)
	assert.Nil(t, result)
}

func TestDB_AllComics(t *testing.T) {
	t.Parallel()
	queries := mocks.NewMockQueries(t)
	storage := newTestDB(queries)
	ctx := context.Background()

	queries.EXPECT().AllComics(ctx).Return([]sqlc.Comic{
		{ID: 1, Url: "https://xkcd.test/1.png", Words: []string{"foo"}},
		{ID: 2, Url: "https://xkcd.test/2.png", Words: []string{"bar"}},
	}, nil)

	result, err := storage.AllComics(ctx)

	require.NoError(t, err)
	assert.Equal(t, []core.ComicWithWords{
		{ID: 1, URL: "https://xkcd.test/1.png", Words: []string{"foo"}},
		{ID: 2, URL: "https://xkcd.test/2.png", Words: []string{"bar"}},
	}, result)
}

func TestDB_AllComicsWrapsError(t *testing.T) {
	t.Parallel()
	queries := mocks.NewMockQueries(t)
	storage := newTestDB(queries)
	expectedErr := errors.New("query failed")

	queries.EXPECT().AllComics(mock.Anything).Return(nil, expectedErr)

	result, err := storage.AllComics(context.Background())

	require.ErrorIs(t, err, core.ErrSearchFailed)
	assert.ErrorIs(t, err, expectedErr)
	assert.Nil(t, result)
}

func TestDB_ComicsByIDList(t *testing.T) {
	t.Parallel()
	queries := mocks.NewMockQueries(t)
	storage := newTestDB(queries)
	ctx := context.Background()

	queries.EXPECT().ComicsByListIDs(ctx, []int32{3, 5}).Return([]sqlc.Comic{
		{ID: 3, Url: "https://xkcd.test/3.png", Words: []string{"foo"}},
		{ID: 5, Url: "https://xkcd.test/5.png", Words: []string{"bar"}},
	}, nil)

	result, err := storage.ComicsByIDList(ctx, []int{3, 5})

	require.NoError(t, err)
	assert.Equal(t, []core.ComicWithWords{
		{ID: 3, URL: "https://xkcd.test/3.png", Words: []string{"foo"}},
		{ID: 5, URL: "https://xkcd.test/5.png", Words: []string{"bar"}},
	}, result)
}

func TestDB_ComicsByIDListWrapsError(t *testing.T) {
	t.Parallel()
	queries := mocks.NewMockQueries(t)
	storage := newTestDB(queries)
	expectedErr := errors.New("query failed")

	queries.EXPECT().ComicsByListIDs(mock.Anything, []int32{3}).Return(nil, expectedErr)

	result, err := storage.ComicsByIDList(context.Background(), []int{3})

	require.ErrorIs(t, err, core.ErrSearchFailed)
	assert.ErrorIs(t, err, expectedErr)
	assert.Nil(t, result)
}
