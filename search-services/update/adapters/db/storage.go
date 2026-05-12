package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"yadro.com/course/update/adapters/db/sqlc"
	"yadro.com/course/update/core"
)

type lastID struct {
	lastID int
	mu     sync.Mutex
}

type Queries interface {
	Add(context.Context, sqlc.AddParams) error
	Stats(context.Context) (sqlc.StatsRow, error)
	IDs(context.Context) ([]int, error)
	Drop(context.Context) error
}

func (l *lastID) setIfGrater(lastID int) {
	l.mu.Lock()
	if l.lastID < lastID {
		l.lastID = lastID
	}
	l.mu.Unlock()
}

func (l *lastID) get() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.lastID
}

type DB struct {
	log     *slog.Logger
	queries Queries

	pgconn       *pgxpool.Pool
	lastID       lastID
	saveTimout   time.Duration
	selectTimout time.Duration
}

func New(log *slog.Logger, address string) (*DB, error) {
	pool, err := pgxpool.New(context.Background(), address)
	if err != nil {
		return nil, err
	}

	return &DB{
		log:          log,
		pgconn:       pool,
		queries:      sqlc.New(pool),
		saveTimout:   10 * time.Second,
		selectTimout: 10 * time.Second,
	}, nil
}

func (db *DB) Add(ctx context.Context, comics core.Comics) error {

	params := sqlc.AddParams{
		ID:    comics.ID,
		Url:   comics.URL,
		Words: comics.Words,
	}

	tctx, cancel := context.WithTimeout(ctx, db.saveTimout)
	defer cancel()

	err := db.queries.Add(tctx, params)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return core.ErrAlreadyExists
		}
		// нужно ли вот тут отдельно проверять является ли ошибка контекстовой ошибкой?
		return fmt.Errorf("save_commics_err: %w", err)
	}

	db.lastID.setIfGrater(comics.ID)

	return nil
}

func (db *DB) LastID() int {
	return db.lastID.get()
}

func (db *DB) Stats(ctx context.Context) (core.DBStats, error) {
	tctx, cancel := context.WithTimeout(ctx, db.selectTimout)
	defer cancel()

	stats, err := db.queries.Stats(tctx)
	if err != nil {
		return core.DBStats{}, fmt.Errorf("get_stats_err: %w", err)
	}

	ans := core.DBStats{
		WordsTotal:    int(stats.WordsTotal),
		WordsUnique:   int(stats.WordsUnique),
		ComicsFetched: int(stats.ComicsFetched),
	}

	return ans, nil
}

func (db *DB) IDs(ctx context.Context) ([]int, error) {
	tctx, cancel := context.WithTimeout(ctx, db.selectTimout)
	defer cancel()

	ids, err := db.queries.IDs(tctx)
	if err != nil {
		return nil, fmt.Errorf("get_ids_err: %w", err)
	}

	return ids, nil
}

func (db *DB) Drop(ctx context.Context) error {
	return db.queries.Drop(ctx)
}
