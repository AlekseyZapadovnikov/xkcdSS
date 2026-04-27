package rest

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type PostAuthRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func generateToken(secret string, ttl time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"sub": "superuser",
		"exp": time.Now().Add(ttl).Unix(),
		"iat": time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func (s *Server) handleLogin(rw http.ResponseWriter, r *http.Request) {
	var reqData PostAuthRequest
	if err := json.NewDecoder(r.Body).Decode(&reqData); err != nil {
		slog.Debug("Error decoding body POST LOGIN")
		rw.WriteHeader(http.StatusBadRequest)
		return
	}

	if reqData.Name == s.cfg.JWT.AdminUser && reqData.Password == s.cfg.JWT.AdminPassword {
		token, err := generateToken(s.cfg.JWT.TokenSecret, s.cfg.JWT.TokenTTL)
		if err != nil {
			rw.WriteHeader(http.StatusInternalServerError)
			return
		}
		rw.WriteHeader(http.StatusOK)
		defer func() {
			if _, err := rw.Write([]byte(token)); err != nil {
				slog.Warn("failed to write response body", "error", err)
			}
		}()
		return
	}
	rw.WriteHeader(http.StatusUnauthorized)
}
