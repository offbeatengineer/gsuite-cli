package docs

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"google.golang.org/api/docs/v1"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

// Client wraps the Google Docs API service
type Client struct {
	docsService  *docs.Service
	driveService *drive.Service
}

// NewClient creates a new Docs client
func NewClient(ctx context.Context, httpClient *http.Client) (*Client, error) {
	docsService, err := docs.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create Docs service: %w", err)
	}

	driveService, err := drive.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create Drive service: %w", err)
	}

	return &Client{
		docsService:  docsService,
		driveService: driveService,
	}, nil
}

// Document represents a simplified Google Doc
type Document struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Content      string `json:"content,omitempty"`
	RevisionID   string `json:"revisionId,omitempty"`
	ModifiedTime string `json:"modifiedTime,omitempty"`
	WebViewLink  string `json:"webViewLink,omitempty"`
}

// DocumentListItem represents a doc in a list
type DocumentListItem struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	ModifiedTime string `json:"modifiedTime,omitempty"`
	WebViewLink  string `json:"webViewLink,omitempty"`
}

// ListDocuments lists Google Docs
func (c *Client) ListDocuments(ctx context.Context, maxResults int64) ([]*DocumentListItem, string, error) {
	call := c.driveService.Files.List().
		Q("mimeType='application/vnd.google-apps.document' and trashed=false").
		Fields("nextPageToken, files(id, name, modifiedTime, webViewLink)").
		OrderBy("modifiedTime desc")

	if maxResults > 0 {
		call = call.PageSize(maxResults)
	}

	resp, err := call.Context(ctx).Do()
	if err != nil {
		return nil, "", fmt.Errorf("failed to list documents: %w", err)
	}

	docs := make([]*DocumentListItem, len(resp.Files))
	for i, f := range resp.Files {
		docs[i] = &DocumentListItem{
			ID:           f.Id,
			Name:         f.Name,
			ModifiedTime: f.ModifiedTime,
			WebViewLink:  f.WebViewLink,
		}
	}

	return docs, resp.NextPageToken, nil
}

// GetDocument retrieves a document
func (c *Client) GetDocument(ctx context.Context, docID string, includeContent bool) (*Document, error) {
	doc, err := c.docsService.Documents.Get(docID).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get document: %w", err)
	}

	result := &Document{
		ID:         doc.DocumentId,
		Title:      doc.Title,
		RevisionID: doc.RevisionId,
	}

	if includeContent && doc.Body != nil {
		result.Content = extractTextContent(doc.Body.Content)
	}

	// Get additional metadata from Drive
	file, err := c.driveService.Files.Get(docID).Fields("modifiedTime, webViewLink").Context(ctx).Do()
	if err == nil {
		result.ModifiedTime = file.ModifiedTime
		result.WebViewLink = file.WebViewLink
	}

	return result, nil
}

// CreateDocument creates a new Google Doc
func (c *Client) CreateDocument(ctx context.Context, title, content string) (*Document, error) {
	doc := &docs.Document{
		Title: title,
	}

	created, err := c.docsService.Documents.Create(doc).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to create document: %w", err)
	}

	// If content is provided, add it
	if content != "" {
		requests := []*docs.Request{
			{
				InsertText: &docs.InsertTextRequest{
					Text: content,
					Location: &docs.Location{
						Index: 1,
					},
				},
			},
		}

		_, err = c.docsService.Documents.BatchUpdate(created.DocumentId, &docs.BatchUpdateDocumentRequest{
			Requests: requests,
		}).Context(ctx).Do()
		if err != nil {
			return nil, fmt.Errorf("failed to add content: %w", err)
		}
	}

	return c.GetDocument(ctx, created.DocumentId, false)
}

// AppendText appends text to a document
func (c *Client) AppendText(ctx context.Context, docID, text string) error {
	// Get document to find end index
	doc, err := c.docsService.Documents.Get(docID).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("failed to get document: %w", err)
	}

	// Calculate end of document index
	endIndex := int64(1)
	if doc.Body != nil && len(doc.Body.Content) > 0 {
		lastElement := doc.Body.Content[len(doc.Body.Content)-1]
		endIndex = lastElement.EndIndex - 1
	}

	requests := []*docs.Request{
		{
			InsertText: &docs.InsertTextRequest{
				Text: "\n" + text,
				Location: &docs.Location{
					Index: endIndex,
				},
			},
		},
	}

	_, err = c.docsService.Documents.BatchUpdate(docID, &docs.BatchUpdateDocumentRequest{
		Requests: requests,
	}).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("failed to append text: %w", err)
	}

	return nil
}

// extractTextContent extracts plain text from document content
func extractTextContent(content []*docs.StructuralElement) string {
	var sb strings.Builder

	for _, elem := range content {
		if elem.Paragraph != nil {
			for _, e := range elem.Paragraph.Elements {
				if e.TextRun != nil {
					sb.WriteString(e.TextRun.Content)
				}
			}
		}
		if elem.Table != nil {
			for _, row := range elem.Table.TableRows {
				for _, cell := range row.TableCells {
					sb.WriteString(extractTextContent(cell.Content))
					sb.WriteString("\t")
				}
				sb.WriteString("\n")
			}
		}
	}

	return sb.String()
}

// GetDocumentAsMarkdown converts document content to markdown
func (c *Client) GetDocumentAsMarkdown(ctx context.Context, docID string) (string, error) {
	doc, err := c.docsService.Documents.Get(docID).Context(ctx).Do()
	if err != nil {
		return "", fmt.Errorf("failed to get document: %w", err)
	}

	if doc.Body == nil {
		return "", nil
	}

	return convertToMarkdown(doc.Body.Content), nil
}

// convertToMarkdown converts document content to markdown format
func convertToMarkdown(content []*docs.StructuralElement) string {
	var sb strings.Builder

	for _, elem := range content {
		if elem.Paragraph != nil {
			para := elem.Paragraph

			// Handle headings
			if para.ParagraphStyle != nil {
				switch para.ParagraphStyle.NamedStyleType {
				case "HEADING_1":
					sb.WriteString("# ")
				case "HEADING_2":
					sb.WriteString("## ")
				case "HEADING_3":
					sb.WriteString("### ")
				case "HEADING_4":
					sb.WriteString("#### ")
				case "HEADING_5":
					sb.WriteString("##### ")
				case "HEADING_6":
					sb.WriteString("###### ")
				}
			}

			// Handle bullet points
			if para.Bullet != nil {
				level := para.Bullet.NestingLevel
				for i := int64(0); i < level; i++ {
					sb.WriteString("  ")
				}
				sb.WriteString("- ")
			}

			for _, e := range para.Elements {
				if e.TextRun != nil {
					text := e.TextRun.Content
					style := e.TextRun.TextStyle

					if style != nil {
						if style.Bold {
							text = "**" + strings.TrimSpace(text) + "**"
							if strings.HasSuffix(e.TextRun.Content, " ") {
								text += " "
							}
						}
						if style.Italic {
							text = "*" + strings.TrimSpace(text) + "*"
							if strings.HasSuffix(e.TextRun.Content, " ") {
								text += " "
							}
						}
						if style.Link != nil && style.Link.Url != "" {
							text = "[" + strings.TrimSpace(text) + "](" + style.Link.Url + ")"
						}
					}

					sb.WriteString(text)
				}
			}
		}
	}

	return sb.String()
}
