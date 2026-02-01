package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/offbeatengineer/gsuite-cli/internal/output"
	"github.com/offbeatengineer/gsuite-cli/internal/services/drive"
	"github.com/offbeatengineer/gsuite-cli/internal/services/sheets"
)

var sheetsCmd = &cobra.Command{
	Use:   "sheets",
	Short: "Google Sheets operations",
	Long:  `Manage Google Sheets spreadsheets.`,
}

// List flags
var sheetsListLimit int64

var sheetsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List spreadsheets",
	Long:  `List Google Sheets spreadsheets.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()
		oauthClient, err := requireAuth(ctx)
		if err != nil {
			formatter.OutputError("AUTH_REQUIRED", err.Error())
			return nil
		}

		httpClient, err := oauthClient.GetHTTPClient(ctx)
		if err != nil {
			formatter.OutputError("AUTH_ERROR", err.Error())
			return nil
		}

		client, err := sheets.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Clear refs for new listing
		formatter.ClearRefs()

		spreadsheets, nextPageToken, err := client.ListSpreadsheets(ctx, sheetsListLimit)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Build output with refs
		type sheetOutput struct {
			Ref          string `json:"ref"`
			ID           string `json:"id"`
			Name         string `json:"name"`
			ModifiedTime string `json:"modifiedTime,omitempty"`
			WebViewLink  string `json:"webViewLink,omitempty"`
		}

		items := make([]sheetOutput, len(spreadsheets))
		for i, s := range spreadsheets {
			ref := formatter.AddRef(output.RefTypeSpreadsheet, s.ID)
			items[i] = sheetOutput{
				Ref:          ref,
				ID:           s.ID,
				Name:         s.Name,
				ModifiedTime: s.ModifiedTime,
				WebViewLink:  s.WebViewLink,
			}
		}

		meta := &output.Meta{
			Count:   len(items),
			HasMore: nextPageToken != "",
		}

		return formatter.Output(items, meta)
	},
}

// Get flags
var sheetsGetSheet string

var sheetsGetCmd = &cobra.Command{
	Use:   "get <ref>",
	Short: "Get spreadsheet info",
	Long:  `Get information about a spreadsheet including sheet names.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()
		oauthClient, err := requireAuth(ctx)
		if err != nil {
			formatter.OutputError("AUTH_REQUIRED", err.Error())
			return nil
		}

		httpClient, err := oauthClient.GetHTTPClient(ctx)
		if err != nil {
			formatter.OutputError("AUTH_ERROR", err.Error())
			return nil
		}

		client, err := sheets.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		spreadsheetID := output.ResolveRef(args[0])

		spreadsheet, err := client.GetSpreadsheet(ctx, spreadsheetID)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		return formatter.OutputData(spreadsheet)
	},
}

// Read flags
var (
	sheetsReadRange string
	sheetsReadSheet string
)

