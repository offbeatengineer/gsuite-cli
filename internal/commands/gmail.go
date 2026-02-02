package commands

import (
	"context"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/offbeatengineer/gsuite-cli/internal/output"
	"github.com/offbeatengineer/gsuite-cli/internal/services/gmail"
)

var gmailCmd = &cobra.Command{
	Use:   "gmail",
	Short: "Gmail operations",
	Long:  `Manage Gmail messages, labels, and searches.`,
}

// List flags
var (
	gmailListLabel   string
	gmailListQuery   string
	gmailListLimit   int64
	gmailListUnread  bool
)

var gmailListCmd = &cobra.Command{
	Use:   "list",
	Short: "List messages",
	Long:  `List Gmail messages with optional filters.`,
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

		client, err := gmail.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		opts := gmail.ListOptions{
			Query:      gmailListQuery,
			MaxResults: gmailListLimit,
			UnreadOnly: gmailListUnread,
		}
		if gmailListLabel != "" {
			opts.LabelIDs = []string{gmailListLabel}
		}

		// Clear refs for new listing
		formatter.ClearRefs()

		messages, nextPageToken, err := client.ListMessages(ctx, opts)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Build output with refs
		type messageOutput struct {
			Ref      string   `json:"ref"`
			ID       string   `json:"id"`
			Subject  string   `json:"subject"`
			From     string   `json:"from"`
			Date     string   `json:"date"`
			Snippet  string   `json:"snippet"`
			Labels   []string `json:"labels"`
			IsUnread bool     `json:"isUnread"`
		}

		items := make([]messageOutput, len(messages))
		for i, msg := range messages {
			ref := formatter.AddRef(output.RefTypeMessage, msg.ID)
			items[i] = messageOutput{
				Ref:      ref,
				ID:       msg.ID,
				Subject:  msg.Subject,
				From:     msg.From,
				Date:     msg.Date,
				Snippet:  msg.Snippet,
				Labels:   msg.Labels,
				IsUnread: msg.IsUnread,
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
var (
	gmailGetFormat     string
	gmailGetBodyFormat string
)

var gmailGetCmd = &cobra.Command{
	Use:   "get <ref>",
	Short: "Get message details",
	Long:  `Get full details of a Gmail message.`,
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

		client, err := gmail.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Resolve ref to ID
		messageID := output.ResolveRef(args[0])

		// Parse body format option
		bodyFormat := gmail.BodyFormatAuto
		switch gmailGetBodyFormat {
		case "markdown":
			bodyFormat = gmail.BodyFormatMarkdown
		case "text":
			bodyFormat = gmail.BodyFormatText
		case "html":
			bodyFormat = gmail.BodyFormatHTML
		}

		message, err := client.GetMessageWithBodyFormat(ctx, messageID, gmailGetFormat, bodyFormat)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// For full format, cache large bodies
		if gmailGetFormat == "full" && message.Body != "" {
			cm := output.NewCacheManager(profile)
			if cm.ShouldCache(message.Body) {
				toStr := strings.Join(message.To, ", ")
				cacheInfo, cacheErr := cm.CacheGmail(message.ID, message.Subject, message.From, toStr, message.Date, message.Body)
				if cacheErr == nil {
					// Return metadata with cache info instead of full body
					result := map[string]interface{}{
						"id":          message.ID,
						"threadId":    message.ThreadID,
						"subject":     message.Subject,
						"from":        message.From,
						"to":          message.To,
						"date":        message.Date,
						"snippet":     message.Snippet,
						"labels":      message.Labels,
						"isUnread":    message.IsUnread,
						"attachments": message.Attachments,
						"cached":      cacheInfo,
					}
					return formatter.OutputData(result)
				}
			}
		}

		return formatter.OutputData(message)
	},
}

// Send flags
var (
	gmailSendTo      []string
	gmailSendSubject string
	gmailSendBody    string
)

var gmailSendCmd = &cobra.Command{
	Use:   "send",
	Short: "Send a message",
	Long:  `Send a new email message.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(gmailSendTo) == 0 {
			formatter.OutputError("INVALID_ARGS", "at least one recipient required (--to)")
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

		client, err := gmail.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		message, err := client.SendMessage(ctx, gmailSendTo, gmailSendSubject, gmailSendBody)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		ref := formatter.AddRef(output.RefTypeMessage, message.ID)
		result := map[string]interface{}{
			"ref":     ref,
			"id":      message.ID,
			"message": "Message sent successfully",
		}

		return formatter.OutputData(result)
	},
}

// Reply flags
var (
	gmailReplyBody string
	gmailReplyAll  bool
)

var gmailReplyCmd = &cobra.Command{
	Use:   "reply <ref>",
	Short: "Reply to a message",
	Long:  `Reply to an existing email message.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if gmailReplyBody == "" {
			formatter.OutputError("INVALID_ARGS", "reply body required (--body)")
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

		client, err := gmail.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		messageID := output.ResolveRef(args[0])

		message, err := client.ReplyToMessage(ctx, messageID, gmailReplyBody, gmailReplyAll)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		ref := formatter.AddRef(output.RefTypeMessage, message.ID)
		result := map[string]interface{}{
			"ref":     ref,
			"id":      message.ID,
			"message": "Reply sent successfully",
		}

		return formatter.OutputData(result)
	},
}

// Search flags
var gmailSearchLimit int64

var gmailSearchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search messages",
	Long:  `Search Gmail messages using Gmail search syntax.`,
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

		client, err := gmail.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Clear refs for new listing
		formatter.ClearRefs()

		messages, err := client.SearchMessages(ctx, args[0], gmailSearchLimit)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Build output with refs
		type messageOutput struct {
			Ref      string   `json:"ref"`
			ID       string   `json:"id"`
			Subject  string   `json:"subject"`
			From     string   `json:"from"`
			Date     string   `json:"date"`
			Snippet  string   `json:"snippet"`
			Labels   []string `json:"labels"`
			IsUnread bool     `json:"isUnread"`
		}

		items := make([]messageOutput, len(messages))
		for i, msg := range messages {
			ref := formatter.AddRef(output.RefTypeMessage, msg.ID)
			items[i] = messageOutput{
				Ref:      ref,
				ID:       msg.ID,
				Subject:  msg.Subject,
				From:     msg.From,
				Date:     msg.Date,
				Snippet:  msg.Snippet,
				Labels:   msg.Labels,
				IsUnread: msg.IsUnread,
			}
		}

		meta := &output.Meta{
			Count: len(items),
		}

		return formatter.Output(items, meta)
	},
}

