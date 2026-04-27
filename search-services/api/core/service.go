package core

import (
	"context"
)

const (
	statusOK          = "ok"
	statusUnavailable = "unavailable"
)

type Service struct {
	wordsPort  WordsPort
	updatePort UpdatePort
	searchPort SearchPort
}

func New(wordsPort WordsPort, updatePort UpdatePort, serachPort SearchPort) (*Service, error) {
	return &Service{
		wordsPort:  wordsPort,
		updatePort: updatePort,
		searchPort: serachPort,
	}, nil
}

func (s *Service) Ping(ctx context.Context) PingResult {
	result := make(PingResult)

	if err := s.wordsPort.Ping(ctx); err != nil {
		result["words"] = statusUnavailable
	} else {
		result["words"] = statusOK
	}

	if err := s.updatePort.Ping(ctx); err != nil {
		result["update"] = statusUnavailable
	} else {
		result["update"] = statusOK
	}

	if err := s.searchPort.Ping(ctx); err != nil {
		result["search"] = statusUnavailable
	} else {
		result["search"] = statusOK
	}

	return result
}

func (s *Service) Words(ctx context.Context, phrase string) (WordsResult, error) {
	words, err := s.wordsPort.Norm(ctx, phrase)
	if err != nil {
		return WordsResult{}, err
	}

	normalized := append([]string(nil), words...)

	return WordsResult{
		Words: normalized,
		Total: len(normalized),
	}, nil
}

func (s *Service) UpdateStatus(ctx context.Context) (UpdateStatus, error) {
	return s.updatePort.Status(ctx)
}

func (s *Service) UpdateStats(ctx context.Context) (UpdateStats, error) {
	return s.updatePort.Stats(ctx)
}

func (s *Service) Update(ctx context.Context) error {
	return s.updatePort.Update(ctx)
}

func (s *Service) Drop(ctx context.Context) error {
	return s.updatePort.Drop(ctx)
}

func (s *Service) Search(ctx context.Context, limit int64, query string) (SearchResult, error) {
	return s.searchPort.Search(ctx, limit, query)
}

func (s *Service) ISearch(ctx context.Context, limit int64, query string) (SearchResult, error) {
	return s.searchPort.ISearch(ctx, limit, query)
}
