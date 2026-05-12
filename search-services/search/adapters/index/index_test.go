package index_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"yadro.com/course/search/adapters/index"
	"yadro.com/course/search/core"
	"yadro.com/course/search/mocks"
)

func dummyLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestIndex_RebuildAndSearch(t *testing.T) {
	t.Parallel()
	source := mocks.NewMockIndexDB(t)
	idx := index.New(dummyLogger(), source)
	ctx := context.Background()

	source.EXPECT().AllComics(ctx).Return([]core.ComicWithWords{
		{ID: 1, URL: "https://xkcd.test/1.png", Words: []string{"foo", "bar"}},
		{ID: 2, URL: "https://xkcd.test/2.png", Words: []string{"foo"}},
		{ID: 3, URL: "https://xkcd.test/3.png", Words: []string{"foo", "bar"}},
	}, nil)

	err := idx.Rebuild(ctx)
	require.NoError(t, err)

	matches := idx.Search([]string{"foo", "bar"}, 0)

	assert.Equal(t, []core.ComicMatch{
		{ID: 1, URL: "https://xkcd.test/1.png", Matches: 2},
		{ID: 3, URL: "https://xkcd.test/3.png", Matches: 2},
		{ID: 2, URL: "https://xkcd.test/2.png", Matches: 1},
	}, matches)
}

func TestIndex_SearchAppliesLimit(t *testing.T) {
	t.Parallel()
	source := mocks.NewMockIndexDB(t)
	idx := index.New(dummyLogger(), source)
	ctx := context.Background()

	source.EXPECT().AllComics(ctx).Return([]core.ComicWithWords{
		{ID: 1, URL: "https://xkcd.test/1.png", Words: []string{"foo"}},
		{ID: 2, URL: "https://xkcd.test/2.png", Words: []string{"foo"}},
	}, nil)
	require.NoError(t, idx.Rebuild(ctx))

	matches := idx.Search([]string{"foo"}, 1)

	assert.Len(t, matches, 1)
	assert.Equal(t, 1, matches[0].ID)
}

func TestIndex_SearchEmptyWords(t *testing.T) {
	t.Parallel()
	idx := index.New(dummyLogger(), mocks.NewMockIndexDB(t))

	assert.Nil(t, idx.Search(nil, 10))
}

func TestIndex_RebuildReturnsSourceError(t *testing.T) {
	t.Parallel()
	source := mocks.NewMockIndexDB(t)
	idx := index.New(dummyLogger(), source)
	ctx := context.Background()
	expectedErr := errors.New("db failed")

	source.EXPECT().AllComics(ctx).Return(nil, expectedErr)

	err := idx.Rebuild(ctx)

	require.ErrorIs(t, err, expectedErr)
	assert.ErrorContains(t, err, "index rebuild")
}

func TestIndex_UpdateWithIDs(t *testing.T) {
	t.Parallel()
	source := mocks.NewMockIndexDB(t)
	idx := index.New(dummyLogger(), source)

	source.EXPECT().ComicsByIDList(mock.Anything, []int{4, 5}).Return([]core.ComicWithWords{
		{ID: 4, URL: "https://xkcd.test/4.png", Words: []string{"baz"}},
		{ID: 5, URL: "https://xkcd.test/5.png", Words: []string{"baz", "foo"}},
	}, nil)

	count, err := idx.UpdateWithIDs(context.Background(), []int{4, 5})

	require.NoError(t, err)
	assert.Equal(t, 2, count)
	assert.Equal(t, []core.ComicMatch{
		{ID: 5, URL: "https://xkcd.test/5.png", Matches: 2},
		{ID: 4, URL: "https://xkcd.test/4.png", Matches: 1},
	}, idx.Search([]string{"baz", "foo"}, 0))
}

func TestIndex_UpdateWithIDsReturnsSourceError(t *testing.T) {
	t.Parallel()
	source := mocks.NewMockIndexDB(t)
	idx := index.New(dummyLogger(), source)
	expectedErr := errors.New("db failed")

	source.EXPECT().ComicsByIDList(mock.Anything, []int{4}).Return(nil, expectedErr)

	count, err := idx.UpdateWithIDs(context.Background(), []int{4})

	require.ErrorIs(t, err, expectedErr)
	assert.Zero(t, count)
}

func TestIndex_Drop(t *testing.T) {
	t.Parallel()
	source := mocks.NewMockIndexDB(t)
	idx := index.New(dummyLogger(), source)
	ctx := context.Background()

	source.EXPECT().AllComics(ctx).Return([]core.ComicWithWords{
		{ID: 1, URL: "https://xkcd.test/1.png", Words: []string{"foo"}},
	}, nil)
	require.NoError(t, idx.Rebuild(ctx))

	idx.Drop(ctx)

	assert.Empty(t, idx.Search([]string{"foo"}, 0))
}
