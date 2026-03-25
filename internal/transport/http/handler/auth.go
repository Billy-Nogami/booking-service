package handler

import (
	"encoding/json"
	"net/http"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/transport/http/openapi"
	authusecase "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/usecase/auth"
)

func (h *APIHandler) PostDummyLogin(w http.ResponseWriter, r *http.Request) {
	var request openapi.PostDummyLoginJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, "invalid request body")
		return
	}

	token, err := h.authService.DummyLogin(r.Context(), authusecase.DummyLoginInput{
		Role: string(request.Role),
	})
	if err != nil {
		if authusecase.IsInvalidInput(err) {
			writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, "invalid request")
			return
		}

		writeInternalError(w)
		return
	}

	writeJSON(w, http.StatusOK, openapi.Token{Token: token})
}

func (h *APIHandler) PostLogin(w http.ResponseWriter, r *http.Request) {
	var request openapi.PostLoginJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, "invalid request body")
		return
	}

	token, err := h.authService.Login(r.Context(), authusecase.LoginInput{
		Email:    string(request.Email),
		Password: request.Password,
	})
	if err != nil {
		switch {
		case authusecase.IsInvalidInput(err):
			writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, "invalid request")
		case authusecase.IsUnauthorized(err):
			writeError(w, http.StatusUnauthorized, openapi.UNAUTHORIZED, "invalid credentials")
		default:
			writeInternalError(w)
		}
		return
	}

	writeJSON(w, http.StatusOK, openapi.Token{Token: token})
}

func (h *APIHandler) PostRegister(w http.ResponseWriter, r *http.Request) {
	var request openapi.PostRegisterJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, "invalid request body")
		return
	}

	user, err := h.authService.Register(r.Context(), authusecase.RegisterInput{
		Email:    string(request.Email),
		Password: request.Password,
		Role:     string(request.Role),
	})
	if err != nil {
		if authusecase.IsInvalidInput(err) {
			writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, "invalid request")
			return
		}

		writeInternalError(w)
		return
	}

	response := struct {
		User openapi.User `json:"user"`
	}{
		User: mapUser(user),
	}

	writeJSON(w, http.StatusCreated, response)
}
