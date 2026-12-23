package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"redditclone/internal/auth"
)

type authService interface {
	Register(username, password string) (string, error)
	Login(username, password string) (string, error)
}

type AuthHandler struct {
	service authService
}

func NewAuthHandler(svc authService) *AuthHandler {
	return &AuthHandler{
		service: svc,
	}
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var form *credentials
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&form); err != nil || form == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}
	tokenString, err := h.service.Register(form.Username, form.Password)
	if err != nil {
		var valErr *auth.ValidationError
		if errors.As(err, &valErr) {
			writeValidationError(w, valErr.Param, valErr.Message)
			return
		}
		log.Printf("register: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "internal server error"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"token": tokenString})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var form *credentials
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&form); err != nil || form == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	tokenString, err := h.service.Login(form.Username, form.Password)
	if err != nil {
		var valErr *auth.ValidationError
		if errors.As(err, &valErr) {
			writeValidationError(w, valErr.Param, valErr.Message)
			return
		}

		if errors.Is(err, auth.ErrInvalidCredentials) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "bad credentials"})
			return
		}

		log.Printf("login: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "internal server error"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"token": tokenString})
}

func writeValidationError(w http.ResponseWriter, param, message string) {
	writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
		"errors": []map[string]string{{"param": param, "msg": message, "location": "body"}},
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("encode response: %v", err)
	}
}
