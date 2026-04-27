package rest

import (
	"errors"
	"net/http"

	"yadro.com/course/api/core"
)

type updateStatsResponse struct {
	WordsTotal    int64 `json:"words_total"`
	WordsUnique   int64 `json:"words_unique"`
	ComicsTotal   int64 `json:"comics_total"`
	ComicsFetched int64 `json:"comics_fetched"`
}

func (s *Server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	if err := s.useCase.Update(r.Context()); err != nil {
		if errors.Is(err, core.ErrAlreadyRunning) {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		handleErr(r.Context(), w, err)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	result, err := s.useCase.UpdateStatus(r.Context())
	if err != nil {
		handleErr(r.Context(), w, err)
		return
	}

	writeJSON(r.Context(), w, http.StatusOK, map[string]core.UpdateStatus{"status": result})
}

func (s *Server) handleDrop(w http.ResponseWriter, r *http.Request) {
	if err := s.useCase.Drop(r.Context()); err != nil {
		handleErr(r.Context(), w, err)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.useCase.UpdateStats(r.Context())
	if err != nil {
		handleErr(r.Context(), w, err)
		return
	}

	writeJSON(r.Context(), w, http.StatusOK, updateStatsResponse{
		WordsTotal:    stats.WordsTotal,
		WordsUnique:   stats.WordsUnique,
		ComicsTotal:   stats.ComicsTotal,
		ComicsFetched: stats.ComicsFetched,
	})
}
