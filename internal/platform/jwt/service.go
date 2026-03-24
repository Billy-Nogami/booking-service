package jwt

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
)

var encoding = base64.RawURLEncoding

type Service struct {
	secret []byte
	ttl    time.Duration
}

type header struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

type claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Exp    int64  `json:"exp"`
	Iat    int64  `json:"iat"`
}

func NewService(secret string, ttl time.Duration) *Service {
	return &Service{
		secret: []byte(secret),
		ttl:    ttl,
	}
}

func (s *Service) Generate(user domain.User) (string, error) {
	headerPart, err := encodeTokenPart(header{
		Alg: "HS256",
		Typ: "JWT",
	})
	if err != nil {
		return "", fmt.Errorf("encode jwt header: %w", err)
	}

	now := time.Now().UTC()
	payloadPart, err := encodeTokenPart(claims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   string(user.Role),
		Exp:    now.Add(s.ttl).Unix(),
		Iat:    now.Unix(),
	})
	if err != nil {
		return "", fmt.Errorf("encode jwt claims: %w", err)
	}

	unsignedToken := headerPart + "." + payloadPart
	signature, err := s.sign(unsignedToken)
	if err != nil {
		return "", err
	}

	return unsignedToken + "." + signature, nil
}

func (s *Service) Parse(token string) (domain.User, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return domain.User{}, domain.ErrUnauthorized
	}

	unsignedToken := parts[0] + "." + parts[1]
	expectedSignature, err := s.sign(unsignedToken)
	if err != nil {
		return domain.User{}, err
	}

	if subtle.ConstantTimeCompare([]byte(parts[2]), []byte(expectedSignature)) != 1 {
		return domain.User{}, domain.ErrUnauthorized
	}

	var tokenHeader header
	if err := decodeTokenPart(parts[0], &tokenHeader); err != nil {
		return domain.User{}, domain.ErrUnauthorized
	}

	if tokenHeader.Alg != "HS256" || tokenHeader.Typ != "JWT" {
		return domain.User{}, domain.ErrUnauthorized
	}

	var tokenClaims claims
	if err := decodeTokenPart(parts[1], &tokenClaims); err != nil {
		return domain.User{}, domain.ErrUnauthorized
	}

	if tokenClaims.UserID == "" || tokenClaims.Role == "" {
		return domain.User{}, domain.ErrUnauthorized
	}

	if time.Now().UTC().Unix() >= tokenClaims.Exp {
		return domain.User{}, domain.ErrUnauthorized
	}

	return domain.User{
		ID:    tokenClaims.UserID,
		Email: tokenClaims.Email,
		Role:  domain.Role(tokenClaims.Role),
	}, nil
}

func encodeTokenPart(value any) (string, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err
	}

	return encoding.EncodeToString(raw), nil
}

func decodeTokenPart(part string, target any) error {
	raw, err := encoding.DecodeString(part)
	if err != nil {
		return err
	}

	return json.Unmarshal(raw, target)
}

func (s *Service) sign(payload string) (string, error) {
	if len(s.secret) == 0 {
		return "", errors.New("jwt secret is empty")
	}

	mac := hmac.New(sha256.New, s.secret)
	if _, err := mac.Write([]byte(payload)); err != nil {
		return "", fmt.Errorf("sign jwt payload: %w", err)
	}

	return encoding.EncodeToString(mac.Sum(nil)), nil
}
