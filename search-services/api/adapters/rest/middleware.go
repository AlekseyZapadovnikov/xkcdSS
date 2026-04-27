package rest

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/VictoriaMetrics/metrics"
	"github.com/golang-jwt/jwt/v5"
)

type Middleware func(http.HandlerFunc) http.HandlerFunc

type ResponseWrap struct {
	http.ResponseWriter
	code int
}

func (w *ResponseWrap) WriteHeader(code int) {
	w.code = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *ResponseWrap) Write(b []byte) (int, error) {
	if w.code == 0 {
		w.code = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

var knownRoutes = map[string]string{
	"/api/ping":      "/api/ping",
	"/api/login":     "/api/login",
	"/api/search":    "/api/search",
	"/api/isearch":   "/api/isearch",
	"/api/words":     "/api/words",
	"/api/db/stats":  "/api/db/stats",
	"/api/db/status": "/api/db/status",
	"/api/db/update": "/api/db/update",
	"/api/db":        "/api/db",
	"/metrics":       "/metrics",
}

func sanitizeRoute(path string) string {
	if route, ok := knownRoutes[path]; ok {
		return route
	}
	return "unknown"
}

// MetricsMiddleware перехватывает HTTP запросы для сбора метрик
func MetricsMiddleware() Middleware {
	return func(f http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			rWrap := &ResponseWrap{
				ResponseWriter: w,
				code:           http.StatusOK,
			}

			defer func() {
				duration := time.Since(start).Seconds()

				metricName := fmt.Sprintf(`http_request_duration_seconds{status="%d", url="%s"}`,
					rWrap.code,
					sanitizeRoute(r.URL.Path),
				)

				metrics.GetOrCreateHistogram(metricName).Update(duration)
			}()

			f(rWrap, r)
		}
	}
}

func LoggingMiddleware() Middleware {
	return func(f http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			log := slog.Default().With(
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
			)

			r = r.WithContext(NewContextWithError(r.Context()))

			start := time.Now()
			defer func() {
				duration := time.Since(start)
				log = log.With("duration", duration)

				if rw, ok := w.(*ResponseWrap); ok {
					log = log.With("status", rw.code)
					if err := GetErrorFromContext(r.Context()); err != nil {
						log.Error(err.Error())
						return
					}
					log.Info("HTTP request completed")
				} else {
					log.Warn("LoggingMiddleware received not custom ResponseWriter")
				}
			}()

			f(w, r)
		}
	}
}

func (s *Server) TimeoutMiddleware(timeout time.Duration) Middleware {
	return func(f http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()
			f(w, r.WithContext(ctx))
		}
	}
}

func (s *Server) ConcurrencyMiddleware() Middleware {
	return func(f http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			select {
			case s.searchConcurrentLimit <- struct{}{}:
				defer func() { <-s.searchConcurrentLimit }()
				f(w, r)
			default:
				w.WriteHeader(http.StatusServiceUnavailable)
			}
		}
	}
}

func (s *Server) RateLimitMiddleware() Middleware {
	return func(f http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {

			err := s.searchRateLimiter.Wait(r.Context())
			if err != nil {
				w.WriteHeader(http.StatusGatewayTimeout)
				return
			}

			f(w, r)
		}
	}
}

func (s *Server) AuthMiddleware() Middleware {
	return func(f http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {

			header := r.Header.Get("Authorization")
			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || parts[0] != "Token" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}

			token, err := jwt.Parse(parts[1], func(token *jwt.Token) (interface{}, error) {
				return []byte(s.cfg.JWT.TokenSecret), nil
			})
			if err != nil || !token.Valid {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}

			f(w, r)
		}
	}
}

// Chain applies middlewares to http.HandlerFunc
func Chain(f http.HandlerFunc, middlewares ...Middleware) http.HandlerFunc {
	for _, m := range middlewares {
		f = m(f)
	}
	return f
}