var sheetsReadCmd = &cobra.Command{
	Use:   "read <ref>",
	Short: "Read data from spreadsheet",
	Long:  `Read data from a specified range in a spreadsheet.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()
		oauthClient, err := requireAuth(ctx)
		if err != nil {
			formatter.OutputError("AUTH_REQUIRED", err.Error())
			return nil
		}

		httpClient, err := oauthClient.GetHTTPClient(ctx)
		if err != nil {
			formatter.OutputError("AUTH_ERROR", err.Error())
			return nil
		}

		client, err := sheets.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		spreadsheetID := output.ResolveRef(args[0])

		// Build range spec
		rangeSpec := sheetsReadRange
		if sheetsReadSheet != "" && !strings.Contains(rangeSpec, "!") {
			if rangeSpec == "" {
				rangeSpec = sheetsReadSheet
			} else {
				rangeSpec = sheetsReadSheet + "!" + rangeSpec
			}
		}
		if rangeSpec == "" {
			rangeSpec = "Sheet1"
		}

		data, err := client.ReadRange(ctx, spreadsheetID, rangeSpec)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Cache large spreadsheet data as CSV
		cm := output.NewCacheManager(profile)
		if data.Values != nil && output.GetCSVContentSize(data.Values) >= output.CacheThreshold {
			cacheInfo, cacheErr := cm.CacheSheets(spreadsheetID, rangeSpec, data.Values)
			if cacheErr == nil {
				result := map[string]interface{}{
					"id":     spreadsheetID,
					"range":  data.Range,
					"rows":   len(data.Values),
					"cached": cacheInfo,
				}
				return formatter.OutputData(result)
			}
		}

		return formatter.OutputData(data)
	},
}

// Write flags
var (
	sheetsWriteRange  string
	sheetsWriteValues string
)

var sheetsWriteCmd = &cobra.Command{
	Use:   "write <ref>",
	Short: "Write data to spreadsheet",
	Long:  `Write data to a specified range in a spreadsheet. Values should be JSON array of arrays.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if sheetsWriteRange == "" {
			formatter.OutputError("INVALID_ARGS", "range required (--range)")
			return nil
		}
		if sheetsWriteValues == "" {
			formatter.OutputError("INVALID_ARGS", "values required (--values as JSON array)")
			return nil
		}

		// Parse values
		var values [][]interface{}
		if err := json.Unmarshal([]byte(sheetsWriteValues), &values); err != nil {
			formatter.OutputError("INVALID_FORMAT", fmt.Sprintf("values must be JSON array of arrays: %v", err))
			return nil
		}

		ctx := context.Background()
		oauthClient, err := requireAuth(ctx)
		if err != nil {
			formatter.OutputError("AUTH_REQUIRED", err.Error())
			return nil
		}

		httpClient, err := oauthClient.GetHTTPClient(ctx)
		if err != nil {
			formatter.OutputError("AUTH_ERROR", err.Error())
			return nil
		}

		client, err := sheets.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		spreadsheetID := output.ResolveRef(args[0])

		err = client.WriteRange(ctx, spreadsheetID, sheetsWriteRange, values)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		result := map[string]interface{}{
			"range":   sheetsWriteRange,
			"rows":    len(values),
			"message": "Data written successfully",
		}

		return formatter.OutputData(result)
	},
}

// Append flags
var sheetsAppendValues string

var sheetsAppendCmd = &cobra.Command{
	Use:   "append <ref>",
	Short: "Append rows to spreadsheet",
	Long:  `Append rows to a spreadsheet. Values should be JSON array of arrays.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if sheetsAppendValues == "" {
			formatter.OutputError("INVALID_ARGS", "values required (--values as JSON array)")
			return nil
		}

		// Parse values
		var values [][]interface{}
		if err := json.Unmarshal([]byte(sheetsAppendValues), &values); err != nil {
			formatter.OutputError("INVALID_FORMAT", fmt.Sprintf("values must be JSON array of arrays: %v", err))
			return nil
		}

		ctx := context.Background()
		oauthClient, err := requireAuth(ctx)
		if err != nil {
			formatter.OutputError("AUTH_REQUIRED", err.Error())
			return nil
		}

		httpClient, err := oauthClient.GetHTTPClient(ctx)
		if err != nil {
			formatter.OutputError("AUTH_ERROR", err.Error())
			return nil
		}

		client, err := sheets.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		spreadsheetID := output.ResolveRef(args[0])

		err = client.AppendRows(ctx, spreadsheetID, "Sheet1", values)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		result := map[string]interface{}{
			"rows":    len(values),
			"message": "Rows appended successfully",
		}

		return formatter.OutputData(result)
	},
}

// Export flags
var sheetsExportFormat string

var sheetsExportCmd = &cobra.Command{
	Use:   "export <ref>",
	Short: "Export spreadsheet",
	Long:  `Export a spreadsheet to XLSX, CSV, or PDF.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()
		oauthClient, err := requireAuth(ctx)
		if err != nil {
			formatter.OutputError("AUTH_REQUIRED", err.Error())
			return nil
		}

		httpClient, err := oauthClient.GetHTTPClient(ctx)
		if err != nil {
			formatter.OutputError("AUTH_ERROR", err.Error())
			return nil
		}

		driveClient, err := drive.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		spreadsheetID := output.ResolveRef(args[0])

		// Get file metadata for name
		file, err := driveClient.GetFile(ctx, spreadsheetID)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		mimeType := drive.GetExportMimeType(sheetsExportFormat)
		if mimeType == "" {
			formatter.OutputError("INVALID_FORMAT", "unsupported format: "+sheetsExportFormat+". Use: xlsx, csv, pdf")
			return nil
		}

		cm := output.NewCacheManager(profile)
		outputPath, err := cm.GetExportPath(file.Name + "." + sheetsExportFormat)
		if err != nil {
			formatter.OutputError("CACHE_ERROR", err.Error())
			return nil
		}

		err = driveClient.ExportFile(ctx, spreadsheetID, mimeType, outputPath)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Get file info for metadata
		fileInfo, err := os.Stat(outputPath)
		if err != nil {
			formatter.OutputError("FILE_ERROR", err.Error())
			return nil
		}

		result := map[string]interface{}{
			"path":    outputPath,
			"format":  sheetsExportFormat,
			"bytes":   fileInfo.Size(),
			"message": "Spreadsheet exported successfully",
		}

		return formatter.OutputData(result)
	},
}

