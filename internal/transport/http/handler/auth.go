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
	writeNotImplemented(w)
}

func (h *APIHandler) PostRegister(w http.ResponseWriter, r *http.Request) {
	writeNotImplemented(w)
}
