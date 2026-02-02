package gmail

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"

	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

// Client wraps the Gmail API service
type Client struct {
	service *gmail.Service
	userID  string
}

// NewClient creates a new Gmail client
func NewClient(ctx context.Context, httpClient *http.Client) (*Client, error) {
	service, err := gmail.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gmail service: %w", err)
	}

	return &Client{
		service: service,
		userID:  "me",
	}, nil
}

// BodyFormatOption controls how email body content is extracted and formatted
type BodyFormatOption string

const (
	// BodyFormatAuto prefers HTML converted to Markdown, falls back to plain text
	BodyFormatAuto BodyFormatOption = "auto"
	// BodyFormatMarkdown converts HTML to Markdown (error if no HTML)
	BodyFormatMarkdown BodyFormatOption = "markdown"
	// BodyFormatText returns plain text (strips HTML tags if only HTML exists)
	BodyFormatText BodyFormatOption = "text"
	// BodyFormatHTML returns raw HTML content
	BodyFormatHTML BodyFormatOption = "html"
)

// Attachment represents an email attachment
type Attachment struct {
	Index        int    `json:"index"`
	Filename     string `json:"filename"`
	MimeType     string `json:"mimeType"`
	Size         int64  `json:"size"`
	AttachmentID string `json:"attachmentId"`
	IsInline     bool   `json:"isInline"`
	ContentID    string `json:"contentId,omitempty"`
}

// Message represents a simplified email message
type Message struct {
	ID          string       `json:"id"`
	ThreadID    string       `json:"threadId"`
	Subject     string       `json:"subject"`
	From        string       `json:"from"`
	To          []string     `json:"to"`
	Date        string       `json:"date"`
	Snippet     string       `json:"snippet"`
	Labels      []string     `json:"labels"`
	Body        string       `json:"body,omitempty"`
	BodyFormat  string       `json:"bodyFormat,omitempty"` // "markdown", "text", or "html"
	IsUnread    bool         `json:"isUnread"`
	Attachments []Attachment `json:"attachments"`
}

// Label represents a Gmail label
type Label struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// ListOptions contains options for listing messages
type ListOptions struct {
	Query      string
	LabelIDs   []string
	MaxResults int64
	PageToken  string
	UnreadOnly bool
}

// ListMessages lists Gmail messages
func (c *Client) ListMessages(ctx context.Context, opts ListOptions) ([]*Message, string, error) {
	call := c.service.Users.Messages.List(c.userID)

	// Build query
	query := opts.Query
	if opts.UnreadOnly {
		if query != "" {
			query += " "
		}
		query += "is:unread"
	}
	if query != "" {
		call = call.Q(query)
	}

	if len(opts.LabelIDs) > 0 {
		call = call.LabelIds(opts.LabelIDs...)
	}

	if opts.MaxResults > 0 {
		call = call.MaxResults(opts.MaxResults)
	}

	if opts.PageToken != "" {
		call = call.PageToken(opts.PageToken)
	}

	resp, err := call.Context(ctx).Do()
	if err != nil {
		return nil, "", fmt.Errorf("failed to list messages: %w", err)
	}

	messages := make([]*Message, 0, len(resp.Messages))
	for _, m := range resp.Messages {
		msg, err := c.GetMessage(ctx, m.Id, "metadata")
		if err != nil {
			continue
		}
		messages = append(messages, msg)
	}

	return messages, resp.NextPageToken, nil
}

// GetMessage retrieves a single message
func (c *Client) GetMessage(ctx context.Context, id, format string) (*Message, error) {
	return c.GetMessageWithBodyFormat(ctx, id, format, BodyFormatAuto)
}

// GetMessageWithBodyFormat retrieves a single message with specified body format
func (c *Client) GetMessageWithBodyFormat(ctx context.Context, id, format string, bodyFormat BodyFormatOption) (*Message, error) {
	// Valid formats: "minimal", "full", "raw", "metadata"
	gmailFormat := "metadata"
	switch format {
	case "full":
		gmailFormat = "full"
	case "minimal":
		gmailFormat = "minimal"
	case "raw":
		gmailFormat = "raw"
	}

	msg, err := c.service.Users.Messages.Get(c.userID, id).Format(gmailFormat).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get message: %w", err)
	}

	return parseMessageWithBodyFormat(msg, bodyFormat), nil
}

// SendMessage sends a new email
func (c *Client) SendMessage(ctx context.Context, to []string, subject, body string) (*Message, error) {
	raw := fmt.Sprintf("To: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s",
		strings.Join(to, ", "), subject, body)

	msg := &gmail.Message{
		Raw: base64.URLEncoding.EncodeToString([]byte(raw)),
	}

	sent, err := c.service.Users.Messages.Send(c.userID, msg).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to send message: %w", err)
	}

	return c.GetMessage(ctx, sent.Id, "metadata")
}

