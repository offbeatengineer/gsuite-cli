package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/pkg/browser"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	callbackPort = 8085
	callbackPath = "/callback"
)

// OAuthClient handles the OAuth 2.0 authentication flow
type OAuthClient struct {
	config     *oauth2.Config
	tokenStore *TokenStore
}

// NewOAuthClient creates a new OAuth client
func NewOAuthClient(clientID, clientSecret, profile string) *OAuthClient {
	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint:     google.Endpoint,
		RedirectURL:  fmt.Sprintf("http://localhost:%d%s", callbackPort, callbackPath),
		Scopes:       AllScopes(),
	}

	return &OAuthClient{
		config:     config,
		tokenStore: NewTokenStore(profile),
	}
}

// generateState creates a random state token for CSRF protection
func generateState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Login performs the OAuth login flow
func (oc *OAuthClient) Login(ctx context.Context) error {
	state, err := generateState()
	if err != nil {
		return fmt.Errorf("failed to generate state: %w", err)
	}

	// Channel to receive the authorization code
	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	// Start local HTTP server
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", callbackPort))
	if err != nil {
		return fmt.Errorf("failed to start callback server: %w", err)
	}

	server := &http.Server{
		ReadHeaderTimeout: 10 * time.Second,
	}

	http.HandleFunc(callbackPath, func(w http.ResponseWriter, r *http.Request) {
		// Verify state
		if r.URL.Query().Get("state") != state {
			errCh <- fmt.Errorf("invalid state parameter")
			http.Error(w, "Invalid state parameter", http.StatusBadRequest)
			return
		}

		// Check for error
		if errMsg := r.URL.Query().Get("error"); errMsg != "" {
			errCh <- fmt.Errorf("authorization error: %s", errMsg)
			http.Error(w, "Authorization failed", http.StatusBadRequest)
			return
		}

		// Get authorization code
		code := r.URL.Query().Get("code")
		if code == "" {
			errCh <- fmt.Errorf("no authorization code received")
			http.Error(w, "No authorization code", http.StatusBadRequest)
			return
		}

		// Success response
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>GSuite CLI</title></head>
<body style="font-family: sans-serif; text-align: center; padding: 50px;">
<h1>✓ Authentication Successful</h1>
<p>You can close this window and return to the terminal.</p>
</body>
</html>`)

		codeCh <- code
	})

	// Start server in goroutine
	go func() {
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("callback server error: %w", err)
		}
	}()

	// Generate authorization URL
	authURL := oc.config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)

	fmt.Println("Opening browser for authentication...")
	fmt.Printf("If the browser doesn't open, visit this URL:\n%s\n\n", authURL)

	// Open browser
	if err := browser.OpenURL(authURL); err != nil {
		fmt.Printf("Failed to open browser automatically: %v\n", err)
	}

	fmt.Println("Waiting for authorization...")

	// Wait for code or error
	var code string
	select {
	case code = <-codeCh:
		// Success
	case err := <-errCh:
		server.Shutdown(ctx)
		return err
	case <-ctx.Done():
		server.Shutdown(ctx)
		return ctx.Err()
	case <-time.After(5 * time.Minute):
		server.Shutdown(ctx)
		return fmt.Errorf("authorization timeout")
	}

	// Shutdown server
	server.Shutdown(ctx)

	// Exchange code for token
	token, err := oc.config.Exchange(ctx, code)
	if err != nil {
		return fmt.Errorf("failed to exchange code for token: %w", err)
	}

	// Store token
	if err := oc.tokenStore.SaveToken(token); err != nil {
		return fmt.Errorf("failed to save token: %w", err)
	}

	return nil
}

// Logout removes stored tokens
func (oc *OAuthClient) Logout() error {
	return oc.tokenStore.DeleteToken()
}

// GetToken retrieves and refreshes the stored token if needed
func (oc *OAuthClient) GetToken(ctx context.Context) (*oauth2.Token, error) {
	token, err := oc.tokenStore.LoadToken()
	if err != nil {
		return nil, err
	}
	if token == nil {
		return nil, nil
	}

	// Check if token needs refresh
	if token.Valid() {
		return token, nil
	}

	// Refresh the token
	tokenSource := oc.config.TokenSource(ctx, token)
	newToken, err := tokenSource.Token()
	if err != nil {
		return nil, fmt.Errorf("failed to refresh token: %w", err)
	}

	// Save refreshed token
	if err := oc.tokenStore.SaveToken(newToken); err != nil {
		return nil, fmt.Errorf("failed to save refreshed token: %w", err)
	}

	return newToken, nil
}

// GetHTTPClient returns an HTTP client with the OAuth token
func (oc *OAuthClient) GetHTTPClient(ctx context.Context) (*http.Client, error) {
	token, err := oc.GetToken(ctx)
	if err != nil {
		return nil, err
	}
	if token == nil {
		return nil, fmt.Errorf("not authenticated - run: gsuite auth login")
	}

	return oc.config.Client(ctx, token), nil
}

// IsAuthenticated checks if the user is authenticated
func (oc *OAuthClient) IsAuthenticated() bool {
	return oc.tokenStore.HasToken()
}

// GetConfig returns the OAuth config
func (oc *OAuthClient) GetConfig() *oauth2.Config {
	return oc.config
}
