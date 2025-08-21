package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type SignInRequest struct {
	Password string `json:"password"`
}

type SignInResponse struct {
	Token string `json:"token,omitempty"`
	Error string `json:"error,omitempty"`
}

func SignInHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJson(w, http.StatusMethodNotAllowed, SignInResponse{Error: "Method not allowed"})
		return
	}

	var req SignInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJson(w, http.StatusBadRequest, SignInResponse{Error: "Invalid request"})
		return
	}

	envPassword := os.Getenv("TODO_PASSWORD")
	if envPassword == "" {
		writeJson(w, http.StatusInternalServerError, SignInResponse{Error: "Server configuration error"})
		return
	}

	if req.Password != envPassword {
		writeJson(w, http.StatusUnauthorized, SignInResponse{Error: "Неверный пароль"})
		return
	}

	// Создаем SHA256 хэш пароля
	hash := sha256.Sum256([]byte(envPassword))
	hashHex := hex.EncodeToString(hash[:])

	// Создаем JWT токен с хэшем и временем жизни 8 часов
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"hash": hashHex,
		"exp":  time.Now().Add(8 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString([]byte(envPassword))
	if err != nil {
		writeJson(w, http.StatusInternalServerError, SignInResponse{Error: "Failed to generate token"})
		return
	}

	// Устанавливаем токен в cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    tokenString,
		Path:     "/",
		HttpOnly: true,
		Expires:  time.Now().Add(8 * time.Hour),
	})

	writeJson(w, http.StatusOK, SignInResponse{Token: tokenString})
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		envPassword := os.Getenv("TODO_PASSWORD")
		if envPassword == "" {
			next(w, r)
			return
		}

		cookie, err := r.Cookie("token")
		if err != nil {
			writeJson(w, http.StatusUnauthorized, SignInResponse{Error: "Authentication required"})
			return
		}

		token, err := jwt.Parse(cookie.Value, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return []byte(envPassword), nil
		})

		if err != nil || !token.Valid {
			writeJson(w, http.StatusUnauthorized, SignInResponse{Error: "Invalid token"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			writeJson(w, http.StatusUnauthorized, SignInResponse{Error: "Invalid token claims"})
			return
		}

		expectedHash := sha256.Sum256([]byte(envPassword))
		if claims["hash"] != hex.EncodeToString(expectedHash[:]) {
			writeJson(w, http.StatusUnauthorized, SignInResponse{Error: "Invalid token"})
			return
		}

		next(w, r)
	}
}
