package http

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/transport/http/openapi"
	authusecase "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/usecase/auth"
)

type authContextKey string

const authenticatedUserKey authContextKey = "authenticated_user"

func NewAuthMiddleware(authService *authusecase.Service) openapi.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, protected := routeRoles(r)
			if !protected {
				next.ServeHTTP(w, r)
				return
			}

			token, ok := bearerToken(r.Header.Get("Authorization"))
			if !ok {
				writeAuthError(w, http.StatusUnauthorized, openapi.UNAUTHORIZED, "authorization token is required")
				return
			}

			user, err := authService.Authenticate(token)
			if err != nil {
				writeAuthError(w, http.StatusUnauthorized, openapi.UNAUTHORIZED, "invalid or expired token")
				return
			}

			next.ServeHTTP(w, r.WithContext(withAuthenticatedUser(r.Context(), user)))
		})
	}
}

func NewRoleMiddleware() openapi.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			allowedRoles, protected := routeRoles(r)
			if !protected {
				next.ServeHTTP(w, r)
				return
			}

			user, ok := AuthenticatedUserFromContext(r.Context())
			if !ok {
				writeAuthError(w, http.StatusUnauthorized, openapi.UNAUTHORIZED, "authorization token is required")
				return
			}

			if !hasRole(user.Role, allowedRoles) {
				writeAuthError(w, http.StatusForbidden, openapi.FORBIDDEN, "forbidden")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func AuthenticatedUserFromContext(ctx context.Context) (domain.User, bool) {
	user, ok := ctx.Value(authenticatedUserKey).(domain.User)
	return user, ok
}

func withAuthenticatedUser(ctx context.Context, user domain.User) context.Context {
	return context.WithValue(ctx, authenticatedUserKey, user)
}

func routeRoles(r *http.Request) ([]domain.Role, bool) {
	path := strings.Trim(r.URL.Path, "/")
	segments := strings.Split(path, "/")

	switch {
	case r.Method == http.MethodPost && path == "dummyLogin":
		return nil, false
	case r.Method == http.MethodPost && path == "login":
		return nil, false
	case r.Method == http.MethodPost && path == "register":
		return nil, false
	case r.Method == http.MethodGet && path == "rooms/list":
		return []domain.Role{domain.RoleAdmin, domain.RoleUser}, true
	case r.Method == http.MethodPost && path == "rooms/create":
		return []domain.Role{domain.RoleAdmin}, true
	case r.Method == http.MethodPost && len(segments) == 4 && segments[0] == "rooms" && segments[2] == "schedule" && segments[3] == "create":
		return []domain.Role{domain.RoleAdmin}, true
	case r.Method == http.MethodGet && len(segments) == 4 && segments[0] == "rooms" && segments[2] == "slots" && segments[3] == "list":
		return []domain.Role{domain.RoleAdmin, domain.RoleUser}, true
	case r.Method == http.MethodPost && path == "bookings/create":
		return []domain.Role{domain.RoleUser}, true
	case r.Method == http.MethodGet && path == "bookings/my":
		return []domain.Role{domain.RoleUser}, true
	case r.Method == http.MethodGet && path == "bookings/list":
		return []domain.Role{domain.RoleAdmin}, true
	case r.Method == http.MethodPost && len(segments) == 3 && segments[0] == "bookings" && segments[2] == "cancel":
		return []domain.Role{domain.RoleUser}, true
	default:
		return nil, false
	}
}

func bearerToken(value string) (string, bool) {
	const prefix = "Bearer "
	if !strings.HasPrefix(value, prefix) {
		return "", false
	}

	token := strings.TrimSpace(strings.TrimPrefix(value, prefix))
	if token == "" {
		return "", false
	}

	return token, true
}

func hasRole(actualRole domain.Role, allowedRoles []domain.Role) bool {
	for _, allowedRole := range allowedRoles {
		if actualRole == allowedRole {
			return true
		}
	}

	return false
}

func writeAuthError(w http.ResponseWriter, status int, code openapi.ErrorResponseErrorCode, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	var response openapi.ErrorResponse
	response.Error.Code = code
	response.Error.Message = message

	_ = json.NewEncoder(w).Encode(response)
}
