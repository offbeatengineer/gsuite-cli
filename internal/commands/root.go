package commands

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/offbeatengineer/gsuite-cli/internal/auth"
	"github.com/offbeatengineer/gsuite-cli/internal/config"
	"github.com/offbeatengineer/gsuite-cli/internal/output"
)

var (
	// Global flags
	profile      string
	outputFormat string

	// Shared instances
	cfg       *config.Config
	formatter *output.Formatter
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "gsuite",
	Short: "CLI for Google Workspace services",
	Long:  `A CLI tool for interacting with Google Workspace services including Gmail, Drive, Docs, Sheets, Slides, and Calendar.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Load configuration
		var err error
		cfg, err = config.LoadConfig()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		// Initialize ref store with profile (scoped per profile)
		output.InitGlobalRefStore(profile)

		// Initialize formatter
		formatter = output.NewFormatter()
		formatter.SetFormat(outputFormat)

		return nil
	},
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute adds all child commands to the root command and sets flags appropriately
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringVarP(&profile, "profile", "p", "default", "Profile name")
	rootCmd.PersistentFlags().StringVarP(&outputFormat, "output", "o", "toon", "Output format (toon, json)")

	// Add subcommands
	rootCmd.AddCommand(authCmd)
	rootCmd.AddCommand(gmailCmd)
	rootCmd.AddCommand(driveCmd)
	rootCmd.AddCommand(docsCmd)
	rootCmd.AddCommand(sheetsCmd)
	rootCmd.AddCommand(slidesCmd)
	rootCmd.AddCommand(calendarCmd)
	rootCmd.AddCommand(cacheCmd)
}

// getOAuthClient returns an OAuth client with the current configuration
func getOAuthClient() (*auth.OAuthClient, error) {
	if cfg.ClientID == "" || cfg.ClientSecret == "" {
		return nil, fmt.Errorf("missing OAuth credentials - set GSUITE_CLIENT_ID and GSUITE_CLIENT_SECRET environment variables")
	}
	return auth.NewOAuthClient(cfg.ClientID, cfg.ClientSecret, profile), nil
}

// requireAuth returns an authenticated OAuth client or errors if not authenticated
func requireAuth(ctx context.Context) (*auth.OAuthClient, error) {
	client, err := getOAuthClient()
	if err != nil {
		return nil, err
	}

	if !client.IsAuthenticated() {
		// Check if other profiles are available
		tracker := auth.NewProfileTracker()
		profiles, _ := tracker.List()
		if len(profiles) > 0 {
			return nil, fmt.Errorf("profile '%s' not authenticated. Available: %v", profile, profiles)
		}
		return nil, fmt.Errorf("not authenticated - run: gsuite auth login")
	}

	return client, nil
}
