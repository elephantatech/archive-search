package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/elephantatech/archive-search/internal/auth"
)

type AuthHandler struct {
	authService *auth.Service
}

func NewAuthHandler(authService *auth.Service) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input auth.RegisterInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		errorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if input.Email == "" || input.Username == "" || input.Password == "" {
		errorResponse(w, http.StatusBadRequest, "email, username, and password are required")
		return
	}

	if len(input.Password) < 8 {
		errorResponse(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	}

	user, tokens, err := h.authService.Register(input)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrEmailTaken):
			errorResponse(w, http.StatusConflict, "email already in use")
		case errors.Is(err, auth.ErrUsernameTaken):
			errorResponse(w, http.StatusConflict, "username already in use")
		default:
			errorResponse(w, http.StatusInternalServerError, "failed to register")
		}
		return
	}

	jsonResponse(w, http.StatusCreated, map[string]any{
		"user":   user,
		"tokens": tokens,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input auth.LoginInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		errorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if input.Email == "" || input.Password == "" {
		errorResponse(w, http.StatusBadRequest, "email and password are required")
		return
	}

	user, tokens, err := h.authService.Login(input)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCreds) {
			errorResponse(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		errorResponse(w, http.StatusInternalServerError, "failed to login")
		return
	}

	jsonResponse(w, http.StatusOK, map[string]any{
		"user":   user,
		"tokens": tokens,
	})
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		errorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if body.RefreshToken == "" {
		errorResponse(w, http.StatusBadRequest, "refresh_token is required")
		return
	}

	tokens, err := h.authService.RefreshTokens(body.RefreshToken)
	if err != nil {
		errorResponse(w, http.StatusUnauthorized, "invalid or expired refresh token")
		return
	}

	jsonResponse(w, http.StatusOK, tokens)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		errorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	user, err := h.authService.GetUser(userID)
	if err != nil {
		errorResponse(w, http.StatusNotFound, "user not found")
		return
	}

	jsonResponse(w, http.StatusOK, user)
}
