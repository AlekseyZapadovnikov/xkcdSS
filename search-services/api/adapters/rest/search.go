package rest

import (
	"net/http"
)

type searchResponse struct {
	Comics []comicInfo `json:"comics"`
	Total  int         `json:"total"`
}

type comicInfo struct {
	ID  int    `json:"id"`
	URL string `json:"url"`
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	limit, err := extractLimit(r)
	if err != nil {
		writeError(r.Context(), w, http.StatusBadRequest, err.Error())
		return
	}

	phrase, err := extractPhrase(r)
	if err != nil {
		writeError(r.Context(), w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := s.useCase.Search(r.Context(), limit, phrase)
	if err != nil {
		handleErr(r.Context(), w, err)
		return
	}

	comics := make([]comicInfo, len(result.Comics))
	for i, c := range result.Comics {
		comics[i] = comicInfo{ID: c.Id, URL: c.Url}
	}

	writeJSON(r.Context(), w, http.StatusOK, searchResponse{
		Comics: comics,
		Total:  result.Total,
	})
}

func (s *Server) handleISearch(w http.ResponseWriter, r *http.Request) {
	limit, err := extractLimit(r)
	if err != nil {
		writeError(r.Context(), w, http.StatusBadRequest, err.Error())
		return
	}

	phrase, err := extractPhrase(r)
	if err != nil {
		writeError(r.Context(), w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := s.useCase.ISearch(r.Context(), limit, phrase)
	if err != nil {
		handleErr(r.Context(), w, err)
		return
	}

	comics := make([]comicInfo, len(result.Comics))
	for i, c := range result.Comics {
		comics[i] = comicInfo{ID: c.Id, URL: c.Url}
	}

	writeJSON(r.Context(), w, http.StatusOK, searchResponse{
		Comics: comics,
		Total:  result.Total,
	})
}
