package rest

import (
	"testing"

	"yadro.com/course/api/config"
	"yadro.com/course/api/mocks"
)

// createTestServer создаёт тестовый Server с минимальной конфигурацией
func createTestServer(t testing.TB, uc UserUseCase) *Server {
	t.Helper()

	cfg := config.HTTPServerConfig{
		Address:               ":0",
		SearchConcurrentLimit: 100,
		SearchRate:            10,
		Timeout:               1000,
		UpdateTimeout:         1000,
	}

	if uc == nil {
		uc = mocks.NewMockUserUseCase(t)
	}

	server, _ := NewServer(uc, cfg)
	return server
}
