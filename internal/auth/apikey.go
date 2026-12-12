package auth

import (
	"errors"
	"net/http"
	"strings"
)

// GetAPIKey extracts the key from an "Authorization: ApiKey THE_KEY" header.
func GetAPIKey(headers http.Header) (string, error) {
	authHeader := headers.Get("Authorization")
	if authHeader == "" {
		return "", errors.New("authorization header missing")
	}

	const prefix = "ApiKey "
	if !strings.HasPrefix(authHeader, prefix) {
		return "", errors.New("authorization header must start with 'ApiKey '")
	}

	key := strings.TrimSpace(strings.TrimPrefix(authHeader, prefix))
	if key == "" {
		return "", errors.New("api key is empty")
	}

	return key, nil
}