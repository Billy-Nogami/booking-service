package http

import (
	"net/http"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/transport/http/handler"
	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/transport/http/openapi"
)

func NewRouter(apiHandler openapi.ServerInterface) http.Handler {
	mux := http.NewServeMux()

	healthHandler := handler.NewHealthHandler()

	mux.Handle("GET /", healthHandler)
	mux.Handle("GET /_info", healthHandler)

	return openapi.HandlerWithOptions(apiHandler, openapi.StdHTTPServerOptions{
		BaseRouter:       mux,
		ErrorHandlerFunc: handler.ErrorHandler,
	})
}
