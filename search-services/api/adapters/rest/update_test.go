package rest

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/mock"
	"yadro.com/course/api/core"
	"yadro.com/course/api/mocks"
)

// TestHandleUpdate_Success тестирует успешное обновление
func TestHandleUpdate_Success(t *testing.T) {
	t.Parallel()
	mockUC := mocks.NewMockUserUseCase(t)
	mockUC.EXPECT().Update(mock.Anything).Return(nil)
	server := createTestServer(t, mockUC)

	req := httptest.NewRequest("POST", "/api/db/update", nil)
	w := httptest.NewRecorder()

	server.handleUpdate(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

// TestHandleUpdate_AlreadyRunning тестирует ответ, когда обновление уже запущено
func TestHandleUpdate_AlreadyRunning(t *testing.T) {
	t.Parallel()
	mockUC := mocks.NewMockUserUseCase(t)
	mockUC.EXPECT().Update(mock.Anything).Return(core.ErrAlreadyRunning)
	server := createTestServer(t, mockUC)

	req := httptest.NewRequest("POST", "/api/db/update", nil)
	w := httptest.NewRecorder()

	server.handleUpdate(w, req)

	if w.Code != http.StatusAccepted {
		t.Errorf("expected status %d, got %d", http.StatusAccepted, w.Code)
	}
}

// TestHandleUpdate_Error тестирует обработку ошибок при обновлении
func TestHandleUpdate_Error(t *testing.T) {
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
			name:       "internal error",
			err:        core.ErrInternal,
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "generic error",
			err:        errors.New("update failed"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mockUC := mocks.NewMockUserUseCase(t)
			mockUC.EXPECT().Update(mock.Anything).Return(tt.err)
			server := createTestServer(t, mockUC)

			req := httptest.NewRequest("POST", "/api/db/update", nil)
			w := httptest.NewRecorder()

			server.handleUpdate(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, w.Code)
			}
		})
	}
}

// TestHandleUpdateStatus_Success тестирует успешное получение статуса
func TestHandleUpdateStatus_Success(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		status core.UpdateStatus
	}{
		{
			name:   "idle status",
			status: core.StatusIdle,
		},
		{
			name:   "running status",
			status: core.StatusRunning,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mockUC := mocks.NewMockUserUseCase(t)
			mockUC.EXPECT().UpdateStatus(mock.Anything).Return(tt.status, nil)
			server := createTestServer(t, mockUC)

			req := httptest.NewRequest("GET", "/api/db/status", nil)
			w := httptest.NewRecorder()

			server.handleUpdateStatus(w, req)

			if w.Code != http.StatusOK {
				t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
			}

			var resp map[string]core.UpdateStatus
			if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if resp["status"] != tt.status {
				t.Errorf("expected status %s, got %s", tt.status, resp["status"])
			}
		})
	}
}

// TestHandleUpdateStatus_Error тестирует обработку ошибок при получении статуса
func TestHandleUpdateStatus_Error(t *testing.T) {
	t.Parallel()
	mockUC := mocks.NewMockUserUseCase(t)
	mockUC.EXPECT().UpdateStatus(mock.Anything).Return(core.StatusIdle, errors.New("db error"))
	server := createTestServer(t, mockUC)

	req := httptest.NewRequest("GET", "/api/db/status", nil)
	w := httptest.NewRecorder()

	server.handleUpdateStatus(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

// TestHandleStats_Success тестирует успешное получение статистики
func TestHandleStats_Success(t *testing.T) {
	t.Parallel()
	expectedStats := core.UpdateStats{
		WordsTotal:    1000,
		WordsUnique:   500,
		ComicsTotal:   2500,
		ComicsFetched: 2400,
	}
	mockUC := mocks.NewMockUserUseCase(t)
	mockUC.EXPECT().UpdateStats(mock.Anything).Return(expectedStats, nil)
	server := createTestServer(t, mockUC)

	req := httptest.NewRequest("GET", "/api/db/stats", nil)
	w := httptest.NewRecorder()

	server.handleStats(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp updateStatsResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.WordsTotal != 1000 {
		t.Errorf("expected WordsTotal 1000, got %d", resp.WordsTotal)
	}
	if resp.WordsUnique != 500 {
		t.Errorf("expected WordsUnique 500, got %d", resp.WordsUnique)
	}
	if resp.ComicsTotal != 2500 {
		t.Errorf("expected ComicsTotal 2500, got %d", resp.ComicsTotal)
	}
	if resp.ComicsFetched != 2400 {
		t.Errorf("expected ComicsFetched 2400, got %d", resp.ComicsFetched)
	}
}

// TestHandleStats_Error тестирует обработку ошибок при получении статистики
func TestHandleStats_Error(t *testing.T) {
	t.Parallel()
	mockUC := mocks.NewMockUserUseCase(t)
	mockUC.EXPECT().UpdateStats(mock.Anything).Return(core.UpdateStats{}, errors.New("stats error"))
	server := createTestServer(t, mockUC)

	req := httptest.NewRequest("GET", "/api/db/stats", nil)
	w := httptest.NewRecorder()

	server.handleStats(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

// TestHandleDrop_Success тестирует успешное удаление данных
func TestHandleDrop_Success(t *testing.T) {
	t.Parallel()
	mockUC := mocks.NewMockUserUseCase(t)
	mockUC.EXPECT().Drop(mock.Anything).Return(nil)
	server := createTestServer(t, mockUC)

	req := httptest.NewRequest("DELETE", "/api/db", nil)
	w := httptest.NewRecorder()

	server.handleDrop(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

// TestHandleDrop_Error тестирует обработку ошибок при удалении
func TestHandleDrop_Error(t *testing.T) {
	t.Parallel()
	mockUC := mocks.NewMockUserUseCase(t)
	mockUC.EXPECT().Drop(mock.Anything).Return(errors.New("drop failed"))
	server := createTestServer(t, mockUC)

	req := httptest.NewRequest("DELETE", "/api/db", nil)
	w := httptest.NewRecorder()

	server.handleDrop(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}
