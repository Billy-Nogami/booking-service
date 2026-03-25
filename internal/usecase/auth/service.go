package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/platform/password"
	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/repository"
)

const (
	adminDummyUserID = "00000000-0000-0000-0000-000000000001"
	userDummyUserID  = "00000000-0000-0000-0000-000000000002"
	adminDummyEmail  = "dummy-admin@example.com"
	userDummyEmail   = "dummy-user@example.com"
)

type TokenService interface {
	Generate(user domain.User) (string, error)
	Parse(token string) (domain.User, error)
}

type Service struct {
	userRepository repository.UserRepository
	tokenService   TokenService
}

type DummyLoginInput struct {
	Role string
}

type RegisterInput struct {
	Email    string
	Password string
	Role     string
}

type LoginInput struct {
	Email    string
	Password string
}

func NewService(userRepository repository.UserRepository, tokenService TokenService) *Service {
	return &Service{
		userRepository: userRepository,
		tokenService:   tokenService,
	}
}

func (s *Service) DummyLogin(ctx context.Context, input DummyLoginInput) (string, error) {
	role, err := validateRole(input.Role)
	if err != nil {
		return "", err
	}

	user, err := s.getOrCreateDummyUser(ctx, role)
	if err != nil {
		return "", err
	}

	return s.tokenService.Generate(user)
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (domain.User, error) {
	email := strings.TrimSpace(input.Email)
	passwordValue := strings.TrimSpace(input.Password)
	if email == "" || passwordValue == "" {
		return domain.User{}, domain.ErrInvalidInput
	}

	role, err := validateRole(input.Role)
	if err != nil {
		return domain.User{}, err
	}

	_, found, err := s.userRepository.GetByEmail(ctx, email)
	if err != nil {
		return domain.User{}, err
	}
	if found {
		return domain.User{}, domain.ErrUserExists
	}

	passwordHash, err := password.Hash(passwordValue)
	if err != nil {
		return domain.User{}, err
	}

	return s.userRepository.Create(ctx, domain.User{
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
	})
}

func (s *Service) Login(ctx context.Context, input LoginInput) (string, error) {
	email := strings.TrimSpace(input.Email)
	passwordValue := strings.TrimSpace(input.Password)
	if email == "" || passwordValue == "" {
		return "", domain.ErrInvalidInput
	}

	user, found, err := s.userRepository.GetByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	if !found || user.PasswordHash == "" {
		return "", domain.ErrUnauthorized
	}

	matches, err := password.Compare(passwordValue, user.PasswordHash)
	if err != nil || !matches {
		return "", domain.ErrUnauthorized
	}

	return s.tokenService.Generate(user)
}

func (s *Service) Authenticate(token string) (domain.User, error) {
	user, err := s.tokenService.Parse(strings.TrimSpace(token))
	if err != nil {
		return domain.User{}, domain.ErrUnauthorized
	}

	if _, err := validateRole(string(user.Role)); err != nil {
		return domain.User{}, domain.ErrUnauthorized
	}

	return user, nil
}

func IsInvalidInput(err error) bool {
	return errors.Is(err, domain.ErrInvalidInput) || errors.Is(err, domain.ErrUserExists)
}

func IsUnauthorized(err error) bool {
	return errors.Is(err, domain.ErrUnauthorized)
}

func (s *Service) getOrCreateDummyUser(ctx context.Context, role domain.Role) (domain.User, error) {
	userID, email := dummyIdentity(role)

	user, found, err := s.userRepository.GetByEmail(ctx, email)
	if err != nil {
		return domain.User{}, err
	}
	if found {
		return user, nil
	}

	return s.userRepository.Create(ctx, domain.User{
		ID:    userID,
		Email: email,
		Role:  role,
	})
}

func validateRole(role string) (domain.Role, error) {
	normalizedRole := domain.Role(strings.TrimSpace(role))
	switch normalizedRole {
	case domain.RoleAdmin, domain.RoleUser:
		return normalizedRole, nil
	default:
		return "", domain.ErrInvalidInput
	}
}

func dummyIdentity(role domain.Role) (string, string) {
	if role == domain.RoleAdmin {
		return adminDummyUserID, adminDummyEmail
	}

	return userDummyUserID, userDummyEmail
}
