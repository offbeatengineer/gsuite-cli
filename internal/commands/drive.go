package commands

import (
	"context"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/offbeatengineer/gsuite-cli/internal/output"
	"github.com/offbeatengineer/gsuite-cli/internal/services/drive"
)

var driveCmd = &cobra.Command{
	Use:   "drive",
	Short: "Google Drive operations",
	Long:  `Manage files and folders in Google Drive.`,
}

// List flags
var (
	driveListFolder string
	driveListType   string
	driveListQuery  string
	driveListLimit  int64
)

var driveListCmd = &cobra.Command{
	Use:   "list",
	Short: "List files",
	Long:  `List files and folders in Google Drive.`,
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

		client, err := drive.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		opts := drive.ListOptions{
			FolderID:   output.ResolveRef(driveListFolder),
			Query:      driveListQuery,
			MaxResults: driveListLimit,
		}

		if driveListType != "" {
			opts.MimeType = drive.GetMimeTypeForCreate(driveListType)
		}

		// Clear refs for new listing
		formatter.ClearRefs()

		files, nextPageToken, err := client.ListFiles(ctx, opts)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Build output with refs
		type fileOutput struct {
			Ref          string `json:"ref"`
			ID           string `json:"id"`
			Name         string `json:"name"`
			MimeType     string `json:"mimeType"`
			Size         int64  `json:"size,omitempty"`
			ModifiedTime string `json:"modifiedTime,omitempty"`
		}

		items := make([]fileOutput, len(files))
		for i, f := range files {
			ref := formatter.AddRef(output.RefTypeFile, f.ID)
			items[i] = fileOutput{
				Ref:          ref,
				ID:           f.ID,
				Name:         f.Name,
				MimeType:     f.MimeType,
				Size:         f.Size,
				ModifiedTime: f.ModifiedTime,
			}
		}

		meta := &output.Meta{
			Count:   len(items),
			HasMore: nextPageToken != "",
		}

		return formatter.Output(items, meta)
	},
}

var driveGetCmd = &cobra.Command{
	Use:   "get <ref>",
	Short: "Get file details",
	Long:  `Get metadata for a file or folder.`,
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

		client, err := drive.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		fileID := output.ResolveRef(args[0])

		file, err := client.GetFile(ctx, fileID)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		return formatter.OutputData(file)
	},
}

// Download flags
var (
	driveDownloadOutput string
	driveDownloadFormat string
)

var driveDownloadCmd = &cobra.Command{
	Use:   "download <ref>",
	Short: "Download a file",
	Long:  `Download a file from Google Drive. For Google Workspace files, use --format to specify export format.`,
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

		client, err := drive.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		fileID := output.ResolveRef(args[0])

		// Get file metadata to determine name
		file, err := client.GetFile(ctx, fileID)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		outputPath := driveDownloadOutput
		if outputPath == "" {
			outputPath = file.Name
		}

		// Check if it's a Google Workspace file that needs export
		if driveDownloadFormat != "" {
			mimeType := drive.GetExportMimeType(driveDownloadFormat)
			if mimeType == "" {
				formatter.OutputError("INVALID_FORMAT", "unsupported export format: "+driveDownloadFormat)
				return nil
			}

			if filepath.Ext(outputPath) == "" {
				outputPath += "." + driveDownloadFormat
			}

			err = client.ExportFile(ctx, fileID, mimeType, outputPath)
		} else {
			err = client.DownloadFile(ctx, fileID, outputPath)
		}

		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		result := map[string]interface{}{
			"path":    outputPath,
			"message": "File downloaded successfully",
		}

		return formatter.OutputData(result)
	},
}

// Upload flags
var (
	driveUploadFolder string
	driveUploadName   string
)

var driveUploadCmd = &cobra.Command{
	Use:   "upload <path>",
	Short: "Upload a file",
	Long:  `Upload a file to Google Drive.`,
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

		client, err := drive.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		folderID := output.ResolveRef(driveUploadFolder)

		file, err := client.UploadFile(ctx, args[0], driveUploadName, folderID)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		ref := formatter.AddRef(output.RefTypeFile, file.ID)
		result := map[string]interface{}{
			"ref":     ref,
			"id":      file.ID,
			"name":    file.Name,
			"webLink": file.WebViewLink,
			"message": "File uploaded successfully",
		}

		return formatter.OutputData(result)
	},
}

// Create flags
var (
	driveCreateType   string
	driveCreateName   string
	driveCreateFolder string
)

var driveCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a file or folder",
	Long:  `Create a new Google Workspace file or folder.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if driveCreateName == "" {
			formatter.OutputError("INVALID_ARGS", "name required (--name)")
			return nil
		}
		if driveCreateType == "" {
			formatter.OutputError("INVALID_ARGS", "type required (--type: doc, sheet, slide, folder)")
			return nil
		}

		mimeType := drive.GetMimeTypeForCreate(driveCreateType)
		if mimeType == "" {
			formatter.OutputError("INVALID_TYPE", "unsupported type: "+driveCreateType)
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

		client, err := drive.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		folderID := output.ResolveRef(driveCreateFolder)

		file, err := client.CreateFile(ctx, driveCreateName, mimeType, folderID)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		ref := formatter.AddRef(output.RefTypeFile, file.ID)
		result := map[string]interface{}{
			"ref":     ref,
			"id":      file.ID,
			"name":    file.Name,
			"webLink": file.WebViewLink,
			"message": "Created successfully",
		}

		return formatter.OutputData(result)
	},
}

// Share flags
var (
	driveShareEmail string
	driveShareRole  string
)

var driveShareCmd = &cobra.Command{
	Use:   "share <ref>",
	Short: "Share a file",
	Long:  `Share a file or folder with another user.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if driveShareEmail == "" {
			formatter.OutputError("INVALID_ARGS", "email required (--email)")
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

		client, err := drive.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		fileID := output.ResolveRef(args[0])

		err = client.ShareFile(ctx, fileID, driveShareEmail, driveShareRole)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		result := map[string]interface{}{
			"email":   driveShareEmail,
			"role":    driveShareRole,
			"message": "Shared successfully",
		}

		return formatter.OutputData(result)
	},
}

// Delete flags
var driveDeletePermanent bool

var driveDeleteCmd = &cobra.Command{
	Use:   "delete <ref>",
	Short: "Delete a file",
	Long:  `Delete (trash) a file or folder. Use --permanent for permanent deletion.`,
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

		client, err := drive.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		fileID := output.ResolveRef(args[0])

		err = client.DeleteFile(ctx, fileID, driveDeletePermanent)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		action := "trashed"
		if driveDeletePermanent {
			action = "deleted permanently"
		}

		result := map[string]interface{}{
			"message": "File " + action,
		}

		return formatter.OutputData(result)
	},
}

func init() {
	// List command flags
	driveListCmd.Flags().StringVar(&driveListFolder, "folder", "", "Parent folder ID or ref")
	driveListCmd.Flags().StringVar(&driveListType, "type", "", "Filter by type: doc, sheet, slide, folder")
	driveListCmd.Flags().StringVar(&driveListQuery, "query", "", "Additional query")
	driveListCmd.Flags().Int64Var(&driveListLimit, "limit", 20, "Maximum number of files")

	// Download command flags
	driveDownloadCmd.Flags().StringVar(&driveDownloadOutput, "output", "", "Output file path")
	driveDownloadCmd.Flags().StringVar(&driveDownloadFormat, "format", "", "Export format for Google files: pdf, docx, xlsx, pptx, csv, txt")

	// Upload command flags
	driveUploadCmd.Flags().StringVar(&driveUploadFolder, "folder", "", "Destination folder ID or ref")
	driveUploadCmd.Flags().StringVar(&driveUploadName, "name", "", "Override file name")

	// Create command flags
	driveCreateCmd.Flags().StringVar(&driveCreateType, "type", "", "Type: doc, sheet, slide, folder")
	driveCreateCmd.Flags().StringVar(&driveCreateName, "name", "", "File name")
	driveCreateCmd.Flags().StringVar(&driveCreateFolder, "folder", "", "Parent folder ID or ref")

	// Share command flags
	driveShareCmd.Flags().StringVar(&driveShareEmail, "email", "", "Email to share with")
	driveShareCmd.Flags().StringVar(&driveShareRole, "role", "reader", "Permission role: reader, writer, commenter")

	// Delete command flags
	driveDeleteCmd.Flags().BoolVar(&driveDeletePermanent, "permanent", false, "Permanently delete (skip trash)")

	// Add subcommands
	driveCmd.AddCommand(driveListCmd)
	driveCmd.AddCommand(driveGetCmd)
	driveCmd.AddCommand(driveDownloadCmd)
	driveCmd.AddCommand(driveUploadCmd)
	driveCmd.AddCommand(driveCreateCmd)
	driveCmd.AddCommand(driveShareCmd)
	driveCmd.AddCommand(driveDeleteCmd)
}
