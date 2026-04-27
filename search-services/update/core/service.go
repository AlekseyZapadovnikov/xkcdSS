package core

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
)

type Service struct {
	log         *slog.Logger
	db          DB
	xkcd        XKCD
	words       Words
	notifier    Notifier
	concurrency int
	inProgress  atomic.Bool
	lock        sync.Mutex
}

func NewService(
	log *slog.Logger, db DB, xkcd XKCD, words Words, not Notifier, concurrency int,
) (*Service, error) {
	if concurrency < 1 {
		return nil, fmt.Errorf("wrong concurrency specified: %d", concurrency)
	}
	return &Service{
		log:         log,
		db:          db,
		xkcd:        xkcd,
		words:       words,
		notifier:    not,
		concurrency: concurrency,
	}, nil
}

func (s *Service) Drop(ctx context.Context) error {
	if ok := s.lock.TryLock(); !ok {
		s.log.Error("service already runs update or drop")
		return ErrAlreadyRunning
	}
	defer s.lock.Unlock()

	s.inProgress.Store(true)
	if err := s.db.Drop(ctx); err != nil {
		return err
	}
	s.inProgress.Store(false)

	if err := s.notifier.Publish(ctx, "drop", nil); err != nil {
		s.log.Error("failed to publish drop event", "error", err)
	}

	return nil
}

type ServiceStatus string

const (
	StatusRunning ServiceStatus = "running"
	StatusIdle    ServiceStatus = "idle"
	missingXKCDID               = 404
)

func (s *Service) Status(ctx context.Context) (ServiceStatus, error) {
	if s.inProgress.Load() {
		return StatusRunning, nil
	}
	return StatusIdle, nil
}

func (s *Service) Stats(ctx context.Context) (ServiceStats, error) {
	lastID, err := s.xkcd.LastID(ctx)
	if err != nil {
		return ServiceStats{}, fmt.Errorf("failed to fetch last xkcf ID: %w", ErrXKCDNotAvailable)
	}
	dbStats, err := s.db.Stats(ctx)
	if err != nil {
		return ServiceStats{}, fmt.Errorf("failed to fetch db stats: %w", err)
	}

	comicsTotal := lastID
	if lastID >= missingXKCDID {
		comicsTotal--
	}

	ansStats := ServiceStats{
		DBStats:     dbStats,
		ComicsTotal: comicsTotal,
	}

	return ansStats, nil
}

func (s *Service) Update(ctx context.Context) error {
	log := s.log

	if ok := s.lock.TryLock(); !ok {
		s.log.Info("service already runs update or drop")
		return ErrAlreadyRunning
	}
	defer s.lock.Unlock()

	s.inProgress.Store(true)
	defer s.inProgress.Store(false)

	lastXKCDID, err := s.xkcd.LastID(ctx)
	if err != nil {
		return fmt.Errorf("xkcd error: %w", err)
	}

	log.Debug("fetch last xksd id", "id", lastXKCDID)

	existingIDs, err := s.db.IDs(ctx)
	if err != nil {
		return fmt.Errorf("db ids error: %w", err)
	}

	log.Debug("get existing ids from db", "len", len(existingIDs))

	existingSet := make(map[int]struct{}, len(existingIDs))
	for _, id := range existingIDs {
		existingSet[id] = struct{}{}
	}

	needSaveIDs := make(chan int, 1)
	needUpdateIndexIDs := make(chan int, 1)

	results := make(chan workerResult)

	go func() {
		if err := s.updateIndex(needUpdateIndexIDs); err != nil {
			s.log.Error("failed to update index", "err", err)
		}
	}()

	go func() {
		defer close(needSaveIDs)
		for i := 1; i <= lastXKCDID; i++ {
			if i == missingXKCDID { // special xkcd case id = 404
				continue
			}
			if _, exists := existingSet[i]; exists { // if comics already in DB, continue
				continue
			}
			select {
			case needSaveIDs <- i:
			case <-ctx.Done():
				return
			}
		}
	}()

	log.Debug("needSaveIDs channel created")

	wg := sync.WaitGroup{}
	for range s.concurrency {
		wg.Go(func() {
			s.updateWorker(ctx, needSaveIDs, results)
		})
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		id, err := result.id, result.err

		if err != nil {
			if errors.Is(err, ErrAlreadyExists) {
				continue
			}
			s.log.Error("update error", "id", id, "err", result)
		}

		needUpdateIndexIDs <- id
	}

	close(needUpdateIndexIDs) // не знаю как лучше его закрывать, тут или в defer, так как будто бы прям явно типо, закончили писать и тут же (рядом) закрыли

	return nil
}

type workerResult struct {
	id  int
	err error
}

func cutString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}

// updateWorker is a worker, who receive id from jobs, download comics with that id and update db
func (s *Service) updateWorker(ctx context.Context, jobs <-chan int, results chan<- workerResult) {
	for comicsID := range jobs {

		info, err := s.xkcd.Get(ctx, comicsID)

		if err != nil {
			results <- workerResult{id: comicsID, err: fmt.Errorf("fetch comics ID: %d error: %w", comicsID, err)}
			continue
		}

		phrase := cutString(info.Title+" "+info.Description+" "+info.Transcription, 4096)
		words, err := s.words.Norm(ctx, phrase)
		if err != nil {
			results <- workerResult{id: comicsID, err: fmt.Errorf("normalization ID: %d error: %w", comicsID, err)}
			continue
		}

		comics := Comics{
			ID:    comicsID,
			URL:   info.URL,
			Words: words,
		}

		if err := s.db.Add(ctx, comics); err != nil {
			results <- workerResult{id: comicsID, err: fmt.Errorf("db save ID: %d error: %w", comicsID, err)}
		}

		results <- workerResult{id: comicsID, err: nil} // nil error means, that comics was successfully processed
	}
}

func (s *Service) updateIndex(ids <-chan int) error {
	var idsList []int
	for id := range ids {
		idsList = append(idsList, id)
	}

	return s.notifier.Publish(context.Background(), "update", idsList)
}
