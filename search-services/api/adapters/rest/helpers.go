package rest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"yadro.com/course/api/core"
)

const (
	errorContextKey  = "error"
	phraseQueryParam = "phrase"
	limitQueryParam  = "limit"
	maxPhraseSize    = 4096
	defaultLimit     = 10
)

var (
	errPhraseRequired  = errors.New("phrase is required")
	errPhraseIsTooLong = errors.New("phrase is too long")
	errInvalidLimit    = errors.New("invalid limit")
)

func NewContextWithError(ctx context.Context) context.Context {
	return context.WithValue(ctx, errorContextKey, new(error))
}

func SetErrorInContext(ctx context.Context, err error) {
	if p, ok := ctx.Value(errorContextKey).(*error); ok {
		*p = err
	}
}

func GetErrorFromContext(ctx context.Context) error {
	if p, ok := ctx.Value(errorContextKey).(*error); ok {
		return *p
	}
	return nil
}

type errorResponse struct {
	Error string `json:"error"`
}

func extractPhrase(r *http.Request) (string, error) {
	value := r.FormValue(phraseQueryParam)
	slog.Debug("extract phrase from query string", "valude", value)

	if value == "" {
		return "", errPhraseRequired
	}
	if len(value) > maxPhraseSize {
		return "", errPhraseIsTooLong
	}

	return value, nil
}

func extractLimit(r *http.Request) (int64, error) {
	limitStr := r.FormValue(limitQueryParam)
	if limitStr == "" {
		return defaultLimit, nil
	}

	limit, err := strconv.ParseInt(limitStr, 10, 64)
	if err != nil || limit <= 0 {
		return 0, errInvalidLimit
	}

	return limit, nil
}

func mapHTTPError(err error) (int, string) {
	switch {
	case errors.Is(err, core.ErrBadArguments):
		return http.StatusBadRequest, "bad arguments"
	case errors.Is(err, core.ErrAlreadyRunning):
		return http.StatusAccepted, "already running"
	case errors.Is(err, context.Canceled):
		return 499, "client canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return http.StatusGatewayTimeout, "client timeout"
	case errors.Is(err, core.ErrUpstreamCanceled):
		return http.StatusBadGateway, "upstream canceled"
	case errors.Is(err, core.ErrUpstreamTimeout):
		return http.StatusGatewayTimeout, "upstream timeout"
	default:
		return http.StatusInternalServerError, "internal error"
	}
}

func handleErr(ctx context.Context, w http.ResponseWriter, err error) {
	code, message := mapHTTPError(err)
	SetErrorInContext(ctx, err)
	writeError(ctx, w, code, message)
}

func writeError(ctx context.Context, w http.ResponseWriter, code int, message string) {
	writeJSON(ctx, w, code, errorResponse{Error: message})
}

func writeJSON(ctx context.Context, w http.ResponseWriter, code int, payload any) {
	body, err := json.Marshal(payload)
	if err != nil {
		SetErrorInContext(ctx, fmt.Errorf("marshal json response: %w", err))

		code = http.StatusInternalServerError
		body = []byte(`{"error":"internal server error"}`)
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)

	if _, err := w.Write(body); err != nil {
		SetErrorInContext(ctx, fmt.Errorf("write json response: %w", err))
	}
}
