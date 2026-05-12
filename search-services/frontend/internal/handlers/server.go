package handlers

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"yadro.com/course/frontend/internal/view"
)

// AuthCookieName задает имя cookie, в котором браузер хранит API-токен.
const AuthCookieName = "api_token"

type loginRequestContextKey struct{}

// Server отдает встроенный frontend и проксирует API-запросы в backend API.
type Server struct {
	apiBaseURL  *url.URL
	proxy       *httputil.ReverseProxy
	public      fs.FS
	admin       fs.FS
	xkcdBaseURL string
	xkcdClient  *http.Client
}

// NewServer создает Server со встроенными статическими файлами frontend.
func NewServer(apiBaseURL string) *Server {
	publicStatic, err := view.PublicStatic()
	if err != nil {
		panic(fmt.Sprintf("load embedded public static files: %v", err))
	}

	adminStatic, err := view.AdminStatic()
	if err != nil {
		panic(fmt.Sprintf("load embedded admin static files: %v", err))
	}

	parsedURL, err := url.Parse(apiBaseURL)
	if err != nil {
		panic(fmt.Sprintf("parse api base url: %v", err))
	}

	server := &Server{
		apiBaseURL:  parsedURL,
		public:      publicStatic,
		admin:       adminStatic,
		xkcdBaseURL: envString("XKCD_BASE_URL", "https://xkcd.com"),
		xkcdClient:  &http.Client{},
	}

	server.proxy = newAPIProxy(parsedURL)

	return server
}

// newAPIProxy создает reverse proxy, который передает auth cookie как API-токен.
func newAPIProxy(apiBaseURL *url.URL) *httputil.ReverseProxy {
	proxy := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(apiBaseURL)
			r.SetXForwarded()

			if token, ok := authToken(r.In); ok {
				r.Out.Header.Set("Authorization", "Token "+token)
			}
		},
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = time.Second * 30
	proxy.Transport = transport

	proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, _ error) {
		http.Error(w, "service is temporarily unavailable.", http.StatusBadGateway)
	}

	proxy.ModifyResponse = func(resp *http.Response) error {
		if isOriginalLoginRequest(resp.Request) && resp.StatusCode == http.StatusOK {
			body, err := readAndRestoreBody(resp)
			if err != nil {
				return err
			}

			token := strings.TrimSpace(string(body))

			resp.Header.Add("Set-Cookie", authCookie(token).String())
		}

		return nil
	}

	return proxy
}

// Routes возвращает HTTP-маршруты, которые обслуживает frontend server.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /assets/search.js", s.handleSearchScript)
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServerFS(s.public)))

	mux.Handle("GET /admin-assets/", http.StripPrefix("/admin-assets/", http.FileServerFS(s.admin)))

	mux.HandleFunc("GET /admin", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, s.admin, "index.html")
	})

	mux.HandleFunc("GET /admin/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, s.admin, "index.html")
	})

	mux.HandleFunc("POST /logout", s.handleLogout)

	mux.HandleFunc("GET /api/", s.handleAPI)
	mux.HandleFunc("POST /api/", s.handleAPI)
	mux.HandleFunc("DELETE /api/", s.handleAPI)

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, s.public, "index.html")
	})

	return mux
}

// handleLogout очищает auth cookie.
func (s *Server) handleLogout(w http.ResponseWriter, _ *http.Request) {
	clearAuthCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// handleAPI проксирует API-запросы и помечает login-запросы для обработки ответа.
func (s *Server) handleAPI(w http.ResponseWriter, r *http.Request) {
	ctx := context.WithValue(
		r.Context(),
		loginRequestContextKey{},
		isLoginRequest(r),
	)

	s.proxy.ServeHTTP(w, r.WithContext(ctx))
}

// isLoginRequest сообщает, является ли запрос API-запросом на login.
func isLoginRequest(r *http.Request) bool {
	return r.Method == http.MethodPost && r.URL.Path == "/api/login"
}

// isOriginalLoginRequest сообщает, относится ли proxied response к login-запросу.
func isOriginalLoginRequest(r *http.Request) bool {
	isLogin, _ := r.Context().Value(loginRequestContextKey{}).(bool)
	return isLogin
}

// authToken читает frontend auth token из cookie запроса.
func authToken(r *http.Request) (string, bool) {
	cookie, err := r.Cookie(AuthCookieName)
	if err != nil || cookie.Value == "" {
		return "", false
	}

	return cookie.Value, true
}

// readAndRestoreBody читает response body и восстанавливает его для повторного чтения.
func readAndRestoreBody(resp *http.Response) ([]byte, error) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	_ = resp.Body.Close()

	resp.Body = io.NopCloser(bytes.NewReader(body))
	resp.ContentLength = int64(len(body))

	return body, nil
}

// authCookie создает cookie для хранения API auth token в браузере.
func authCookie(token string) *http.Cookie {
	return &http.Cookie{
		Name:     AuthCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int((2 * time.Minute).Seconds()),
	}
}

// clearAuthCookie удаляет frontend auth cookie в браузере через истечение срока.
func clearAuthCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     AuthCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}
