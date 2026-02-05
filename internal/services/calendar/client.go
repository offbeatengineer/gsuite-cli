package calendar

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

// Client wraps the Google Calendar API service
type Client struct {
	service *calendar.Service
}

// NewClient creates a new Calendar client
func NewClient(ctx context.Context, httpClient *http.Client) (*Client, error) {
	service, err := calendar.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create Calendar service: %w", err)
	}

	return &Client{service: service}, nil
}

// Calendar represents a simplified calendar
type Calendar struct {
	ID          string `json:"id"`
	Summary     string `json:"summary"`
	Description string `json:"description,omitempty"`
	Primary     bool   `json:"primary,omitempty"`
	TimeZone    string `json:"timeZone,omitempty"`
}

// Event represents a simplified calendar event
type Event struct {
	ID          string `json:"id"`
	CalendarID  string `json:"calendarId,omitempty"`
	Summary     string `json:"summary"`
	Description string `json:"description,omitempty"`
	Location    string `json:"location,omitempty"`
	Start       string `json:"start"`
	End         string `json:"end"`
	Status      string `json:"status,omitempty"`
	HTMLLink    string `json:"htmlLink,omitempty"`
	Created     string `json:"created,omitempty"`
	Updated     string `json:"updated,omitempty"`
	Organizer   string `json:"organizer,omitempty"`
	Attendees   []string `json:"attendees,omitempty"`
}

// ListEventsOptions contains options for listing events
type ListEventsOptions struct {
	CalendarID string
	TimeMin    time.Time
	TimeMax    time.Time
	MaxResults int64
	Query      string
	PageToken  string
}

// ListCalendars lists all calendars for the user
func (c *Client) ListCalendars(ctx context.Context) ([]*Calendar, error) {
	resp, err := c.service.CalendarList.List().Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to list calendars: %w", err)
	}

	calendars := make([]*Calendar, len(resp.Items))
	for i, cal := range resp.Items {
		calendars[i] = &Calendar{
			ID:          cal.Id,
			Summary:     cal.Summary,
			Description: cal.Description,
			Primary:     cal.Primary,
			TimeZone:    cal.TimeZone,
		}
	}

	return calendars, nil
}

// ListEvents lists events from a calendar
func (c *Client) ListEvents(ctx context.Context, opts ListEventsOptions) ([]*Event, string, error) {
	calendarID := opts.CalendarID
	if calendarID == "" {
		calendarID = "primary"
	}

	call := c.service.Events.List(calendarID).
		SingleEvents(true).
		OrderBy("startTime")

	if !opts.TimeMin.IsZero() {
		call = call.TimeMin(opts.TimeMin.Format(time.RFC3339))
	}
	if !opts.TimeMax.IsZero() {
		call = call.TimeMax(opts.TimeMax.Format(time.RFC3339))
	}
	if opts.MaxResults > 0 {
		call = call.MaxResults(opts.MaxResults)
	}
	if opts.Query != "" {
		call = call.Q(opts.Query)
	}
	if opts.PageToken != "" {
		call = call.PageToken(opts.PageToken)
	}

	resp, err := call.Context(ctx).Do()
	if err != nil {
		return nil, "", fmt.Errorf("failed to list events: %w", err)
	}

	events := make([]*Event, len(resp.Items))
	for i, evt := range resp.Items {
		events[i] = parseEvent(evt, calendarID)
	}

	return events, resp.NextPageToken, nil
}

// GetEvent retrieves a single event
func (c *Client) GetEvent(ctx context.Context, calendarID, eventID string) (*Event, error) {
	if calendarID == "" {
		calendarID = "primary"
	}

	evt, err := c.service.Events.Get(calendarID, eventID).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get event: %w", err)
	}

	return parseEvent(evt, calendarID), nil
}

// CreateEventOptions contains options for creating an event
type CreateEventOptions struct {
	CalendarID  string
	Summary     string
	Description string
	Location    string
	Start       time.Time
	End         time.Time
	Attendees   []string
}

