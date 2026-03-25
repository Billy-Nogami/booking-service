package password

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	algorithmName = "sha256"
	iterations    = 100000
	saltSize      = 16
)

func Hash(value string) (string, error) {
	if strings.TrimSpace(value) == "" {
		return "", errors.New("password is empty")
	}

	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}

	derived := deriveKey([]byte(value), salt, iterations)

	return fmt.Sprintf(
		"%s$%d$%s$%s",
		algorithmName,
		iterations,
		hex.EncodeToString(salt),
		hex.EncodeToString(derived),
	), nil
}

func Compare(value, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 {
		return false, errors.New("invalid password hash format")
	}

	if parts[0] != algorithmName {
		return false, errors.New("unsupported password hash algorithm")
	}

	parsedIterations, err := strconv.Atoi(parts[1])
	if err != nil || parsedIterations <= 0 {
		return false, errors.New("invalid password hash iterations")
	}

	salt, err := hex.DecodeString(parts[2])
	if err != nil {
		return false, errors.New("invalid password hash salt")
	}

	expectedHash, err := hex.DecodeString(parts[3])
	if err != nil {
		return false, errors.New("invalid password hash digest")
	}

	actualHash := deriveKey([]byte(value), salt, parsedIterations)
	return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1, nil
}

func deriveKey(password, salt []byte, rounds int) []byte {
	hash := sha256.Sum256(append(salt, password...))
	result := hash[:]

	for i := 1; i < rounds; i++ {
		roundInput := make([]byte, 0, len(result)+len(salt))
		roundInput = append(roundInput, result...)
		roundInput = append(roundInput, salt...)
		derived := sha256.Sum256(roundInput)
		result = derived[:]
	}

	out := make([]byte, len(result))
	copy(out, result)
	return out
}
