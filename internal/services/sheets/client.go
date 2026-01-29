package sheets

import (
	"context"
	"fmt"
	"net/http"

	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

// Client wraps the Google Sheets API service
type Client struct {
	sheetsService *sheets.Service
	driveService  *drive.Service
}

// NewClient creates a new Sheets client
func NewClient(ctx context.Context, httpClient *http.Client) (*Client, error) {
	sheetsService, err := sheets.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create Sheets service: %w", err)
	}

	driveService, err := drive.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create Drive service: %w", err)
	}

	return &Client{
		sheetsService: sheetsService,
		driveService:  driveService,
	}, nil
}

// Spreadsheet represents a simplified spreadsheet
type Spreadsheet struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Sheets       []string `json:"sheets,omitempty"`
	WebViewLink  string   `json:"webViewLink,omitempty"`
	ModifiedTime string   `json:"modifiedTime,omitempty"`
}

// SpreadsheetListItem represents a spreadsheet in a list
type SpreadsheetListItem struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	ModifiedTime string `json:"modifiedTime,omitempty"`
	WebViewLink  string `json:"webViewLink,omitempty"`
}

// SheetData represents data from a sheet range
type SheetData struct {
	Range  string          `json:"range"`
	Values [][]interface{} `json:"values"`
}

// ListSpreadsheets lists Google Sheets
func (c *Client) ListSpreadsheets(ctx context.Context, maxResults int64) ([]*SpreadsheetListItem, string, error) {
	call := c.driveService.Files.List().
		Q("mimeType='application/vnd.google-apps.spreadsheet' and trashed=false").
		Fields("nextPageToken, files(id, name, modifiedTime, webViewLink)").
		OrderBy("modifiedTime desc")

	if maxResults > 0 {
		call = call.PageSize(maxResults)
	}

	resp, err := call.Context(ctx).Do()
	if err != nil {
		return nil, "", fmt.Errorf("failed to list spreadsheets: %w", err)
	}

	spreadsheets := make([]*SpreadsheetListItem, len(resp.Files))
	for i, f := range resp.Files {
		spreadsheets[i] = &SpreadsheetListItem{
			ID:           f.Id,
			Name:         f.Name,
			ModifiedTime: f.ModifiedTime,
			WebViewLink:  f.WebViewLink,
		}
	}

	return spreadsheets, resp.NextPageToken, nil
}

// GetSpreadsheet retrieves spreadsheet metadata
func (c *Client) GetSpreadsheet(ctx context.Context, spreadsheetID string) (*Spreadsheet, error) {
	ss, err := c.sheetsService.Spreadsheets.Get(spreadsheetID).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get spreadsheet: %w", err)
	}

	sheetNames := make([]string, len(ss.Sheets))
	for i, s := range ss.Sheets {
		sheetNames[i] = s.Properties.Title
	}

	result := &Spreadsheet{
		ID:     ss.SpreadsheetId,
		Title:  ss.Properties.Title,
		Sheets: sheetNames,
	}

	// Get additional metadata from Drive
	file, err := c.driveService.Files.Get(spreadsheetID).Fields("modifiedTime, webViewLink").Context(ctx).Do()
	if err == nil {
		result.ModifiedTime = file.ModifiedTime
		result.WebViewLink = file.WebViewLink
	}

	return result, nil
}

// ReadRange reads data from a specified range
func (c *Client) ReadRange(ctx context.Context, spreadsheetID, rangeSpec string) (*SheetData, error) {
	resp, err := c.sheetsService.Spreadsheets.Values.Get(spreadsheetID, rangeSpec).
		ValueRenderOption("FORMATTED_VALUE").
		Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to read range: %w", err)
	}

	return &SheetData{
		Range:  resp.Range,
		Values: resp.Values,
	}, nil
}

// WriteRange writes data to a specified range
func (c *Client) WriteRange(ctx context.Context, spreadsheetID, rangeSpec string, values [][]interface{}) error {
	valueRange := &sheets.ValueRange{
		Values: values,
	}

	_, err := c.sheetsService.Spreadsheets.Values.Update(spreadsheetID, rangeSpec, valueRange).
		ValueInputOption("USER_ENTERED").
		Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("failed to write range: %w", err)
	}

	return nil
}

// AppendRows appends rows to a sheet
func (c *Client) AppendRows(ctx context.Context, spreadsheetID, rangeSpec string, values [][]interface{}) error {
	valueRange := &sheets.ValueRange{
		Values: values,
	}

	_, err := c.sheetsService.Spreadsheets.Values.Append(spreadsheetID, rangeSpec, valueRange).
		ValueInputOption("USER_ENTERED").
		InsertDataOption("INSERT_ROWS").
		Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("failed to append rows: %w", err)
	}

	return nil
}

// CreateSpreadsheet creates a new spreadsheet
func (c *Client) CreateSpreadsheet(ctx context.Context, title string) (*Spreadsheet, error) {
	ss := &sheets.Spreadsheet{
		Properties: &sheets.SpreadsheetProperties{
			Title: title,
		},
	}

	created, err := c.sheetsService.Spreadsheets.Create(ss).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to create spreadsheet: %w", err)
	}

	return c.GetSpreadsheet(ctx, created.SpreadsheetId)
}

// GetSheetNames returns all sheet names in a spreadsheet
func (c *Client) GetSheetNames(ctx context.Context, spreadsheetID string) ([]string, error) {
	ss, err := c.sheetsService.Spreadsheets.Get(spreadsheetID).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get spreadsheet: %w", err)
	}

	names := make([]string, len(ss.Sheets))
	for i, s := range ss.Sheets {
		names[i] = s.Properties.Title
	}

	return names, nil
}
