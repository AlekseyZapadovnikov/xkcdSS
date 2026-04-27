package core

import "context"

type Searcher interface {
	Search(ctx context.Context, limit int64, phrase string) (SearchResult, error)
}

type DB interface {
	Search(ctx context.Context, words []string, limit int) ([]ComicsSearchInfo, error)
	AllComics(ctx context.Context) ([]ComicWithWords, error)
}

type Words interface {
	Norm(ctx context.Context, phrase string) ([]string, error)
}

// IndexStorage describes an in-memory index storage.
type IndexStorage interface {
	Search(words []string, limit int) []ComicMatch
	Rebuild(ctx context.Context) error
}
