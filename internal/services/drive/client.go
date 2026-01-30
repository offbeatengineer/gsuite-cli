package drive

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

// Client wraps the Google Drive API service
type Client struct {
	service    *drive.Service
	httpClient *http.Client
}

// NewClient creates a new Drive client
func NewClient(ctx context.Context, httpClient *http.Client) (*Client, error) {
	service, err := drive.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create Drive service: %w", err)
	}

	return &Client{
		service:    service,
		httpClient: httpClient,
	}, nil
}

// File represents a simplified Drive file
type File struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	MimeType     string `json:"mimeType"`
	Size         int64  `json:"size,omitempty"`
	CreatedTime  string `json:"createdTime,omitempty"`
	ModifiedTime string `json:"modifiedTime,omitempty"`
	WebViewLink  string `json:"webViewLink,omitempty"`
	Parents      []string `json:"parents,omitempty"`
}

// ListOptions contains options for listing files
type ListOptions struct {
	FolderID   string
	Query      string
	MimeType   string
	MaxResults int64
	PageToken  string
}

// ListFiles lists files in Drive
func (c *Client) ListFiles(ctx context.Context, opts ListOptions) ([]*File, string, error) {
	call := c.service.Files.List().
		Fields("nextPageToken, files(id, name, mimeType, size, createdTime, modifiedTime, webViewLink, parents)")

	// Build query
	var queryParts []string
	if opts.FolderID != "" {
		queryParts = append(queryParts, fmt.Sprintf("'%s' in parents", opts.FolderID))
	}
	if opts.MimeType != "" {
		queryParts = append(queryParts, fmt.Sprintf("mimeType='%s'", opts.MimeType))
	}
	if opts.Query != "" {
		queryParts = append(queryParts, opts.Query)
	}
	// Exclude trashed files
	queryParts = append(queryParts, "trashed=false")

	if len(queryParts) > 0 {
		query := ""
		for i, p := range queryParts {
			if i > 0 {
				query += " and "
			}
			query += p
		}
		call = call.Q(query)
	}

	if opts.MaxResults > 0 {
		call = call.PageSize(opts.MaxResults)
	}

	if opts.PageToken != "" {
		call = call.PageToken(opts.PageToken)
	}

	resp, err := call.Context(ctx).Do()
	if err != nil {
		return nil, "", fmt.Errorf("failed to list files: %w", err)
	}

	files := make([]*File, len(resp.Files))
	for i, f := range resp.Files {
		files[i] = &File{
			ID:           f.Id,
			Name:         f.Name,
			MimeType:     f.MimeType,
			Size:         f.Size,
			CreatedTime:  f.CreatedTime,
			ModifiedTime: f.ModifiedTime,
			WebViewLink:  f.WebViewLink,
			Parents:      f.Parents,
		}
	}

	return files, resp.NextPageToken, nil
}

// GetFile retrieves file metadata
func (c *Client) GetFile(ctx context.Context, fileID string) (*File, error) {
	f, err := c.service.Files.Get(fileID).
		Fields("id, name, mimeType, size, createdTime, modifiedTime, webViewLink, parents").
		Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get file: %w", err)
	}

	return &File{
		ID:           f.Id,
		Name:         f.Name,
		MimeType:     f.MimeType,
		Size:         f.Size,
		CreatedTime:  f.CreatedTime,
		ModifiedTime: f.ModifiedTime,
		WebViewLink:  f.WebViewLink,
		Parents:      f.Parents,
	}, nil
}

// DownloadFile downloads a file to the specified path
func (c *Client) DownloadFile(ctx context.Context, fileID, outputPath string) error {
	resp, err := c.service.Files.Get(fileID).Context(ctx).Download()
	if err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}
	defer resp.Body.Close()

	out, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// ExportFile exports a Google Workspace file to the specified format.
// Uses exportLinks to bypass the 10MB limit of the Files.Export API.
func (c *Client) ExportFile(ctx context.Context, fileID, mimeType, outputPath string) error {
	// Get file metadata with exportLinks
	file, err := c.service.Files.Get(fileID).
		Fields("exportLinks").
		Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("failed to get file metadata: %w", err)
	}

	// Find the export URL for the requested MIME type
	exportURL, ok := file.ExportLinks[mimeType]
	if !ok {
		return fmt.Errorf("export format not available for this file type")
	}

	// Download from the export URL using the authenticated HTTP client
	req, err := http.NewRequestWithContext(ctx, "GET", exportURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to download export: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("export failed with status: %s", resp.Status)
	}

	out, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// UploadFile uploads a file to Drive
