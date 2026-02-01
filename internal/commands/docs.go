package commands

import (
	"context"
	"os"

	"github.com/spf13/cobra"
	"github.com/offbeatengineer/gsuite-cli/internal/output"
	"github.com/offbeatengineer/gsuite-cli/internal/services/docs"
	"github.com/offbeatengineer/gsuite-cli/internal/services/drive"
)

var docsCmd = &cobra.Command{
	Use:   "docs",
	Short: "Google Docs operations",
	Long:  `Manage Google Docs documents.`,
}

// List flags
var docsListLimit int64

var docsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List documents",
	Long:  `List Google Docs documents.`,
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

		client, err := docs.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Clear refs for new listing
		formatter.ClearRefs()

		documents, nextPageToken, err := client.ListDocuments(ctx, docsListLimit)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Build output with refs
		type docOutput struct {
			Ref          string `json:"ref"`
			ID           string `json:"id"`
			Name         string `json:"name"`
			ModifiedTime string `json:"modifiedTime,omitempty"`
			WebViewLink  string `json:"webViewLink,omitempty"`
		}

		items := make([]docOutput, len(documents))
		for i, d := range documents {
			ref := formatter.AddRef(output.RefTypeDocument, d.ID)
			items[i] = docOutput{
				Ref:          ref,
				ID:           d.ID,
				Name:         d.Name,
				ModifiedTime: d.ModifiedTime,
				WebViewLink:  d.WebViewLink,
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
var docsGetFormat string

var docsGetCmd = &cobra.Command{
	Use:   "get <ref>",
	Short: "Get document content",
	Long:  `Get the content of a Google Doc.`,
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

		client, err := docs.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		docID := output.ResolveRef(args[0])

		cm := output.NewCacheManager(profile)

		switch docsGetFormat {
		case "markdown":
			content, err := client.GetDocumentAsMarkdown(ctx, docID)
			if err != nil {
				formatter.OutputError("API_ERROR", err.Error())
				return nil
			}
			// Cache large markdown content
			if cm.ShouldCache(content) {
				cacheInfo, cacheErr := cm.CacheDocs(docID, content, true)
				if cacheErr == nil {
					return formatter.OutputData(map[string]interface{}{
						"id":     docID,
						"format": "markdown",
						"cached": cacheInfo,
					})
				}
			}
			return formatter.OutputData(map[string]string{
				"id":      docID,
				"format":  "markdown",
				"content": content,
			})

		case "text":
			doc, err := client.GetDocument(ctx, docID, true)
			if err != nil {
				formatter.OutputError("API_ERROR", err.Error())
				return nil
			}
			// Cache large text content
			if cm.ShouldCache(doc.Content) {
				cacheInfo, cacheErr := cm.CacheDocs(docID, doc.Content, false)
				if cacheErr == nil {
					return formatter.OutputData(map[string]interface{}{
						"id":     doc.ID,
						"title":  doc.Title,
						"format": "text",
						"cached": cacheInfo,
					})
				}
			}
			return formatter.OutputData(map[string]string{
				"id":      doc.ID,
				"title":   doc.Title,
				"format":  "text",
				"content": doc.Content,
			})

		default: // json
			doc, err := client.GetDocument(ctx, docID, true)
			if err != nil {
				formatter.OutputError("API_ERROR", err.Error())
				return nil
			}
			// Cache large content
			if cm.ShouldCache(doc.Content) {
				cacheInfo, cacheErr := cm.CacheDocs(docID, doc.Content, false)
				if cacheErr == nil {
					return formatter.OutputData(map[string]interface{}{
						"id":          doc.ID,
						"title":       doc.Title,
						"revisionId":  doc.RevisionID,
						"webViewLink": doc.WebViewLink,
						"cached":      cacheInfo,
					})
				}
			}
			return formatter.OutputData(doc)
		}
	},
}

// Create flags
var (
	docsCreateTitle   string
	docsCreateContent string
)

var docsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a document",
	Long:  `Create a new Google Doc.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if docsCreateTitle == "" {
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

		client, err := docs.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		doc, err := client.CreateDocument(ctx, docsCreateTitle, docsCreateContent)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		ref := formatter.AddRef(output.RefTypeDocument, doc.ID)
		result := map[string]interface{}{
			"ref":     ref,
			"id":      doc.ID,
			"title":   doc.Title,
			"webLink": doc.WebViewLink,
			"message": "Document created successfully",
		}

		return formatter.OutputData(result)
	},
}

// Append flags
var docsAppendText string

var docsAppendCmd = &cobra.Command{
	Use:   "append <ref>",
	Short: "Append text to document",
	Long:  `Append text to the end of a Google Doc.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if docsAppendText == "" {
			formatter.OutputError("INVALID_ARGS", "text required (--text)")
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

		client, err := docs.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		docID := output.ResolveRef(args[0])

		err = client.AppendText(ctx, docID, docsAppendText)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		result := map[string]interface{}{
			"id":      docID,
			"message": "Text appended successfully",
		}

		return formatter.OutputData(result)
	},
}

// Export flags
var docsExportFormat string

var docsExportCmd = &cobra.Command{
	Use:   "export <ref>",
	Short: "Export document",
	Long:  `Export a Google Doc to PDF, DOCX, or TXT.`,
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

		docID := output.ResolveRef(args[0])

		// Get file metadata for name
		file, err := driveClient.GetFile(ctx, docID)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		mimeType := drive.GetExportMimeType(docsExportFormat)
		if mimeType == "" {
			formatter.OutputError("INVALID_FORMAT", "unsupported format: "+docsExportFormat+". Use: pdf, docx, txt")
			return nil
		}

		cm := output.NewCacheManager(profile)
		outputPath, err := cm.GetExportPath(file.Name + "." + docsExportFormat)
		if err != nil {
			formatter.OutputError("CACHE_ERROR", err.Error())
			return nil
		}

		err = driveClient.ExportFile(ctx, docID, mimeType, outputPath)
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
			"format":  docsExportFormat,
			"bytes":   fileInfo.Size(),
			"message": "Document exported successfully",
		}

		return formatter.OutputData(result)
	},
}

func init() {
	// List command flags
	docsListCmd.Flags().Int64Var(&docsListLimit, "limit", 20, "Maximum number of documents")

	// Get command flags
	docsGetCmd.Flags().StringVar(&docsGetFormat, "format", "json", "Output format: json, text, markdown")

	// Create command flags
	docsCreateCmd.Flags().StringVar(&docsCreateTitle, "title", "", "Document title")
	docsCreateCmd.Flags().StringVar(&docsCreateContent, "content", "", "Initial content")

	// Append command flags
	docsAppendCmd.Flags().StringVar(&docsAppendText, "text", "", "Text to append")

	// Export command flags
	docsExportCmd.Flags().StringVar(&docsExportFormat, "format", "pdf", "Export format: pdf, docx, txt")

	// Add subcommands
	docsCmd.AddCommand(docsListCmd)
	docsCmd.AddCommand(docsGetCmd)
	docsCmd.AddCommand(docsCreateCmd)
	docsCmd.AddCommand(docsAppendCmd)
	docsCmd.AddCommand(docsExportCmd)
}