// ReplyToMessage replies to an existing message
func (c *Client) ReplyToMessage(ctx context.Context, messageID, body string, replyAll bool) (*Message, error) {
	// Get original message
	original, err := c.service.Users.Messages.Get(c.userID, messageID).Format("full").Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get original message: %w", err)
	}

	// Extract headers
	var to, subject, messageIDHeader, references string
	var allRecipients []string
	for _, h := range original.Payload.Headers {
		switch h.Name {
		case "From":
			to = h.Value
			allRecipients = append(allRecipients, h.Value)
		case "To":
			if replyAll {
				allRecipients = append(allRecipients, h.Value)
			}
		case "Cc":
			if replyAll {
				allRecipients = append(allRecipients, h.Value)
			}
		case "Subject":
			subject = h.Value
			if !strings.HasPrefix(strings.ToLower(subject), "re:") {
				subject = "Re: " + subject
			}
		case "Message-ID":
			messageIDHeader = h.Value
		case "References":
			references = h.Value
		}
	}

	recipients := to
	if replyAll {
		recipients = strings.Join(allRecipients, ", ")
	}

	// Build References header
	if references != "" {
		references = references + " " + messageIDHeader
	} else {
		references = messageIDHeader
	}

	raw := fmt.Sprintf("To: %s\r\nSubject: %s\r\nIn-Reply-To: %s\r\nReferences: %s\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s",
		recipients, subject, messageIDHeader, references, body)

	msg := &gmail.Message{
		Raw:      base64.URLEncoding.EncodeToString([]byte(raw)),
		ThreadId: original.ThreadId,
	}

	sent, err := c.service.Users.Messages.Send(c.userID, msg).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to send reply: %w", err)
	}

	return c.GetMessage(ctx, sent.Id, "metadata")
}

// ListLabels lists all Gmail labels
func (c *Client) ListLabels(ctx context.Context) ([]*Label, error) {
	resp, err := c.service.Users.Labels.List(c.userID).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to list labels: %w", err)
	}

	labels := make([]*Label, len(resp.Labels))
	for i, l := range resp.Labels {
		labels[i] = &Label{
			ID:   l.Id,
			Name: l.Name,
			Type: l.Type,
		}
	}

	return labels, nil
}

// SearchMessages searches for messages
func (c *Client) SearchMessages(ctx context.Context, query string, maxResults int64) ([]*Message, error) {
	msgs, _, err := c.ListMessages(ctx, ListOptions{
		Query:      query,
		MaxResults: maxResults,
	})
	return msgs, err
}

func parseMessage(msg *gmail.Message) *Message {
	return parseMessageWithBodyFormat(msg, BodyFormatAuto)
}

func parseMessageWithBodyFormat(msg *gmail.Message, bodyFormat BodyFormatOption) *Message {
	m := &Message{
		ID:          msg.Id,
		ThreadID:    msg.ThreadId,
		Snippet:     msg.Snippet,
		Labels:      msg.LabelIds,
		Attachments: []Attachment{}, // Initialize to empty slice, not nil
	}

	// Check if unread
	for _, label := range msg.LabelIds {
		if label == "UNREAD" {
			m.IsUnread = true
			break
		}
	}

	if msg.Payload != nil {
		for _, h := range msg.Payload.Headers {
			switch h.Name {
			case "Subject":
				m.Subject = h.Value
			case "From":
				m.From = h.Value
			case "To":
				m.To = strings.Split(h.Value, ", ")
			case "Date":
				m.Date = h.Value
			}
		}

		// Extract attachments first (needed for CID replacement)
		index := 0
		m.Attachments = extractAttachments(msg.Payload, &index)

		// Extract body with format preference
		m.Body, m.BodyFormat = extractBodyWithFormat(msg.Payload, m.Attachments, bodyFormat)
	}

	return m
}

// extractBodyParts recursively finds text/plain and text/html parts from MIME structure
func extractBodyParts(payload *gmail.MessagePart) (textPart, htmlPart string) {
	// Check if this part itself has content
	if payload.Body != nil && payload.Body.Data != "" {
		data, err := base64.URLEncoding.DecodeString(payload.Body.Data)
		if err == nil {
			content := string(data)
			switch payload.MimeType {
			case "text/plain":
				if textPart == "" {
					textPart = content
				}
			case "text/html":
				if htmlPart == "" {
					htmlPart = content
				}
			}
		}
	}

	// Check direct parts for text/plain and text/html
	for _, part := range payload.Parts {
		if part.Body != nil && part.Body.Data != "" {
			data, err := base64.URLEncoding.DecodeString(part.Body.Data)
			if err == nil {
				content := string(data)
				switch part.MimeType {
				case "text/plain":
					if textPart == "" {
						textPart = content
					}
				case "text/html":
					if htmlPart == "" {
						htmlPart = content
					}
				}
			}
		}
	}

	// Recursively check nested parts (for multipart/alternative, multipart/related, etc.)
	for _, part := range payload.Parts {
		nestedText, nestedHTML := extractBodyParts(part)
		if textPart == "" && nestedText != "" {
			textPart = nestedText
		}
		if htmlPart == "" && nestedHTML != "" {
			htmlPart = nestedHTML
		}
	}

	return textPart, htmlPart
}

