package db

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"yadro.com/course/search/adapters/db/sqlc"
	"yadro.com/course/search/core"
)

const adapterOP = "DB"

type DB struct {
	log     *slog.Logger
	pool    *pgxpool.Pool
	queries Queries
}

type Queries interface {
	Search(context.Context, sqlc.SearchParams) ([]sqlc.SearchRow, error)
	AllComics(context.Context) ([]sqlc.Comic, error)
	ComicsByListIDs(context.Context, []int32) ([]sqlc.Comic, error)
}

func New(log *slog.Logger, address string) (*DB, error) {
	pool, err := pgxpool.New(context.Background(), address)
	if err != nil {
		return nil, fmt.Errorf("failed to create pool: %w", err)
	}

	llog := log.With("adapter", adapterOP)
	return &DB{
		log:     llog,
		pool:    pool,
		queries: sqlc.New(pool),
	}, nil
}

func (db *DB) Search(ctx context.Context, words []string, limit int) ([]core.ComicsSearchInfo, error) {
	rows, err := db.queries.Search(ctx, sqlc.SearchParams{
		Column1: words,
		Limit:   int32(limit),
	})
	if err != nil {
		db.log.Error("search query failed", "error", err)
		return nil, fmt.Errorf("%w: %w", core.ErrSearchFailed, err)
	}

	result := make([]core.ComicsSearchInfo, 0, len(rows))
	for _, row := range rows {
		result = append(result, core.ComicsSearchInfo{
			Id:  row.ID,
			Url: row.Url,
		})
	}

	return result, nil
}

func (db *DB) AllComics(ctx context.Context) ([]core.ComicWithWords, error) {
	rows, err := db.queries.AllComics(ctx)
	if err != nil {
		db.log.Error("all comics query failed", "error", err)
		return nil, fmt.Errorf("%w: %w", core.ErrSearchFailed, err)
	}

	result := make([]core.ComicWithWords, 0, len(rows))
	for _, row := range rows {
		result = append(result, core.ComicWithWords{
			ID:    row.ID,
			URL:   row.Url,
			Words: row.Words,
		})
	}

	return result, nil
}

func (db *DB) Close() {
	db.pool.Close()
}

func (db *DB) ComicsByIDList(ctx context.Context, ids []int) ([]core.ComicWithWords, error) {
	int32Ids := make([]int32, 0, len(ids))
	for _, id := range ids {
		int32Ids = append(int32Ids, int32(id))
	}

	rows, err := db.queries.ComicsByListIDs(ctx, int32Ids)
	if err != nil {
		db.log.Error("comics query failed", "error", err)
		return nil, fmt.Errorf("%w: %w", core.ErrSearchFailed, err)
	}

	result := make([]core.ComicWithWords, 0, len(rows))
	for _, row := range rows {
		result = append(result, core.ComicWithWords{
			ID:    row.ID,
			URL:   row.Url,
			Words: row.Words,
		})
	}

	return result, nil
}