func (c *Client) UploadFile(ctx context.Context, localPath, name, folderID string) (*File, error) {
	file, err := os.Open(localPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	if name == "" {
		name = filepath.Base(localPath)
	}

	driveFile := &drive.File{Name: name}
	if folderID != "" {
		driveFile.Parents = []string{folderID}
	}

	f, err := c.service.Files.Create(driveFile).
		Media(file).
		Fields("id, name, mimeType, size, createdTime, modifiedTime, webViewLink, parents").
		Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	return &File{
		ID:           f.Id,
		Name:         f.Name,
		MimeType:     f.MimeType,
		Size:         f.Size,
		CreatedTime:  f.CreatedTime,
		ModifiedTime: f.ModifiedTime,
		WebViewLink:  f.WebViewLink,
		Parents:      f.Parents,
	}, nil
}

// CreateFile creates a new Google Workspace file (doc, sheet, slide, folder)
func (c *Client) CreateFile(ctx context.Context, name, mimeType, folderID string) (*File, error) {
	driveFile := &drive.File{
		Name:     name,
		MimeType: mimeType,
	}
	if folderID != "" {
		driveFile.Parents = []string{folderID}
	}

	f, err := c.service.Files.Create(driveFile).
		Fields("id, name, mimeType, size, createdTime, modifiedTime, webViewLink, parents").
		Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}

	return &File{
		ID:           f.Id,
		Name:         f.Name,
		MimeType:     f.MimeType,
		Size:         f.Size,
		CreatedTime:  f.CreatedTime,
		ModifiedTime: f.ModifiedTime,
		WebViewLink:  f.WebViewLink,
		Parents:      f.Parents,
	}, nil
}

// ShareFile shares a file with the specified email
func (c *Client) ShareFile(ctx context.Context, fileID, email, role string) error {
	permission := &drive.Permission{
		Type:         "user",
		Role:         role,
		EmailAddress: email,
	}

	_, err := c.service.Permissions.Create(fileID, permission).
		SendNotificationEmail(true).
		Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("failed to share file: %w", err)
	}

	return nil
}

// DeleteFile deletes or trashes a file
func (c *Client) DeleteFile(ctx context.Context, fileID string, permanent bool) error {
	if permanent {
		err := c.service.Files.Delete(fileID).Context(ctx).Do()
		if err != nil {
			return fmt.Errorf("failed to delete file: %w", err)
		}
	} else {
		_, err := c.service.Files.Update(fileID, &drive.File{Trashed: true}).Context(ctx).Do()
		if err != nil {
			return fmt.Errorf("failed to trash file: %w", err)
		}
	}

	return nil
}

// MimeType constants
const (
	MimeTypeFolder       = "application/vnd.google-apps.folder"
	MimeTypeDoc          = "application/vnd.google-apps.document"
	MimeTypeSheet        = "application/vnd.google-apps.spreadsheet"
	MimeTypeSlide        = "application/vnd.google-apps.presentation"
	MimeTypePDF          = "application/pdf"
	MimeTypeDocx         = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	MimeTypeXlsx         = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	MimeTypePptx         = "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	MimeTypeCSV          = "text/csv"
	MimeTypePlainText    = "text/plain"
)

// GetMimeTypeForCreate returns the mime type for creating Google Workspace files
func GetMimeTypeForCreate(fileType string) string {
	switch fileType {
	case "doc", "document":
		return MimeTypeDoc
	case "sheet", "spreadsheet":
		return MimeTypeSheet
	case "slide", "presentation":
		return MimeTypeSlide
	case "folder":
		return MimeTypeFolder
	default:
		return ""
	}
}

// GetExportMimeType returns the mime type for exporting files
func GetExportMimeType(format string) string {
	switch format {
	case "pdf":
		return MimeTypePDF
	case "docx":
		return MimeTypeDocx
	case "xlsx":
		return MimeTypeXlsx
	case "pptx":
		return MimeTypePptx
	case "csv":
		return MimeTypeCSV
	case "txt":
		return MimeTypePlainText
	default:
		return ""
	}
}
