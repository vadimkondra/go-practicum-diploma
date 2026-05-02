package api

import (
	"diploma/internal/config"
	"diploma/internal/storage"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type RegisterHandler struct {
	Repo      storage.UserRepository
	JWTSecret []byte
	CookieCfg config.CookieConfig
}

type RegisterRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func (h *RegisterHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RegisterRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields() // строгая валидация JSON

	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Login == "" || req.Password == "" {
		http.Error(w, "login and password are required", http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	userID, err := h.Repo.CreateUser(r.Context(), req.Login, string(hash))
	if err != nil {
		if errors.Is(err, storage.ErrLoginExists) {
			http.Error(w, "login already taken", http.StatusConflict)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":   userID.String(),
		"login": req.Login,
		"exp":   time.Now().Add(72 * time.Hour).Unix(),
		"iat":   time.Now().Unix(),
	})

	tokenString, err := token.SignedString(h.JWTSecret)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     h.CookieCfg.Name,
		Value:    tokenString,
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // true в production с HTTPS
		MaxAge:   int(72 * time.Hour.Seconds()),
	})

	w.Header().Set("Authorization", "Bearer "+tokenString)

	w.WriteHeader(http.StatusOK)
}
