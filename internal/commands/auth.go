package commands

import (
	"context"
	"time"

	"github.com/spf13/cobra"
	"github.com/offbeatengineer/gsuite-cli/internal/auth"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage authentication",
	Long:  `Manage OAuth authentication for Google Workspace services.`,
}

var authLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate with Google",
	Long:  `Start the OAuth flow to authenticate with Google Workspace.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := getOAuthClient()
		if err != nil {
			formatter.OutputError("CONFIG_ERROR", err.Error())
			return nil
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		if err := client.Login(ctx); err != nil {
			formatter.OutputError("AUTH_ERROR", err.Error())
			return nil
		}

		// Track the profile
		tracker := auth.NewProfileTracker()
		tracker.Add(profile)

		formatter.OutputMessage("Authentication successful")
		return nil
	},
}

var authLogoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove stored credentials",
	Long:  `Remove stored OAuth tokens from the keychain.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := getOAuthClient()
		if err != nil {
			formatter.OutputError("CONFIG_ERROR", err.Error())
			return nil
		}

		if err := client.Logout(); err != nil {
			formatter.OutputError("AUTH_ERROR", err.Error())
			return nil
		}

		// Remove profile from tracking
		tracker := auth.NewProfileTracker()
		tracker.Remove(profile)

		formatter.OutputMessage("Logged out successfully")
		return nil
	},
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show authentication status",
	Long:  `Show the current authentication status.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := getOAuthClient()
		if err != nil {
			formatter.OutputError("CONFIG_ERROR", err.Error())
			return nil
		}

		status := map[string]interface{}{
			"authenticated": client.IsAuthenticated(),
			"profile":       profile,
		}

		if client.IsAuthenticated() {
			ctx := context.Background()
			token, err := client.GetToken(ctx)
			if err == nil && token != nil {
				status["tokenExpiry"] = token.Expiry.Format(time.RFC3339)
				status["tokenValid"] = token.Valid()

				// Get user's email via Gmail API
				httpClient, err := client.GetHTTPClient(ctx)
				if err == nil {
					gmailService, err := gmail.NewService(ctx, option.WithHTTPClient(httpClient))
					if err == nil {
						profile, err := gmailService.Users.GetProfile("me").Context(ctx).Do()
						if err == nil {
							status["account"] = profile.EmailAddress
						}
					}
				}
			}
		}

		return formatter.OutputData(status)
	},
}

var authListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all profiles",
	Long:  `List all authenticated profiles.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		tracker := auth.NewProfileTracker()
		profiles, err := tracker.List()
		if err != nil {
			formatter.OutputError("ERROR", err.Error())
			return nil
		}

		type profileOutput struct {
			Profile       string `json:"profile"`
			Authenticated bool   `json:"authenticated"`
			Account       string `json:"account,omitempty"`
		}

		items := make([]profileOutput, 0, len(profiles))
		ctx := context.Background()

		for _, p := range profiles {
			item := profileOutput{
				Profile:       p,
				Authenticated: false,
			}

			// Check if token exists and get account email
			tokenStore := auth.NewTokenStore(p)
			if tokenStore.HasToken() {
				item.Authenticated = true

				// Try to get account email
				if cfg != nil && cfg.ClientID != "" && cfg.ClientSecret != "" {
					oauthClient := auth.NewOAuthClient(cfg.ClientID, cfg.ClientSecret, p)
					httpClient, err := oauthClient.GetHTTPClient(ctx)
					if err == nil {
						gmailService, err := gmail.NewService(ctx, option.WithHTTPClient(httpClient))
						if err == nil {
							gmailProfile, err := gmailService.Users.GetProfile("me").Context(ctx).Do()
							if err == nil {
								item.Account = gmailProfile.EmailAddress
							}
						}
					}
				}
			}

			items = append(items, item)
		}

		return formatter.OutputData(items)
	},
}

func init() {
	authCmd.AddCommand(authLoginCmd)
	authCmd.AddCommand(authLogoutCmd)
	authCmd.AddCommand(authStatusCmd)
	authCmd.AddCommand(authListCmd)
}
