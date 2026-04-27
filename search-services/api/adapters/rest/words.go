package rest

import (
	"net/http"
)

type wordsResponse struct {
	Words []string `json:"words"`
	Total int      `json:"total"`
}

func (s *Server) handleWords(w http.ResponseWriter, r *http.Request) {
	phrase, err := extractPhrase(r)
	if err != nil {
		writeError(r.Context(), w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := s.useCase.Words(r.Context(), phrase)
	if err != nil {
		handleErr(r.Context(), w, err)
		return
	}

	writeJSON(r.Context(), w, http.StatusOK, wordsResponse{
		Words: result.Words,
		Total: result.Total,
	})
}
