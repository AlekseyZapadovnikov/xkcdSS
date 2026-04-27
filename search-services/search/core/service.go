package core

import (
	"context"
	"log/slog"
)

type Service struct {
	log   *slog.Logger
	db    DB
	words Words
	index IndexStorage
}

func NewService(log *slog.Logger, db DB, words Words, index IndexStorage) *Service {
	return &Service{
		log:   log,
		db:    db,
		words: words,
		index: index,
	}
}

func (s *Service) Search(ctx context.Context, limit int64, phrase string) (SearchResult, error) {
	words, err := s.words.Norm(ctx, phrase)
	if err != nil {
		s.log.Error("failed to normalize phrase", "error", err)
		return SearchResult{}, err
	}

	if len(words) == 0 {
		return SearchResult{}, nil
	}

	comics, err := s.db.Search(ctx, words, int(limit))
	if err != nil {
		s.log.Error("failed to search comics", "error", err)
		return SearchResult{}, err
	}

	return SearchResult{Comics: comics, Total: len(comics)}, nil
}

func (s *Service) ISearch(ctx context.Context, limit int64, phrase string) (SearchResult, error) {
	words, err := s.words.Norm(ctx, phrase)
	if err != nil {
		s.log.Error("failed to normalize phrase", "error", err)
		return SearchResult{}, err
	}

	if len(words) == 0 {
		return SearchResult{}, nil
	}

	matches := s.index.Search(words, int(limit))

	comics := make([]ComicsSearchInfo, len(matches))
	for i, m := range matches {
		comics[i] = ComicsSearchInfo{Id: m.ID, Url: m.URL}
	}

	return SearchResult{Comics: comics, Total: len(comics)}, nil
}
