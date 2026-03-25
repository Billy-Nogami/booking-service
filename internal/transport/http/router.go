package http

import (
	"net/http"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/transport/http/handler"
	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/transport/http/openapi"
	authusecase "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/usecase/auth"
)

func NewRouter(apiHandler openapi.ServerInterface, authService *authusecase.Service) http.Handler {
	mux := http.NewServeMux()

	healthHandler := handler.NewHealthHandler()

	mux.Handle("GET /", healthHandler)
	mux.Handle("GET /_info", healthHandler)

	handler := openapi.HandlerWithOptions(apiHandler, openapi.StdHTTPServerOptions{
		BaseRouter:       mux,
		ErrorHandlerFunc: handler.ErrorHandler,
		Middlewares: []openapi.MiddlewareFunc{
			NewRoleMiddleware(),
			NewAuthMiddleware(authService),
		},
	})

	return NewRequestLoggingMiddleware(handler)
}
