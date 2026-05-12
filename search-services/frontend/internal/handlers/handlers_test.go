package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

func newTestServer(t *testing.T, apiBaseURL string) *Server {
	t.Helper()

	return NewServer(apiBaseURL)
}

func TestRootServesStaticIndex(t *testing.T) {
	t.Parallel()

	server := newTestServer(t, "http://api")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	server.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, "xkcd Search") {
		t.Fatalf("body = %q", body)
	}
}

func TestRootDoesNotExposeAdminUI(t *testing.T) {
	t.Parallel()

	server := newTestServer(t, "http://api")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	server.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, hiddenText := range []string{"Admin", "Log in", "Drop index", "Drop DB", "Update index"} {
		if strings.Contains(body, hiddenText) {
			t.Fatalf("public page exposes %q in body %q", hiddenText, body)
		}
	}
}

func TestPublicStaticServesSearchAssets(t *testing.T) {
	t.Parallel()

	server := newTestServer(t, "http://api")
	server.xkcdBaseURL = newStaticXKCDServer(t).URL
	req := httptest.NewRequest(http.MethodGet, "/assets/search.js", nil)
	rec := httptest.NewRecorder()

	server.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, "recommendations") {
		t.Fatalf("body = %q", body)
	}
}

func TestPublicSearchAssetRefreshesRecommendationsOnEachGET(t *testing.T) {
	var latestCalls atomic.Int64
	var comicCalls atomic.Int64

	xkcd := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch r.URL.Path {
		case "/info.0.json":
			latestCalls.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"num":   1,
				"title": "latest",
				"img":   "https://imgs.xkcd.com/comics/latest.png",
			})
		case "/1/info.0.json":
			call := comicCalls.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"num":   1,
				"title": fmt.Sprintf("Dynamic recommendation %d", call),
				"img":   fmt.Sprintf("https://imgs.xkcd.com/comics/dynamic_%d.png", call),
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer xkcd.Close()

	server := newTestServer(t, "http://api")
	server.xkcdBaseURL = xkcd.URL
	body1 := getBody(t, server.Routes(), "/assets/search.js")
	body2 := getBody(t, server.Routes(), "/assets/search.js")

	if latestCalls.Load() != 2 {
		t.Fatalf("latest xkcd calls = %d", latestCalls.Load())
	}
	if !strings.Contains(body1, "dynamic_") {
		t.Fatalf("first search asset does not contain dynamic recommendation: %q", body1)
	}
	if !strings.Contains(body2, "dynamic_") {
		t.Fatalf("second search asset does not contain dynamic recommendation: %q", body2)
	}
	if body1 == body2 {
		t.Fatalf("search asset recommendations were not refreshed between GET requests")
	}
}

func TestPublicSearchAssetsDoNotExposeAdminAPI(t *testing.T) {
	t.Parallel()

	server := newTestServer(t, "http://api")
	server.xkcdBaseURL = newStaticXKCDServer(t).URL
	req := httptest.NewRequest(http.MethodGet, "/assets/search.js", nil)
	rec := httptest.NewRecorder()

	server.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, hiddenText := range []string{"/api/login", "/api/db", "/logout", "Drop index", "Drop DB"} {
		if strings.Contains(body, hiddenText) {
			t.Fatalf("public search asset exposes %q in body %q", hiddenText, body)
		}
	}
}

func TestPublicIndexDefaultsToISearch(t *testing.T) {
	t.Parallel()

	server := newTestServer(t, "http://api")
	body := getBody(t, server.Routes(), "/")

	if !strings.Contains(body, `<option value="isearch" selected>i-search</option>`) {
		t.Fatalf("public page does not select i-search by default: %q", body)
	}
	if strings.Contains(body, `<option value="search" selected>`) {
		t.Fatalf("public page selects search by default: %q", body)
	}
}

func TestAdminPageServesSeparateStaticIndex(t *testing.T) {
	t.Parallel()

	server := newTestServer(t, "http://api")
	req := httptest.NewRequest(http.MethodGet, "/admin", nil)
	rec := httptest.NewRecorder()

	server.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, expectedText := range []string{"Admin", "Log in", "Drop DB", "admin.js"} {
		if !strings.Contains(body, expectedText) {
			t.Fatalf("admin page does not contain %q in body %q", expectedText, body)
		}
	}
	if strings.Contains(body, "Drop index") {
		t.Fatalf("admin page still contains old drop label in body %q", body)
	}
}

func TestAdminStaticServesAssets(t *testing.T) {
	t.Parallel()

	server := newTestServer(t, "http://api")
	req := httptest.NewRequest(http.MethodGet, "/admin-assets/admin.js", nil)
	rec := httptest.NewRecorder()

	server.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, expectedText := range []string{"/api/login", "/api/db/status", "dropIndex"} {
		if !strings.Contains(body, expectedText) {
			t.Fatalf("admin asset does not contain %q in body %q", expectedText, body)
		}
	}
}

func TestStaticFilesAreServedFromEmbeddedFS(t *testing.T) {
	currentDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("get cwd: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(currentDir); err != nil {
			t.Fatalf("restore cwd: %v", err)
		}
	})
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	server := newTestServer(t, "http://api")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	server.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, "xkcd Search") {
		t.Fatalf("body = %q", body)
	}
}

