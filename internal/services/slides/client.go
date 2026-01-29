package slides

import (
	"context"
	"fmt"
	"net/http"

	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
	"google.golang.org/api/slides/v1"
)

// Client wraps the Google Slides API service
type Client struct {
	slidesService *slides.Service
	driveService  *drive.Service
}

// NewClient creates a new Slides client
func NewClient(ctx context.Context, httpClient *http.Client) (*Client, error) {
	slidesService, err := slides.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create Slides service: %w", err)
	}

	driveService, err := drive.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create Drive service: %w", err)
	}

	return &Client{
		slidesService: slidesService,
		driveService:  driveService,
	}, nil
}

// Presentation represents a simplified presentation
type Presentation struct {
	ID           string       `json:"id"`
	Title        string       `json:"title"`
	SlideCount   int          `json:"slideCount"`
	Slides       []*SlideInfo `json:"slides,omitempty"`
	WebViewLink  string       `json:"webViewLink,omitempty"`
	ModifiedTime string       `json:"modifiedTime,omitempty"`
}

// SlideInfo represents basic slide information
type SlideInfo struct {
	ID         string `json:"id"`
	Index      int    `json:"index"`
	LayoutName string `json:"layoutName,omitempty"`
}

// PresentationListItem represents a presentation in a list
type PresentationListItem struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	ModifiedTime string `json:"modifiedTime,omitempty"`
	WebViewLink  string `json:"webViewLink,omitempty"`
}

// ListPresentations lists Google Slides presentations
func (c *Client) ListPresentations(ctx context.Context, maxResults int64) ([]*PresentationListItem, string, error) {
	call := c.driveService.Files.List().
		Q("mimeType='application/vnd.google-apps.presentation' and trashed=false").
		Fields("nextPageToken, files(id, name, modifiedTime, webViewLink)").
		OrderBy("modifiedTime desc")

	if maxResults > 0 {
		call = call.PageSize(maxResults)
	}

	resp, err := call.Context(ctx).Do()
	if err != nil {
		return nil, "", fmt.Errorf("failed to list presentations: %w", err)
	}

	presentations := make([]*PresentationListItem, len(resp.Files))
	for i, f := range resp.Files {
		presentations[i] = &PresentationListItem{
			ID:           f.Id,
			Name:         f.Name,
			ModifiedTime: f.ModifiedTime,
			WebViewLink:  f.WebViewLink,
		}
	}

	return presentations, resp.NextPageToken, nil
}

// GetPresentation retrieves presentation details
func (c *Client) GetPresentation(ctx context.Context, presentationID string) (*Presentation, error) {
	pres, err := c.slidesService.Presentations.Get(presentationID).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get presentation: %w", err)
	}

	slideInfos := make([]*SlideInfo, len(pres.Slides))
	for i, s := range pres.Slides {
		layoutName := ""
		if s.SlideProperties != nil && s.SlideProperties.LayoutObjectId != "" {
			layoutName = s.SlideProperties.LayoutObjectId
		}
		slideInfos[i] = &SlideInfo{
			ID:         s.ObjectId,
			Index:      i,
			LayoutName: layoutName,
		}
	}

	result := &Presentation{
		ID:         pres.PresentationId,
		Title:      pres.Title,
		SlideCount: len(pres.Slides),
		Slides:     slideInfos,
	}

	// Get additional metadata from Drive
	file, err := c.driveService.Files.Get(presentationID).Fields("modifiedTime, webViewLink").Context(ctx).Do()
	if err == nil {
		result.ModifiedTime = file.ModifiedTime
		result.WebViewLink = file.WebViewLink
	}

	return result, nil
}

// CreatePresentation creates a new presentation
func (c *Client) CreatePresentation(ctx context.Context, title string) (*Presentation, error) {
	pres := &slides.Presentation{
		Title: title,
	}

	created, err := c.slidesService.Presentations.Create(pres).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to create presentation: %w", err)
	}

	return c.GetPresentation(ctx, created.PresentationId)
}

// AddSlide adds a new slide to a presentation
func (c *Client) AddSlide(ctx context.Context, presentationID, layout string) (*SlideInfo, error) {
	// Get predefined layout ID if specified
	var layoutID string
	if layout != "" {
		layoutID = getLayoutID(layout)
	}

	requests := []*slides.Request{
		{
			CreateSlide: &slides.CreateSlideRequest{
				SlideLayoutReference: &slides.LayoutReference{
					PredefinedLayout: layoutID,
				},
			},
		},
	}

	resp, err := c.slidesService.Presentations.BatchUpdate(presentationID, &slides.BatchUpdatePresentationRequest{
		Requests: requests,
	}).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to add slide: %w", err)
	}

	// Get the created slide ID from response
	if len(resp.Replies) > 0 && resp.Replies[0].CreateSlide != nil {
		slideID := resp.Replies[0].CreateSlide.ObjectId

		// Get presentation to find slide index
		pres, err := c.GetPresentation(ctx, presentationID)
		if err == nil {
			for _, s := range pres.Slides {
				if s.ID == slideID {
					return s, nil
				}
			}
		}

		return &SlideInfo{
			ID: slideID,
		}, nil
	}

	return nil, fmt.Errorf("failed to get created slide info")
}

// getLayoutID maps layout names to predefined layout IDs
func getLayoutID(layout string) string {
	layoutMap := map[string]string{
		"blank":           "BLANK",
		"title":           "TITLE",
		"title-body":      "TITLE_AND_BODY",
		"title-two-cols":  "TITLE_AND_TWO_COLUMNS",
		"title-only":      "TITLE_ONLY",
		"section":         "SECTION_HEADER",
		"section-title":   "SECTION_TITLE_AND_DESCRIPTION",
		"one-column":      "ONE_COLUMN_TEXT",
		"main-point":      "MAIN_POINT",
		"big-number":      "BIG_NUMBER",
		"caption":         "CAPTION_ONLY",
	}

	if id, ok := layoutMap[layout]; ok {
		return id
	}
	return layout // Return as-is if not found (might be a valid layout ID)
}

// GetSlideLayouts returns available predefined layouts
func GetSlideLayouts() []string {
	return []string{
		"blank",
		"title",
		"title-body",
		"title-two-cols",
		"title-only",
		"section",
		"section-title",
		"one-column",
		"main-point",
		"big-number",
		"caption",
	}
}
