package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/platform/password"
)

func TestServiceDummyLogin(t *testing.T) {
	t.Parallel()

	t.Run("invalid role", func(t *testing.T) {
		t.Parallel()

		service := NewService(&authUserRepositoryStub{}, &authTokenServiceStub{})

		_, err := service.DummyLogin(context.Background(), DummyLoginInput{Role: "manager"})
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("expected invalid input error, got %v", err)
		}
	})

	t.Run("creates fixed dummy user and returns token", func(t *testing.T) {
		t.Parallel()

		userRepo := &authUserRepositoryStub{
			createResult: domain.User{
				ID:    adminDummyUserID,
				Email: adminDummyEmail,
				Role:  domain.RoleAdmin,
			},
		}
		tokenService := &authTokenServiceStub{generateResult: "token-admin"}
		service := NewService(userRepo, tokenService)

		token, err := service.DummyLogin(context.Background(), DummyLoginInput{Role: "admin"})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if token != "token-admin" {
			t.Fatalf("expected token-admin, got %q", token)
		}
		if userRepo.createdUser.ID != adminDummyUserID || userRepo.createdUser.Email != adminDummyEmail || userRepo.createdUser.Role != domain.RoleAdmin {
			t.Fatalf("unexpected created user: %#v", userRepo.createdUser)
		}
	})

	t.Run("uses existing user", func(t *testing.T) {
		t.Parallel()

		existingUser := domain.User{
			ID:    userDummyUserID,
			Email: userDummyEmail,
			Role:  domain.RoleUser,
		}
		userRepo := &authUserRepositoryStub{
			getResult: existingUser,
			found:     true,
		}
		tokenService := &authTokenServiceStub{generateResult: "token-user"}
		service := NewService(userRepo, tokenService)

		token, err := service.DummyLogin(context.Background(), DummyLoginInput{Role: "user"})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if token != "token-user" {
			t.Fatalf("expected token-user, got %q", token)
		}
		if userRepo.createCalls != 0 {
			t.Fatalf("expected no create calls, got %d", userRepo.createCalls)
		}
		if tokenService.generatedUser.ID != existingUser.ID {
			t.Fatalf("expected token generated for existing user, got %#v", tokenService.generatedUser)
		}
	})
}