// extractBodyWithFormat extracts body content based on format preference
func extractBodyWithFormat(payload *gmail.MessagePart, attachments []Attachment, format BodyFormatOption) (body, bodyFormat string) {
	textPart, htmlPart := extractBodyParts(payload)

	switch format {
	case BodyFormatHTML:
		// Return raw HTML
		if htmlPart != "" {
			return htmlPart, "html"
		}
		// Fallback to text if no HTML
		return textPart, "text"

	case BodyFormatText:
		// Return plain text, strip HTML if necessary
		if textPart != "" {
			return textPart, "text"
		}
		if htmlPart != "" {
			return stripHTMLTags(htmlPart), "text"
		}
		return "", "text"

	case BodyFormatMarkdown:
		// Convert HTML to Markdown
		if htmlPart != "" {
			converter := NewHTMLConverter(attachments)
			markdown, err := converter.Convert(htmlPart)
			if err != nil {
				// Fallback to text on conversion error
				if textPart != "" {
					return textPart, "text"
				}
				return stripHTMLTags(htmlPart), "text"
			}
			return markdown, "markdown"
		}
		// If no HTML, return text
		return textPart, "text"

	case BodyFormatAuto:
		fallthrough
	default:
		// Auto: prefer HTML→Markdown, fallback to text
		if htmlPart != "" {
			converter := NewHTMLConverter(attachments)
			markdown, err := converter.Convert(htmlPart)
			if err != nil {
				// Fallback to text on conversion error
				if textPart != "" {
					return textPart, "text"
				}
				return stripHTMLTags(htmlPart), "text"
			}
			return markdown, "markdown"
		}
		// No HTML available, use plain text
		return textPart, "text"
	}
}

// extractBody is kept for backward compatibility (used by ListMessages)
func extractBody(payload *gmail.MessagePart) string {
	body, _ := extractBodyWithFormat(payload, nil, BodyFormatAuto)
	return body
}

// extractAttachments recursively extracts attachment info from MIME parts
func extractAttachments(payload *gmail.MessagePart, index *int) []Attachment {
	var attachments []Attachment

	// Check if this part is an attachment
	if payload.Body != nil && payload.Body.AttachmentId != "" {
		*index++
		att := Attachment{
			Index:        *index,
			Filename:     payload.Filename,
			MimeType:     payload.MimeType,
			Size:         payload.Body.Size,
			AttachmentID: payload.Body.AttachmentId,
		}

		// Check for Content-ID header to determine if inline
		for _, h := range payload.Headers {
			if strings.EqualFold(h.Name, "Content-ID") {
				att.IsInline = true
				att.ContentID = h.Value
				break
			}
		}

		// If filename is empty but has Content-ID, try to generate a name
		if att.Filename == "" && att.ContentID != "" {
			// Extract extension from mime type
			ext := ""
			if strings.HasPrefix(att.MimeType, "image/") {
				ext = "." + strings.TrimPrefix(att.MimeType, "image/")
			}
			att.Filename = fmt.Sprintf("inline-%d%s", *index, ext)
		}

		attachments = append(attachments, att)
	}

	// Recursively check nested parts
	for _, part := range payload.Parts {
		attachments = append(attachments, extractAttachments(part, index)...)
	}

	return attachments
}

// DownloadAttachment downloads an attachment and returns the decoded bytes
func (c *Client) DownloadAttachment(ctx context.Context, messageID, attachmentID string) ([]byte, error) {
	att, err := c.service.Users.Messages.Attachments.Get(c.userID, messageID, attachmentID).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to download attachment: %w", err)
	}

	data, err := base64.URLEncoding.DecodeString(att.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to decode attachment data: %w", err)
	}

	return data, nil
}

// GetAttachmentByIndex returns attachment info by 1-based index
func (c *Client) GetAttachmentByIndex(ctx context.Context, messageID string, index int) (*Attachment, error) {
	msg, err := c.GetMessage(ctx, messageID, "full")
	if err != nil {
		return nil, err
	}

	if len(msg.Attachments) == 0 {
		return nil, fmt.Errorf("message has no attachments")
	}

	if index < 1 || index > len(msg.Attachments) {
		return nil, fmt.Errorf("attachment index %d out of range (1-%d)", index, len(msg.Attachments))
	}

	return &msg.Attachments[index-1], nil
}
