package index

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"time"

	"yadro.com/course/search/core"
)

// DB loads comics from DB for index rebuild.
type DB interface {
	AllComics(context.Context) ([]core.ComicWithWords, error)
	ComicsByIDList(context.Context, []int) ([]core.ComicWithWords, error)
}

// Index holds an inverted index: keyword -> []comicID.
type Index struct {
	mu     sync.RWMutex
	data   map[string][]int // keyword -> comic IDs
	comics map[int]string   // comicID -> URL
	log    *slog.Logger
	source DB
}

// New creates an empty index.
func New(log *slog.Logger, source DB) *Index {
	return &Index{
		data:   make(map[string][]int),
		comics: make(map[int]string),
		log:    log.With("adapter", "index"),
		source: source,
	}
}

// Search finds comics by normalized words.
// Returns up to limit results sorted by relevance in descending order.
func (idx *Index) Search(words []string, limit int) []core.ComicMatch {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	if len(words) == 0 {
		return nil
	}

	scores := make(map[int]int, 64)
	for _, word := range words {
		for _, comicID := range idx.data[word] {
			scores[comicID]++
		}
	}

	matches := make([]core.ComicMatch, 0, len(scores))
	for comicID, score := range scores {
		url, ok := idx.comics[comicID]
		if !ok {
			continue
		}
		matches = append(matches, core.ComicMatch{
			ID:      comicID,
			URL:     url,
			Matches: score,
		})
	}

	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Matches != matches[j].Matches {
			return matches[i].Matches > matches[j].Matches
		}
		return matches[i].ID < matches[j].ID
	})

	if limit > 0 && len(matches) > limit {
		matches = matches[:limit]
	}

	return matches
}

// Rebuild loads all comics from DB and rebuilds the index.
// Builds a new index in local variables, then atomically swaps.
func (idx *Index) Rebuild(ctx context.Context) error {
	comics, err := idx.source.AllComics(ctx)
	if err != nil {
		return fmt.Errorf("index rebuild: load comics: %w", err)
	}

	newData := make(map[string][]int, len(comics)*2)
	newComics := make(map[int]string, len(comics))

	for _, comic := range comics {
		newComics[comic.ID] = comic.URL
		for _, word := range comic.Words {
			newData[word] = append(newData[word], comic.ID)
		}
	}

	idx.mu.Lock()
	idx.data = newData
	idx.comics = newComics
	idx.mu.Unlock()

	idx.log.Info("index rebuilt", "comics_count", len(comics))
	return nil
}

func (idx *Index) UpdateWithIDs(ctx context.Context, ids []int) (int, error) {
	log := idx.log

	log.Debug("update index signal received", "len ids", len(ids))

	tCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	comics, err := idx.source.ComicsByIDList(tCtx, ids)
	if err != nil {
		return 0, fmt.Errorf("index rebuild: load comics: %w", err)
	}

	log.Debug("comics from db was successfully fetched")

	idx.mu.Lock()
	defer idx.mu.Unlock()

	for _, comic := range comics {
		if _, ok := idx.comics[comic.ID]; ok { // comics already in index
			continue
		}

		idx.comics[comic.ID] = comic.URL

		for _, word := range comic.Words {
			idx.data[word] = append(idx.data[word], comic.ID)
		}
	}

	log.Debug("index updated", "comics_count", len(idx.comics))
	return len(idx.comics), nil
}

func (idx *Index) Drop(_ context.Context) {
	nD := make(map[string][]int, len(idx.data))
	nC := make(map[int]string, len(idx.data))

	idx.mu.Lock()
	idx.data = nD
	idx.comics = nC
	idx.mu.Unlock()
}