// CreateEvent creates a new calendar event
func (c *Client) CreateEvent(ctx context.Context, opts CreateEventOptions) (*Event, error) {
	calendarID := opts.CalendarID
	if calendarID == "" {
		calendarID = "primary"
	}

	evt := &calendar.Event{
		Summary:     opts.Summary,
		Description: opts.Description,
		Location:    opts.Location,
		Start: &calendar.EventDateTime{
			DateTime: opts.Start.Format(time.RFC3339),
		},
		End: &calendar.EventDateTime{
			DateTime: opts.End.Format(time.RFC3339),
		},
	}

	// Add attendees if provided
	if len(opts.Attendees) > 0 {
		evt.Attendees = make([]*calendar.EventAttendee, len(opts.Attendees))
		for i, email := range opts.Attendees {
			evt.Attendees[i] = &calendar.EventAttendee{Email: email}
		}
	}

	created, err := c.service.Events.Insert(calendarID, evt).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to create event: %w", err)
	}

	return parseEvent(created, calendarID), nil
}

// UpdateEventOptions contains options for updating an event
type UpdateEventOptions struct {
	CalendarID  string
	EventID     string
	Summary     *string
	Description *string
	Location    *string
	Start       *time.Time
	End         *time.Time
	Attendees   *[]string
}

// UpdateEvent updates an existing calendar event
func (c *Client) UpdateEvent(ctx context.Context, opts UpdateEventOptions) (*Event, error) {
	calendarID := opts.CalendarID
	if calendarID == "" {
		calendarID = "primary"
	}

	// Get existing event
	existing, err := c.service.Events.Get(calendarID, opts.EventID).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get event: %w", err)
	}

	// Update fields if provided
	if opts.Summary != nil {
		existing.Summary = *opts.Summary
	}
	if opts.Description != nil {
		existing.Description = *opts.Description
	}
	if opts.Location != nil {
		existing.Location = *opts.Location
	}
	if opts.Start != nil {
		existing.Start.DateTime = opts.Start.Format(time.RFC3339)
	}
	if opts.End != nil {
		existing.End.DateTime = opts.End.Format(time.RFC3339)
	}
	if opts.Attendees != nil {
		existing.Attendees = make([]*calendar.EventAttendee, len(*opts.Attendees))
		for i, email := range *opts.Attendees {
			existing.Attendees[i] = &calendar.EventAttendee{Email: email}
		}
	}

	updated, err := c.service.Events.Update(calendarID, opts.EventID, existing).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to update event: %w", err)
	}

	return parseEvent(updated, calendarID), nil
}

// DeleteEvent deletes a calendar event
func (c *Client) DeleteEvent(ctx context.Context, calendarID, eventID string) error {
	if calendarID == "" {
		calendarID = "primary"
	}

	err := c.service.Events.Delete(calendarID, eventID).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("failed to delete event: %w", err)
	}

	return nil
}

func parseEvent(evt *calendar.Event, calendarID string) *Event {
	e := &Event{
		ID:          evt.Id,
		CalendarID:  calendarID,
		Summary:     evt.Summary,
		Description: evt.Description,
		Location:    evt.Location,
		Status:      evt.Status,
		HTMLLink:    evt.HtmlLink,
		Created:     evt.Created,
		Updated:     evt.Updated,
	}

	// Parse start time
	if evt.Start != nil {
		if evt.Start.DateTime != "" {
			e.Start = evt.Start.DateTime
		} else if evt.Start.Date != "" {
			e.Start = evt.Start.Date // All-day event
		}
	}

	// Parse end time
	if evt.End != nil {
		if evt.End.DateTime != "" {
			e.End = evt.End.DateTime
		} else if evt.End.Date != "" {
			e.End = evt.End.Date // All-day event
		}
	}

	// Parse organizer
	if evt.Organizer != nil {
		e.Organizer = evt.Organizer.Email
	}

	// Parse attendees
	if len(evt.Attendees) > 0 {
		e.Attendees = make([]string, len(evt.Attendees))
		for i, a := range evt.Attendees {
			e.Attendees[i] = a.Email
		}
	}

	return e
}