func TestAPIProxyForwardsRequestAndResponse(t *testing.T) {
	t.Parallel()

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %q", r.Method)
		}
		if r.URL.Path != "/api/search" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		if phrase := r.URL.Query().Get("phrase"); phrase != "python" {
			t.Fatalf("phrase = %q", phrase)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte(`{"error":"api says no"}`))
	}))
	defer api.Close()

	server := newTestServer(t, api.URL)
	req := httptest.NewRequest(http.MethodGet, "/api/search?phrase=python", nil)
	rec := httptest.NewRecorder()

	server.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusTeapot {
		t.Fatalf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q", ct)
	}
	if body := rec.Body.String(); body != `{"error":"api says no"}` {
		t.Fatalf("body = %q", body)
	}
}

func TestAPIProxyAddsFriendlyUnauthorizedMessageForDBUpdate(t *testing.T) {
	t.Parallel()

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/db/update" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer api.Close()

	server := newTestServer(t, api.URL)
	req := httptest.NewRequest(http.MethodPost, "/api/db/update", nil)
	rec := httptest.NewRecorder()

	server.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", ct)
	}
	if body := rec.Body.String(); !strings.Contains(body, "Чтобы обновить БД, сначала авторизуйтесь.") {
		t.Fatalf("body = %q", body)
	}
}

func TestAPIProxyAddsFriendlyUnauthorizedMessageForDBDrop(t *testing.T) {
	t.Parallel()

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/db" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer api.Close()

	server := newTestServer(t, api.URL)
	req := httptest.NewRequest(http.MethodDelete, "/api/db", nil)
	rec := httptest.NewRecorder()

	server.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, "Чтобы сбросить БД, сначала авторизуйтесь.") {
		t.Fatalf("body = %q", body)
	}
}

func TestAPIProxyPreservesAPIUnauthorizedMessage(t *testing.T) {
	t.Parallel()

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"api auth message"}`))
	}))
	defer api.Close()

	server := newTestServer(t, api.URL)
	req := httptest.NewRequest(http.MethodPost, "/api/db/update", nil)
	rec := httptest.NewRecorder()

	server.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
	if body := rec.Body.String(); body != `{"error":"api auth message"}` {
		t.Fatalf("body = %q", body)
	}
}

func TestAPIProxyUsesCookieAsTokenHeader(t *testing.T) {
	t.Parallel()

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth := r.Header.Get("Authorization"); auth != "Token jwt-token" {
			t.Fatalf("Authorization = %q", auth)
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer api.Close()

	server := newTestServer(t, api.URL)
	req := httptest.NewRequest(http.MethodPost, "/api/db/update", nil)
	req.AddCookie(&http.Cookie{Name: AuthCookieName, Value: "jwt-token"})
	rec := httptest.NewRecorder()

	server.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestAPIProxyForwardsBrowserAuthorizationWithoutCookie(t *testing.T) {
	t.Parallel()

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth := r.Header.Get("Authorization"); auth != "Token injected" {
			t.Fatalf("Authorization = %q", auth)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer api.Close()

	server := newTestServer(t, api.URL)
	req := httptest.NewRequest(http.MethodGet, "/api/db/status", nil)
	req.Header.Set("Authorization", "Token injected")
	rec := httptest.NewRecorder()

	server.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestAPIProxyUsesAPIHost(t *testing.T) {
	t.Parallel()

	var apiHost string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiHost = r.Host
		w.WriteHeader(http.StatusOK)
	}))
	defer api.Close()

	server := newTestServer(t, api.URL)
	req := httptest.NewRequest(http.MethodGet, "/api/db/status", nil)
	req.Host = "frontend.local"
	rec := httptest.NewRecorder()

	server.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if apiHost != strings.TrimPrefix(api.URL, "http://") {
		t.Fatalf("Host = %q", apiHost)
	}
}

func TestLoginStoresTokenCookieAndKeepsAPIResponse(t *testing.T) {
	t.Parallel()

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if string(data) != `{"name":"admin","password":"password"}` {
			t.Fatalf("body = %q", data)
		}
		_, _ = w.Write([]byte("jwt-token"))
	}))
	defer api.Close()

	server := newTestServer(t, api.URL)
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"name":"admin","password":"password"}`))
	rec := httptest.NewRecorder()

	server.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if body := rec.Body.String(); body != "jwt-token" {
		t.Fatalf("body = %q", body)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies = %+v", cookies)
	}
	if cookies[0].Name != AuthCookieName || cookies[0].Value != "jwt-token" || !cookies[0].HttpOnly {
		t.Fatalf("cookie = %+v", cookies[0])
	}
}

func TestLogoutClearsTokenCookie(t *testing.T) {
	t.Parallel()

	server := newTestServer(t, "http://api")
	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	rec := httptest.NewRecorder()

	server.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d", rec.Code)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies = %+v", cookies)
	}
	if cookies[0].Name != AuthCookieName || cookies[0].Value != "" || cookies[0].MaxAge >= 0 {
		t.Fatalf("cookie = %+v", cookies[0])
	}
}

func getBody(t *testing.T, handler http.Handler, path string) string {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("%s status = %d", path, rec.Code)
	}

	return rec.Body.String()
}

func newStaticXKCDServer(t *testing.T) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch r.URL.Path {
		case "/info.0.json":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"num":   1,
				"title": "latest",
				"img":   "https://imgs.xkcd.com/comics/latest.png",
			})
		case "/1/info.0.json":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"num":   1,
				"title": "Static recommendation",
				"img":   "https://imgs.xkcd.com/comics/static.png",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	return server
}