func TestServiceRegister(t *testing.T) {
	t.Parallel()

	t.Run("invalid input", func(t *testing.T) {
		t.Parallel()

		service := NewService(&authUserRepositoryStub{}, &authTokenServiceStub{})

		_, err := service.Register(context.Background(), RegisterInput{
			Email:    " ",
			Password: "secret",
			Role:     "user",
		})
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("expected invalid input error, got %v", err)
		}
	})

	t.Run("user already exists", func(t *testing.T) {
		t.Parallel()

		service := NewService(&authUserRepositoryStub{
			found: true,
			getResult: domain.User{
				ID:    "user-1",
				Email: "user@example.com",
				Role:  domain.RoleUser,
			},
		}, &authTokenServiceStub{})

		_, err := service.Register(context.Background(), RegisterInput{
			Email:    "user@example.com",
			Password: "secret",
			Role:     "user",
		})
		if !errors.Is(err, domain.ErrUserExists) {
			t.Fatalf("expected user exists error, got %v", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		userRepo := &authUserRepositoryStub{
			createResult: domain.User{
				ID:    "user-1",
				Email: "user@example.com",
				Role:  domain.RoleUser,
			},
		}
		service := NewService(userRepo, &authTokenServiceStub{})

		user, err := service.Register(context.Background(), RegisterInput{
			Email:    " user@example.com ",
			Password: "secret",
			Role:     "user",
		})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if user.ID != "user-1" {
			t.Fatalf("expected user-1, got %q", user.ID)
		}
		if userRepo.createdUser.Email != "user@example.com" {
			t.Fatalf("expected trimmed email, got %q", userRepo.createdUser.Email)
		}
		if userRepo.createdUser.PasswordHash == "" {
			t.Fatal("expected password hash to be set")
		}
	})
}

func TestServiceLogin(t *testing.T) {
	t.Parallel()

	t.Run("invalid input", func(t *testing.T) {
		t.Parallel()

		service := NewService(&authUserRepositoryStub{}, &authTokenServiceStub{})

		_, err := service.Login(context.Background(), LoginInput{})
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("expected invalid input error, got %v", err)
		}
	})

	t.Run("invalid credentials", func(t *testing.T) {
		t.Parallel()

		service := NewService(&authUserRepositoryStub{}, &authTokenServiceStub{})

		_, err := service.Login(context.Background(), LoginInput{
			Email:    "user@example.com",
			Password: "secret",
		})
		if !errors.Is(err, domain.ErrUnauthorized) {
			t.Fatalf("expected unauthorized error, got %v", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		registeredUser := domain.User{
			ID:           "user-1",
			Email:        "user@example.com",
			Role:         domain.RoleUser,
			PasswordHash: mustHashPassword(t, "secret"),
		}
		tokenService := &authTokenServiceStub{generateResult: "login-token"}
		service := NewService(&authUserRepositoryStub{
			found:     true,
			getResult: registeredUser,
		}, tokenService)

		token, err := service.Login(context.Background(), LoginInput{
			Email:    " user@example.com ",
			Password: "secret",
		})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if token != "login-token" {
			t.Fatalf("expected login-token, got %q", token)
		}
		if tokenService.generatedUser.ID != "user-1" {
			t.Fatalf("expected token for user-1, got %#v", tokenService.generatedUser)
		}
	})
}

func TestServiceAuthenticate(t *testing.T) {
	t.Parallel()

	t.Run("invalid token", func(t *testing.T) {
		t.Parallel()

		service := NewService(
			&authUserRepositoryStub{},
			&authTokenServiceStub{parseErr: domain.ErrUnauthorized},
		)

		_, err := service.Authenticate("bad-token")
		if !errors.Is(err, domain.ErrUnauthorized) {
			t.Fatalf("expected unauthorized error, got %v", err)
		}
	})

	t.Run("invalid role in token claims", func(t *testing.T) {
		t.Parallel()

		service := NewService(
			&authUserRepositoryStub{},
			&authTokenServiceStub{
				parseResult: domain.User{
					ID:   "user-1",
					Role: domain.Role("manager"),
				},
			},
		)

		_, err := service.Authenticate("token")
		if !errors.Is(err, domain.ErrUnauthorized) {
			t.Fatalf("expected unauthorized error, got %v", err)
		}
	})

	t.Run("success trims token", func(t *testing.T) {
		t.Parallel()

		tokenService := &authTokenServiceStub{
			parseResult: domain.User{
				ID:    "user-1",
				Email: "user@example.com",
				Role:  domain.RoleUser,
			},
		}
		service := NewService(&authUserRepositoryStub{}, tokenService)

		user, err := service.Authenticate(" token ")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if user.ID != "user-1" {
			t.Fatalf("expected user-1, got %q", user.ID)
		}
		if tokenService.parsedToken != "token" {
			t.Fatalf("expected trimmed token, got %q", tokenService.parsedToken)
		}
	})
}

type authUserRepositoryStub struct {
	getResult    domain.User
	found        bool
	getErr       error
	createResult domain.User
	createErr    error
	createdUser  domain.User
	createCalls  int
}

func (s *authUserRepositoryStub) Create(_ context.Context, user domain.User) (domain.User, error) {
	s.createCalls++
	s.createdUser = user
	if s.createErr != nil {
		return domain.User{}, s.createErr
	}
	if s.createResult.ID == "" {
		return user, nil
	}
	return s.createResult, nil
}

func (s *authUserRepositoryStub) GetByEmail(context.Context, string) (domain.User, bool, error) {
	return s.getResult, s.found, s.getErr
}

type authTokenServiceStub struct {
	generateResult string
	generateErr    error
	parseResult    domain.User
	parseErr       error
	generatedUser  domain.User
	parsedToken    string
}

func (s *authTokenServiceStub) Generate(user domain.User) (string, error) {
	s.generatedUser = user
	if s.generateErr != nil {
		return "", s.generateErr
	}
	return s.generateResult, nil
}

func (s *authTokenServiceStub) Parse(token string) (domain.User, error) {
	s.parsedToken = token
	if s.parseErr != nil {
		return domain.User{}, s.parseErr
	}
	return s.parseResult, nil
}

func mustHashPassword(t *testing.T, value string) string {
	t.Helper()

	hash, err := password.Hash(value)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	return hash
}
