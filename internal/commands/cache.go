package commands

import (
	"time"

	"github.com/spf13/cobra"
	"github.com/offbeatengineer/gsuite-cli/internal/output"
)

var cacheCmd = &cobra.Command{
	Use:   "cache",
	Short: "Manage content cache",
	Long:  `Manage cached content from large responses (emails, documents, spreadsheets).`,
}

var cacheListCmd = &cobra.Command{
	Use:   "list",
	Short: "List cached files",
	Long:  `List all cached content files.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cm := output.NewCacheManager(profile)
		files, err := cm.ListCachedFiles()
		if err != nil {
			formatter.OutputError("CACHE_ERROR", err.Error())
			return nil
		}

		meta := &output.Meta{
			Count: len(files),
		}

		return formatter.Output(files, meta)
	},
}

// Clean flags
var cacheCleanOlder string

var cacheCleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Remove cached files",
	Long:  `Remove cached content files. Use --older to remove files older than a duration.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cm := output.NewCacheManager(profile)

		var removed int
		var err error

		if cacheCleanOlder != "" {
			duration, parseErr := time.ParseDuration(cacheCleanOlder)
			if parseErr != nil {
				formatter.OutputError("INVALID_ARGS", "invalid duration format: "+cacheCleanOlder+". Examples: 1h, 30m, 24h")
				return nil
			}
			removed, err = cm.Cleanup(duration)
		} else {
			removed, err = cm.CleanupAll()
		}

		if err != nil {
			formatter.OutputError("CACHE_ERROR", err.Error())
			return nil
		}

		result := map[string]interface{}{
			"removed": removed,
			"message": "Cache cleaned successfully",
		}

		return formatter.OutputData(result)
	},
}

func init() {
	// Clean command flags
	cacheCleanCmd.Flags().StringVar(&cacheCleanOlder, "older", "", "Remove files older than duration (e.g., 1h, 30m, 24h)")

	// Add subcommands
	cacheCmd.AddCommand(cacheListCmd)
	cacheCmd.AddCommand(cacheCleanCmd)
}
