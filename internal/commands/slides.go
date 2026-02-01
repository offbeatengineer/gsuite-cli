package commands

import (
	"context"
	"os"

	"github.com/spf13/cobra"
	"github.com/offbeatengineer/gsuite-cli/internal/output"
	"github.com/offbeatengineer/gsuite-cli/internal/services/drive"
	"github.com/offbeatengineer/gsuite-cli/internal/services/slides"
)

var slidesCmd = &cobra.Command{
	Use:   "slides",
	Short: "Google Slides operations",
	Long:  `Manage Google Slides presentations.`,
}

// List flags
var slidesListLimit int64

var slidesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List presentations",
	Long:  `List Google Slides presentations.`,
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

		client, err := slides.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Clear refs for new listing
		formatter.ClearRefs()

		presentations, nextPageToken, err := client.ListPresentations(ctx, slidesListLimit)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Build output with refs
		type slideOutput struct {
			Ref          string `json:"ref"`
			ID           string `json:"id"`
			Name         string `json:"name"`
			ModifiedTime string `json:"modifiedTime,omitempty"`
			WebViewLink  string `json:"webViewLink,omitempty"`
		}

		items := make([]slideOutput, len(presentations))
		for i, p := range presentations {
			ref := formatter.AddRef(output.RefTypePresentation, p.ID)
			items[i] = slideOutput{
				Ref:          ref,
				ID:           p.ID,
				Name:         p.Name,
				ModifiedTime: p.ModifiedTime,
				WebViewLink:  p.WebViewLink,
			}
		}

		meta := &output.Meta{
			Count:   len(items),
			HasMore: nextPageToken != "",
		}

		return formatter.Output(items, meta)
	},
}

var slidesGetCmd = &cobra.Command{
	Use:   "get <ref>",
	Short: "Get presentation info",
	Long:  `Get information about a presentation including slide details.`,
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

		client, err := slides.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		presentationID := output.ResolveRef(args[0])

		presentation, err := client.GetPresentation(ctx, presentationID)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		return formatter.OutputData(presentation)
	},
}

// Create flags
var slidesCreateTitle string

var slidesCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a presentation",
	Long:  `Create a new Google Slides presentation.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if slidesCreateTitle == "" {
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

		client, err := slides.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		presentation, err := client.CreatePresentation(ctx, slidesCreateTitle)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		ref := formatter.AddRef(output.RefTypePresentation, presentation.ID)
		result := map[string]interface{}{
			"ref":        ref,
			"id":         presentation.ID,
			"title":      presentation.Title,
			"slideCount": presentation.SlideCount,
			"webLink":    presentation.WebViewLink,
			"message":    "Presentation created successfully",
		}

		return formatter.OutputData(result)
	},
}

// Add slide flags
var slidesAddSlideLayout string

var slidesAddSlideCmd = &cobra.Command{
	Use:   "add-slide <ref>",
	Short: "Add a slide",
	Long: `Add a new slide to a presentation.

Available layouts:
  blank, title, title-body, title-two-cols, title-only,
  section, section-title, one-column, main-point, big-number, caption`,
	Args: cobra.ExactArgs(1),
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

		client, err := slides.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		presentationID := output.ResolveRef(args[0])

		slideInfo, err := client.AddSlide(ctx, presentationID, slidesAddSlideLayout)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		result := map[string]interface{}{
			"slideId": slideInfo.ID,
			"index":   slideInfo.Index,
			"layout":  slidesAddSlideLayout,
			"message": "Slide added successfully",
		}

		return formatter.OutputData(result)
	},
}

// Export flags
var slidesExportFormat string

var slidesExportCmd = &cobra.Command{
	Use:   "export <ref>",
	Short: "Export presentation",
	Long:  `Export a presentation to PDF or PPTX.`,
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

		presentationID := output.ResolveRef(args[0])

		// Get file metadata for name
		file, err := driveClient.GetFile(ctx, presentationID)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		mimeType := drive.GetExportMimeType(slidesExportFormat)
		if mimeType == "" {
			formatter.OutputError("INVALID_FORMAT", "unsupported format: "+slidesExportFormat+". Use: pdf, pptx")
			return nil
		}

		cm := output.NewCacheManager(profile)
		outputPath, err := cm.GetExportPath(file.Name + "." + slidesExportFormat)
		if err != nil {
			formatter.OutputError("CACHE_ERROR", err.Error())
			return nil
		}

		err = driveClient.ExportFile(ctx, presentationID, mimeType, outputPath)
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
			"format":  slidesExportFormat,
			"bytes":   fileInfo.Size(),
			"message": "Presentation exported successfully",
		}

		return formatter.OutputData(result)
	},
}

func init() {
	// List command flags
	slidesListCmd.Flags().Int64Var(&slidesListLimit, "limit", 20, "Maximum number of presentations")

	// Create command flags
	slidesCreateCmd.Flags().StringVar(&slidesCreateTitle, "title", "", "Presentation title")

	// Add slide command flags
	slidesAddSlideCmd.Flags().StringVar(&slidesAddSlideLayout, "layout", "blank", "Slide layout")

	// Export command flags
	slidesExportCmd.Flags().StringVar(&slidesExportFormat, "format", "pdf", "Export format: pdf, pptx")

	// Add subcommands
	slidesCmd.AddCommand(slidesListCmd)
	slidesCmd.AddCommand(slidesGetCmd)
	slidesCmd.AddCommand(slidesCreateCmd)
	slidesCmd.AddCommand(slidesAddSlideCmd)
	slidesCmd.AddCommand(slidesExportCmd)
}
