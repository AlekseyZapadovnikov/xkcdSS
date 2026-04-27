package rest

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/VictoriaMetrics/metrics"
	"golang.org/x/time/rate"
	"yadro.com/course/api/config"
	"yadro.com/course/api/core"
)

type Pinger interface {
	Ping(ctx context.Context) core.PingResult
}

type WordsUseCase interface {
	Words(ctx context.Context, phrase string) (core.WordsResult, error)
}

type UpdateUseCase interface {
	UpdateStatus(ctx context.Context) (core.UpdateStatus, error)
	UpdateStats(ctx context.Context) (core.UpdateStats, error)
	Update(ctx context.Context) error
	Drop(ctx context.Context) error
}

type SearchUseCase interface {
	Search(ctx context.Context, limit int64, phrase string) (core.SearchResult, error)
	ISearch(ctx context.Context, limit int64, phrase string) (core.SearchResult, error)
}

type UserUseCase interface {
	Pinger
	WordsUseCase
	UpdateUseCase
	SearchUseCase
}
type Server struct {
	httpServer *http.Server
	useCase    UserUseCase
	cfg        config.HTTPServerConfig

	searchConcurrentLimit chan struct{}
	searchRateLimiter     *rate.Limiter
}

func NewServer(useCase UserUseCase, cfg config.HTTPServerConfig) (*Server, error) {

	searchSem := make(chan struct{}, cfg.SearchConcurrentLimit)
	searchLimiter := rate.NewLimiter(rate.Limit(cfg.SearchRate), 15*cfg.SearchRate/100)

	s := &Server{useCase: useCase,
		cfg:                   cfg,
		searchConcurrentLimit: searchSem,
		searchRateLimiter:     searchLimiter,
	}

	handler := s.routes()
	s.httpServer = &http.Server{
		Addr:              cfg.Address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return s, nil
}

func (s *Server) Start() error {
	slog.Info("http server starting", "address", s.httpServer.Addr)

	if err := s.httpServer.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve http server: %w", err)
	}

	slog.Info("http server stopped", "address", s.httpServer.Addr)
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {

	slog.Info("http server shutdown started", "address", s.httpServer.Addr)

	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("shutdown http server: %w", err)
	}

	slog.Info("http server shutdown completed", "address", s.httpServer.Addr)
	return nil
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	t := s.cfg.Timeout
	ut := s.cfg.UpdateTimeout

	mux.HandleFunc("GET /api/ping", Chain(s.handlePing, s.TimeoutMiddleware(t)))
	mux.HandleFunc("GET /api/words", Chain(s.handleWords, s.TimeoutMiddleware(t)))
	mux.HandleFunc("GET /api/search", Chain(s.handleSearch, s.TimeoutMiddleware(t), s.ConcurrencyMiddleware()))
	mux.HandleFunc("GET /api/isearch", Chain(s.handleISearch, s.TimeoutMiddleware(t), s.RateLimitMiddleware()))
	mux.HandleFunc("POST /api/login", Chain(s.handleLogin, s.TimeoutMiddleware(t)))
	mux.HandleFunc("GET /api/db/status", Chain(s.handleUpdateStatus, s.TimeoutMiddleware(t)))
	mux.HandleFunc("GET /api/db/stats", Chain(s.handleStats, s.TimeoutMiddleware(t)))
	mux.HandleFunc("POST /api/db/update", Chain(s.handleUpdate, s.TimeoutMiddleware(ut), s.AuthMiddleware()))
	mux.HandleFunc("DELETE /api/db", Chain(s.handleDrop, s.TimeoutMiddleware(t), s.AuthMiddleware()))
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		metrics.WritePrometheus(w, true)
	})
	return Chain(mux.ServeHTTP, LoggingMiddleware(), MetricsMiddleware())
}

type pingResponse struct {
	Replies map[string]string `json:"replies"`
}

func (s *Server) handlePing(w http.ResponseWriter, r *http.Request) {
	result := s.useCase.Ping(r.Context())

	writeJSON(r.Context(), w, http.StatusOK, pingResponse{
		Replies: result,
	})
}
