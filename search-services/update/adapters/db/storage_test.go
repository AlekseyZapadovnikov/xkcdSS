package db

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"yadro.com/course/update/adapters/db/sqlc"
	"yadro.com/course/update/core"
	"yadro.com/course/update/mocks"
)

func newTestDB(queries Queries) *DB {
	return &DB{
		queries:      queries,
		saveTimout:   time.Second,
		selectTimout: time.Second,
	}
}

func TestLastIDSetIfGreaterTracksMax(t *testing.T) {
	t.Parallel()
	var last lastID

	last.setIfGrater(10)
	last.setIfGrater(7)
	last.setIfGrater(11)

	assert.Equal(t, 11, last.get())
}

func TestDB_Add(t *testing.T) {
	t.Parallel()
	queries := mocks.NewMockQueries(t)
	db := newTestDB(queries)
	comics := core.Comics{
		ID:    7,
		URL:   "https://imgs.xkcd.com/comics/test.png",
		Words: []string{"xkcd", "test"},
	}

	queries.EXPECT().Add(mock.Anything, sqlc.AddParams{
		ID:    comics.ID,
		Url:   comics.URL,
		Words: comics.Words,
	}).Return(nil)

	err := db.Add(context.Background(), comics)

	require.NoError(t, err)
	assert.Equal(t, 7, db.LastID())
}

func TestDB_AddMapsUniqueViolation(t *testing.T) {
	t.Parallel()
	queries := mocks.NewMockQueries(t)
	db := newTestDB(queries)

	queries.EXPECT().Add(mock.Anything, mock.Anything).Return(&pgconn.PgError{Code: pgerrcode.UniqueViolation})

	err := db.Add(context.Background(), core.Comics{ID: 1})

	require.ErrorIs(t, err, core.ErrAlreadyExists)
}

func TestDB_AddWrapsGenericError(t *testing.T) {
	t.Parallel()
	queries := mocks.NewMockQueries(t)
	db := newTestDB(queries)
	expectedErr := errors.New("insert failed")

	queries.EXPECT().Add(mock.Anything, mock.Anything).Return(expectedErr)

	err := db.Add(context.Background(), core.Comics{ID: 1})

	require.Error(t, err)
	assert.ErrorIs(t, err, expectedErr)
	assert.ErrorContains(t, err, "save_commics_err")
}

func TestDB_Stats(t *testing.T) {
	t.Parallel()
	queries := mocks.NewMockQueries(t)
	db := newTestDB(queries)

	queries.EXPECT().Stats(mock.Anything).Return(sqlc.StatsRow{
		ComicsFetched: 3,
		WordsTotal:    10,
		WordsUnique:   7,
	}, nil)

	stats, err := db.Stats(context.Background())

	require.NoError(t, err)
	assert.Equal(t, core.DBStats{
		WordsTotal:    10,
		WordsUnique:   7,
		ComicsFetched: 3,
	}, stats)
}

func TestDB_StatsWrapsError(t *testing.T) {
	t.Parallel()
	queries := mocks.NewMockQueries(t)
	db := newTestDB(queries)
	expectedErr := errors.New("stats failed")

	queries.EXPECT().Stats(mock.Anything).Return(sqlc.StatsRow{}, expectedErr)

	stats, err := db.Stats(context.Background())

	require.Error(t, err)
	assert.ErrorIs(t, err, expectedErr)
	assert.ErrorContains(t, err, "get_stats_err")
	assert.Zero(t, stats)
}

func TestDB_IDs(t *testing.T) {
	t.Parallel()
	queries := mocks.NewMockQueries(t)
	db := newTestDB(queries)

	queries.EXPECT().IDs(mock.Anything).Return([]int{3, 1, 2}, nil)

	ids, err := db.IDs(context.Background())

	require.NoError(t, err)
	assert.Equal(t, []int{3, 1, 2}, ids)
}

func TestDB_IDsWrapsError(t *testing.T) {
	t.Parallel()
	queries := mocks.NewMockQueries(t)
	db := newTestDB(queries)
	expectedErr := errors.New("ids failed")

	queries.EXPECT().IDs(mock.Anything).Return(nil, expectedErr)

	ids, err := db.IDs(context.Background())

	require.Error(t, err)
	assert.ErrorIs(t, err, expectedErr)
	assert.ErrorContains(t, err, "get_ids_err")
	assert.Nil(t, ids)
}

func TestDB_Drop(t *testing.T) {
	t.Parallel()
	queries := mocks.NewMockQueries(t)
	db := newTestDB(queries)

	queries.EXPECT().Drop(mock.Anything).Return(nil)

	err := db.Drop(context.Background())

	require.NoError(t, err)
}