// Create command
var sheetsCreateTitle string

var sheetsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a spreadsheet",
	Long:  `Create a new Google Sheets spreadsheet.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if sheetsCreateTitle == "" {
			formatter.OutputError("INVALID_ARGS", "title required (--title)")
			return nil
		}

		ctx := context.Background()
		oauthClient, err := requireAuth(ctx)
		if err != nil {
			formatter.OutputError("AUTH_REQUIRED", err.Error())
			return nil
		}

		httpClient, err := oauthClient.GetHTTPClient(ctx)
		if err != nil {
			formatter.OutputError("AUTH_ERROR", err.Error())
			return nil
		}

		client, err := sheets.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		spreadsheet, err := client.CreateSpreadsheet(ctx, sheetsCreateTitle)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		ref := formatter.AddRef(output.RefTypeSpreadsheet, spreadsheet.ID)
		result := map[string]interface{}{
			"ref":     ref,
			"id":      spreadsheet.ID,
			"title":   spreadsheet.Title,
			"webLink": spreadsheet.WebViewLink,
			"message": "Spreadsheet created successfully",
		}

		return formatter.OutputData(result)
	},
}

func init() {
	// List command flags
	sheetsListCmd.Flags().Int64Var(&sheetsListLimit, "limit", 20, "Maximum number of spreadsheets")

	// Get command flags
	sheetsGetCmd.Flags().StringVar(&sheetsGetSheet, "sheet", "", "Sheet name")

	// Read command flags
	sheetsReadCmd.Flags().StringVar(&sheetsReadRange, "range", "", "Cell range (e.g., A1:D10)")
	sheetsReadCmd.Flags().StringVar(&sheetsReadSheet, "sheet", "", "Sheet name")

	// Write command flags
	sheetsWriteCmd.Flags().StringVar(&sheetsWriteRange, "range", "", "Cell range (e.g., A1:D10)")
	sheetsWriteCmd.Flags().StringVar(&sheetsWriteValues, "values", "", "Values as JSON array of arrays")

	// Append command flags
	sheetsAppendCmd.Flags().StringVar(&sheetsAppendValues, "values", "", "Values as JSON array of arrays")

	// Export command flags
	sheetsExportCmd.Flags().StringVar(&sheetsExportFormat, "format", "xlsx", "Export format: xlsx, csv, pdf")

	// Create command flags
	sheetsCreateCmd.Flags().StringVar(&sheetsCreateTitle, "title", "", "Spreadsheet title")

	// Add subcommands
	sheetsCmd.AddCommand(sheetsListCmd)
	sheetsCmd.AddCommand(sheetsGetCmd)
	sheetsCmd.AddCommand(sheetsReadCmd)
	sheetsCmd.AddCommand(sheetsWriteCmd)
	sheetsCmd.AddCommand(sheetsAppendCmd)
	sheetsCmd.AddCommand(sheetsExportCmd)
	sheetsCmd.AddCommand(sheetsCreateCmd)
}
