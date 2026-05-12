package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/mock"
	"yadro.com/course/api/core"
	"yadro.com/course/api/mocks"
)

// TestHandleSearch_Success тестирует успешный поиск
func TestHandleSearch_Success(t *testing.T) {
	t.Parallel()
	mockUC := mocks.NewMockUserUseCase(t)
	server := createTestServer(t, mockUC)

	expectedResult := core.SearchResult{
		Comics: []core.ComicsSearchInfo{
			{Id: 1, Url: "https://xkcd.com/1/"},
			{Id: 2, Url: "https://xkcd.com/2/"},
		},
		Total: 2,
	}
	mockUC.EXPECT().Search(mock.Anything, int64(10), "test").Return(expectedResult, nil)

	req := httptest.NewRequest("GET", "/api/search?phrase=test&limit=10", nil)
	w := httptest.NewRecorder()

	server.handleSearch(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp searchResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Comics) != 2 {
		t.Errorf("expected 2 comics, got %d", len(resp.Comics))
	}
	if resp.Total != 2 {
		t.Errorf("expected total 2, got %d", resp.Total)
	}
}

// TestHandleSearch_MissingPhrase тестирует отсутствие обязательного параметра phrase
func TestHandleSearch_MissingPhrase(t *testing.T) {
	t.Parallel()
	server := createTestServer(t, nil)
	req := httptest.NewRequest("GET", "/api/search?limit=10", nil)
	w := httptest.NewRecorder()

	server.handleSearch(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// TestHandleSearch_InvalidLimit тестирует невалидный параметр limit
func TestHandleSearch_InvalidLimit(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		limit      string
		wantStatus int
	}{
		{"negative limit", "-1", http.StatusBadRequest},
		{"zero limit", "0", http.StatusBadRequest},
		{"non-numeric limit", "abc", http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server := createTestServer(t, nil)
			req := httptest.NewRequest("GET", "/api/search?phrase=test&limit="+tt.limit, nil)
			w := httptest.NewRecorder()

			server.handleSearch(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, w.Code)
			}
		})
	}
}

// TestHandleSearch_PhraseTooLong тестирует слишком длинную фразу
func TestHandleSearch_PhraseTooLong(t *testing.T) {
	t.Parallel()
	server := createTestServer(t, nil)
	// Создаём строку длиной 4097 символа (превышает maxPhraseSize=4096)
	longPhrase := "a"
	for i := 0; i < 4097; i++ {
		longPhrase += "a"
	}
	// Кодируем фразу для URL
	req := httptest.NewRequest("GET", "/api/search?phrase="+longPhrase, nil)
	w := httptest.NewRecorder()

	server.handleSearch(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// TestHandleSearch_UseCaseError тестирует ошибки из use case
func TestHandleSearch_UseCaseError(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{
			name:       "bad arguments",
			err:        core.ErrBadArguments,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "upstream timeout",
			err:        core.ErrUpstreamTimeout,
			wantStatus: http.StatusGatewayTimeout,
		},
		{
			name:       "context canceled",
			err:        context.Canceled,
			wantStatus: 499,
		},
		{
			name:       "internal error",
			err:        errors.New("some internal error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mockUC := mocks.NewMockUserUseCase(t)
			mockUC.EXPECT().Search(mock.Anything, int64(defaultLimit), "test").Return(core.SearchResult{}, tt.err)
			server := createTestServer(t, mockUC)

			req := httptest.NewRequest("GET", "/api/search?phrase=test", nil)
			w := httptest.NewRecorder()

			server.handleSearch(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, w.Code)
			}
		})
	}
}

// TestHandleISearch_Success тестирует успешный инвертированный поиск
func TestHandleISearch_Success(t *testing.T) {
	t.Parallel()
	mockUC := mocks.NewMockUserUseCase(t)
	server := createTestServer(t, mockUC)

	expectedResult := core.SearchResult{
		Comics: []core.ComicsSearchInfo{
			{Id: 42, Url: "https://xkcd.com/42/"},
		},
		Total: 1,
	}
	mockUC.EXPECT().ISearch(mock.Anything, int64(defaultLimit), "test").Return(expectedResult, nil)

	req := httptest.NewRequest("GET", "/api/isearch?phrase=test", nil)
	w := httptest.NewRecorder()

	server.handleISearch(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp searchResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Comics) != 1 {
		t.Errorf("expected 1 comic, got %d", len(resp.Comics))
	}
	if resp.Total != 1 {
		t.Errorf("expected total 1, got %d", resp.Total)
	}
}

// TestHandleISearch_DefaultLimit тестирует дефолтный лимит
func TestHandleISearch_DefaultLimit(t *testing.T) {
	t.Parallel()
	mockUC := mocks.NewMockUserUseCase(t)
	server := createTestServer(t, mockUC)

	var gotLimit int64
	mockUC.EXPECT().ISearch(mock.Anything, int64(defaultLimit), "test").RunAndReturn(func(ctx context.Context, limit int64, phrase string) (core.SearchResult, error) {
		gotLimit = limit
		return core.SearchResult{}, nil
	})

	req := httptest.NewRequest("GET", "/api/isearch?phrase=test", nil)
	w := httptest.NewRecorder()

	server.handleISearch(w, req)

	if gotLimit != defaultLimit {
		t.Errorf("expected default limit %d, got %d", defaultLimit, gotLimit)
	}
}