var gmailLabelsCmd = &cobra.Command{
	Use:   "labels",
	Short: "List labels",
	Long:  `List all Gmail labels.`,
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

		client, err := gmail.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		labels, err := client.ListLabels(ctx)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Sort by type (system first, then user)
		systemLabels := make([]*gmail.Label, 0)
		userLabels := make([]*gmail.Label, 0)
		for _, l := range labels {
			if strings.ToLower(l.Type) == "system" {
				systemLabels = append(systemLabels, l)
			} else {
				userLabels = append(userLabels, l)
			}
		}

		allLabels := append(systemLabels, userLabels...)

		meta := &output.Meta{
			Count: len(allLabels),
		}

		return formatter.Output(allLabels, meta)
	},
}

// Attachment commands
var gmailAttachmentCmd = &cobra.Command{
	Use:   "attachment",
	Short: "Attachment operations",
	Long:  `Manage Gmail message attachments.`,
}

// Attachment download flags
var gmailAttachmentDownloadOutput string

var gmailAttachmentDownloadCmd = &cobra.Command{
	Use:   "download <message-ref> <attachment-index>",
	Short: "Download an attachment",
	Long:  `Download an attachment from a Gmail message by index. Use 'gmail get' to see available attachments.`,
	Args:  cobra.ExactArgs(2),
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

		client, err := gmail.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Resolve ref to ID
		messageID := output.ResolveRef(args[0])

		// Parse attachment index
		index, err := strconv.Atoi(args[1])
		if err != nil {
			formatter.OutputError("INVALID_ARGS", "attachment index must be a number")
			return nil
		}

		// Get attachment info
		att, err := client.GetAttachmentByIndex(ctx, messageID, index)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Download attachment data
		data, err := client.DownloadAttachment(ctx, messageID, att.AttachmentID)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Determine output path
		var outputPath string
		if gmailAttachmentDownloadOutput != "" {
			outputPath = gmailAttachmentDownloadOutput
		} else {
			// Use cache directory
			cm := output.NewCacheManager(profile)
			outputPath, err = cm.GetAttachmentPath(messageID, att.Filename)
			if err != nil {
				formatter.OutputError("CACHE_ERROR", err.Error())
				return nil
			}
		}

		// Write file
		if err := os.WriteFile(outputPath, data, 0644); err != nil {
			formatter.OutputError("FILE_ERROR", err.Error())
			return nil
		}

		result := map[string]interface{}{
			"path":     outputPath,
			"filename": att.Filename,
			"mimeType": att.MimeType,
			"bytes":    len(data),
			"message":  "Attachment downloaded successfully",
		}

		return formatter.OutputData(result)
	},
}

func init() {
	// List command flags
	gmailListCmd.Flags().StringVar(&gmailListLabel, "label", "", "Filter by label")
	gmailListCmd.Flags().StringVar(&gmailListQuery, "query", "", "Gmail search query")
	gmailListCmd.Flags().Int64Var(&gmailListLimit, "limit", 10, "Maximum number of messages")
	gmailListCmd.Flags().BoolVar(&gmailListUnread, "unread", false, "Show only unread messages")

	// Get command flags
	gmailGetCmd.Flags().StringVar(&gmailGetFormat, "format", "full", "Format: full, metadata, minimal")
	gmailGetCmd.Flags().StringVar(&gmailGetBodyFormat, "body-format", "auto", "Body format: auto (prefer markdown), markdown, text, html")

	// Send command flags
	gmailSendCmd.Flags().StringSliceVar(&gmailSendTo, "to", nil, "Recipient email addresses")
	gmailSendCmd.Flags().StringVar(&gmailSendSubject, "subject", "", "Email subject")
	gmailSendCmd.Flags().StringVar(&gmailSendBody, "body", "", "Email body")

	// Reply command flags
	gmailReplyCmd.Flags().StringVar(&gmailReplyBody, "body", "", "Reply body")
	gmailReplyCmd.Flags().BoolVar(&gmailReplyAll, "all", false, "Reply to all recipients")

	// Search command flags
	gmailSearchCmd.Flags().Int64Var(&gmailSearchLimit, "limit", 10, "Maximum number of results")

	// Attachment download flags
	gmailAttachmentDownloadCmd.Flags().StringVar(&gmailAttachmentDownloadOutput, "output", "", "Output file path (default: cache directory)")

	// Add attachment subcommands
	gmailAttachmentCmd.AddCommand(gmailAttachmentDownloadCmd)

	// Add subcommands
	gmailCmd.AddCommand(gmailListCmd)
	gmailCmd.AddCommand(gmailGetCmd)
	gmailCmd.AddCommand(gmailSendCmd)
	gmailCmd.AddCommand(gmailReplyCmd)
	gmailCmd.AddCommand(gmailSearchCmd)
	gmailCmd.AddCommand(gmailLabelsCmd)
	gmailCmd.AddCommand(gmailAttachmentCmd)
}
