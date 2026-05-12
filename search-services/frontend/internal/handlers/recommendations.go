package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"math/rand"
	"net/http"
	"os"
	"strings"
)

const (
	recommendationsPlaceholder = "__RECOMMENDATIONS__"
	recommendationCount        = 3
	missingXKCDID              = 404
)

type recommendation struct {
	ID    int    `json:"id"`
	URL   string `json:"url"`
	Title string `json:"title,omitempty"`
}

type xkcdInfo struct {
	ID        int    `json:"num"`
	URL       string `json:"img"`
	Title     string `json:"title"`
	SafeTitle string `json:"safe_title"`
}

func (s *Server) handleSearchScript(w http.ResponseWriter, r *http.Request) {
	script, err := fs.ReadFile(s.public, "search.js")
	if err != nil {
		http.Error(w, "search asset is unavailable", http.StatusInternalServerError)
		return
	}

	recommendations, err := json.Marshal(s.randomRecommendations(r.Context()))
	if err != nil {
		http.Error(w, "recommendations are unavailable", http.StatusInternalServerError)
		return
	}

	body := bytes.Replace(script, []byte(recommendationsPlaceholder), recommendations, 1)

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	_, _ = w.Write(body)
}

func (s *Server) randomRecommendations(ctx context.Context) []recommendation {
	latest, err := s.fetchXKCDInfo(ctx, "")
	if err != nil || latest.ID < 1 {
		return fallbackRecommendations()
	}

	targetCount := recommendationCount
	validComics := latest.ID
	if latest.ID >= missingXKCDID {
		validComics--
	}
	if validComics < targetCount {
		targetCount = validComics
	}

	seen := make(map[int]struct{}, targetCount)
	recommendations := make([]recommendation, 0, targetCount)
	for attempts := 0; len(recommendations) < targetCount && attempts < targetCount*10; attempts++ {
		id := rand.Intn(latest.ID) + 1
		if id == missingXKCDID {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}

		comic, err := s.fetchXKCDInfo(ctx, fmt.Sprintf("%d", id))
		if err != nil {
			continue
		}

		seen[id] = struct{}{}
		recommendations = append(recommendations, recommendation{
			ID:    comic.ID,
			URL:   comic.URL,
			Title: comic.displayTitle(),
		})
	}

	if len(recommendations) == 0 {
		return fallbackRecommendations()
	}

	return recommendations
}

func (s *Server) fetchXKCDInfo(ctx context.Context, id string) (xkcdInfo, error) {
	endpoint := strings.TrimRight(s.xkcdBaseURL, "/")
	endpoint += "/" + id + "/info.0.json"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return xkcdInfo{}, fmt.Errorf("faile to fetch comics id %s: %w", id, err)
	}

	resp, err := s.xkcdClient.Do(req)
	if err != nil {
		return xkcdInfo{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, resp.Body)
		return xkcdInfo{}, fmt.Errorf("xkcd status %d", resp.StatusCode)
	}

	var info xkcdInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return xkcdInfo{}, err
	}

	return info, nil
}

func (info xkcdInfo) displayTitle() string {
	if info.SafeTitle != "" {
		return info.SafeTitle
	}
	return info.Title
}

func fallbackRecommendations() []recommendation {
	return []recommendation{
		{ID: 353, URL: "https://imgs.xkcd.com/comics/python.png", Title: "Python"},
		{ID: 327, URL: "https://imgs.xkcd.com/comics/exploits_of_a_mom.png", Title: "Exploits of a Mom"},
		{ID: 927, URL: "https://imgs.xkcd.com/comics/standards.png", Title: "Standards"},
	}
}

func envString(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
