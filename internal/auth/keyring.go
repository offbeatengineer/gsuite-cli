package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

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

// ProfileTracker manages the list of known profiles
type ProfileTracker struct {
	mu       sync.RWMutex
	filePath string
}

type profileData struct {
	Profiles []string `json:"profiles"`
}

// NewProfileTracker creates a new profile tracker
func NewProfileTracker() *ProfileTracker {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}
	return &ProfileTracker{
		filePath: filepath.Join(homeDir, ".gsuite-cli", "profiles.json"),
	}
}

// load reads profiles from disk
func (pt *ProfileTracker) load() ([]string, error) {
	data, err := os.ReadFile(pt.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}

	var stored profileData
	if err := json.Unmarshal(data, &stored); err != nil {
		return []string{}, nil // Invalid JSON, start fresh
	}

	return stored.Profiles, nil
}

// save writes profiles to disk
func (pt *ProfileTracker) save(profiles []string) error {
	dir := filepath.Dir(pt.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	stored := profileData{Profiles: profiles}
	data, err := json.MarshalIndent(stored, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(pt.filePath, data, 0644)
}

// Add adds a profile to the tracked list
func (pt *ProfileTracker) Add(profile string) error {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	profiles, err := pt.load()
	if err != nil {
		return err
	}

	// Check if already exists
	for _, p := range profiles {
		if p == profile {
			return nil // Already tracked
		}
	}

	profiles = append(profiles, profile)
	sort.Strings(profiles)
	return pt.save(profiles)
}

// Remove removes a profile from the tracked list
func (pt *ProfileTracker) Remove(profile string) error {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	profiles, err := pt.load()
	if err != nil {
		return err
	}

	// Filter out the profile
	filtered := make([]string, 0, len(profiles))
	for _, p := range profiles {
		if p != profile {
			filtered = append(filtered, p)
		}
	}

	return pt.save(filtered)
}

// List returns all tracked profiles
func (pt *ProfileTracker) List() ([]string, error) {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	return pt.load()
}
