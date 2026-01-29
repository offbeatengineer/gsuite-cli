package auth

import (
	"encoding/json"
	"fmt"

	"github.com/zalando/go-keyring"
	"golang.org/x/oauth2"
)

const (
	serviceName = "gsuite-cli"
)

// TokenStore handles secure storage of OAuth tokens using the OS keychain
type TokenStore struct {
	profile string
}

// NewTokenStore creates a new token store for the given profile
func NewTokenStore(profile string) *TokenStore {
	return &TokenStore{profile: profile}
}

func (ts *TokenStore) keyName() string {
	return fmt.Sprintf("token-%s", ts.profile)
}

// SaveToken stores the OAuth token in the keychain
func (ts *TokenStore) SaveToken(token *oauth2.Token) error {
	data, err := json.Marshal(token)
	if err != nil {
		return fmt.Errorf("failed to marshal token: %w", err)
	}

	err = keyring.Set(serviceName, ts.keyName(), string(data))
	if err != nil {
		return fmt.Errorf("failed to save token to keyring: %w", err)
	}

	return nil
}

// LoadToken retrieves the OAuth token from the keychain
func (ts *TokenStore) LoadToken() (*oauth2.Token, error) {
	data, err := keyring.Get(serviceName, ts.keyName())
	if err != nil {
		if err == keyring.ErrNotFound {
			return nil, nil // No token stored
		}
		return nil, fmt.Errorf("failed to load token from keyring: %w", err)
	}

	var token oauth2.Token
	if err := json.Unmarshal([]byte(data), &token); err != nil {
		return nil, fmt.Errorf("failed to unmarshal token: %w", err)
	}

	return &token, nil
}

// DeleteToken removes the OAuth token from the keychain
func (ts *TokenStore) DeleteToken() error {
	err := keyring.Delete(serviceName, ts.keyName())
	if err != nil && err != keyring.ErrNotFound {
		return fmt.Errorf("failed to delete token from keyring: %w", err)
	}
	return nil
}

// HasToken checks if a token exists in the keychain
func (ts *TokenStore) HasToken() bool {
	_, err := keyring.Get(serviceName, ts.keyName())
	return err == nil
}
