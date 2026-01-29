package commands

import (
	"context"
	"time"

	"github.com/spf13/cobra"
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

func init() {
	authCmd.AddCommand(authLoginCmd)
	authCmd.AddCommand(authLogoutCmd)
	authCmd.AddCommand(authStatusCmd)
}
