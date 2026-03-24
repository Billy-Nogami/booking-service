package authctx

import (
	"context"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
)

type contextKey string

const authenticatedUserKey contextKey = "authenticated_user"

func WithAuthenticatedUser(ctx context.Context, user domain.User) context.Context {
	return context.WithValue(ctx, authenticatedUserKey, user)
}

func AuthenticatedUserFromContext(ctx context.Context) (domain.User, bool) {
	user, ok := ctx.Value(authenticatedUserKey).(domain.User)
	return user, ok
}
