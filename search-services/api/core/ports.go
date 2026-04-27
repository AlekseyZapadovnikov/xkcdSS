package core

import "context"

type Pinger interface {
	Ping(ctx context.Context) error
}
type WordsPort interface {
	Pinger
	Norm(ctx context.Context, phrase string) ([]string, error)
}

type UpdatePort interface {
	Pinger
	Status(ctx context.Context) (UpdateStatus, error)
	Stats(ctx context.Context) (UpdateStats, error)
	Update(ctx context.Context) error
	Drop(ctx context.Context) error
}

type SearchPort interface {
	Pinger
	Search(ctx context.Context, limit int64, query string) (SearchResult, error)
	ISearch(ctx context.Context, limit int64, query string) (SearchResult, error)
}
