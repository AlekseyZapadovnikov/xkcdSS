package rest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/mock"
	"yadro.com/course/api/core"
	"yadro.com/course/api/mocks"
)

// TestHandlePing_Success тестирует успешный ping
func TestHandlePing_Success(t *testing.T) {
	t.Parallel()
	expectedPings := map[string]string{
		"words":  "pong",
		"update": "pong",
	}
	mockUC := mocks.NewMockUserUseCase(t)
	mockUC.EXPECT().Ping(mock.Anything).Return(core.PingResult(expectedPings))
	server := createTestServer(t, mockUC)

	req := httptest.NewRequest("GET", "/api/ping", nil)
	w := httptest.NewRecorder()

	server.handlePing(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp pingResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Replies) != 2 {
		t.Errorf("expected 2 replies, got %d", len(resp.Replies))
	}
	if resp.Replies["words"] != "pong" {
		t.Errorf("expected words=pong, got %s", resp.Replies["words"])
	}
	if resp.Replies["update"] != "pong" {
		t.Errorf("expected update=pong, got %s", resp.Replies["update"])
	}
}

// TestHandlePing_EmptyReplies тестирует пустой ответ
func TestHandlePing_EmptyReplies(t *testing.T) {
	t.Parallel()
	mockUC := mocks.NewMockUserUseCase(t)
	mockUC.EXPECT().Ping(mock.Anything).Return(core.PingResult{})
	server := createTestServer(t, mockUC)

	req := httptest.NewRequest("GET", "/api/ping", nil)
	w := httptest.NewRecorder()

	server.handlePing(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp pingResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Replies) != 0 {
		t.Errorf("expected 0 replies, got %d", len(resp.Replies))
	}
}

// TestHandlePing_PartialReplies тестирует частичный ответ
func TestHandlePing_PartialReplies(t *testing.T) {
	t.Parallel()
	mockUC := mocks.NewMockUserUseCase(t)
	mockUC.EXPECT().Ping(mock.Anything).Return(core.PingResult{
		"words": "pong",
	})
	server := createTestServer(t, mockUC)

	req := httptest.NewRequest("GET", "/api/ping", nil)
	w := httptest.NewRecorder()

	server.handlePing(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp pingResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Replies) != 1 {
		t.Errorf("expected 1 reply, got %d", len(resp.Replies))
	}
	if resp.Replies["words"] != "pong" {
		t.Errorf("expected words=pong, got %s", resp.Replies["words"])
	}
}
