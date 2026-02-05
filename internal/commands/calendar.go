package commands

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/offbeatengineer/gsuite-cli/internal/output"
	"github.com/offbeatengineer/gsuite-cli/internal/services/calendar"
)

var calendarCmd = &cobra.Command{
	Use:   "calendar",
	Short: "Google Calendar operations",
	Long:  `Manage Google Calendar events and calendars.`,
}

var calendarListCmd = &cobra.Command{
	Use:   "list",
	Short: "List calendars",
	Long:  `List all calendars for the authenticated user.`,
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

		client, err := calendar.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Clear refs for new listing
		formatter.ClearRefs()

		calendars, err := client.ListCalendars(ctx)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Build output with refs
		type calendarOutput struct {
			Ref         string `json:"ref"`
			ID          string `json:"id"`
			Summary     string `json:"summary"`
			Description string `json:"description,omitempty"`
			Primary     bool   `json:"primary,omitempty"`
			TimeZone    string `json:"timeZone,omitempty"`
		}

		items := make([]calendarOutput, len(calendars))
		for i, cal := range calendars {
			ref := formatter.AddRef(output.RefTypeCalendar, cal.ID)
			items[i] = calendarOutput{
				Ref:         ref,
				ID:          cal.ID,
				Summary:     cal.Summary,
				Description: cal.Description,
				Primary:     cal.Primary,
				TimeZone:    cal.TimeZone,
			}
		}

		meta := &output.Meta{
			Count: len(items),
		}

		return formatter.Output(items, meta)
	},
}

// Events flags
var (
	calendarEventsFrom  string
	calendarEventsTo    string
	calendarEventsLimit int64
	calendarEventsQuery string
)

var calendarEventsCmd = &cobra.Command{
	Use:   "events [calendar-id]",
	Short: "List events",
	Long:  `List events from a calendar. Defaults to primary calendar.`,
	Args:  cobra.MaximumNArgs(1),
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

		client, err := calendar.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		calendarID := "primary"
		if len(args) > 0 {
			calendarID = output.ResolveRef(args[0])
		}

		// Parse time range
		var timeMin, timeMax time.Time
		if calendarEventsFrom != "" {
			timeMin, err = parseDateTime(calendarEventsFrom)
			if err != nil {
				formatter.OutputError("INVALID_DATE", "invalid --from date: "+err.Error())
				return nil
			}
		} else {
			// Default to start of today
			now := time.Now()
			timeMin = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		}

		if calendarEventsTo != "" {
			timeMax, err = parseDateTimeAsEndOfDay(calendarEventsTo)
			if err != nil {
				formatter.OutputError("INVALID_DATE", "invalid --to date: "+err.Error())
				return nil
			}
		} else {
			// Default to 7 days from now
			timeMax = timeMin.AddDate(0, 0, 7)
		}

		opts := calendar.ListEventsOptions{
			CalendarID: calendarID,
			TimeMin:    timeMin,
			TimeMax:    timeMax,
			MaxResults: calendarEventsLimit,
			Query:      calendarEventsQuery,
		}

		// Clear refs for new listing
		formatter.ClearRefs()

		events, nextPageToken, err := client.ListEvents(ctx, opts)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		// Build output with refs
		type eventOutput struct {
			Ref      string `json:"ref"`
			ID       string `json:"id"`
			Summary  string `json:"summary"`
			Start    string `json:"start"`
			End      string `json:"end"`
			Location string `json:"location,omitempty"`
			Status   string `json:"status,omitempty"`
		}

		items := make([]eventOutput, len(events))
		for i, evt := range events {
			ref := formatter.AddRef(output.RefTypeEvent, evt.ID)
			items[i] = eventOutput{
				Ref:      ref,
				ID:       evt.ID,
				Summary:  evt.Summary,
				Start:    evt.Start,
				End:      evt.End,
				Location: evt.Location,
				Status:   evt.Status,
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
var calendarGetCalendar string

var calendarGetCmd = &cobra.Command{
	Use:   "get <ref>",
	Short: "Get event details",
	Long:  `Get full details of a calendar event.`,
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

		client, err := calendar.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		eventID := output.ResolveRef(args[0])

		event, err := client.GetEvent(ctx, calendarGetCalendar, eventID)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		return formatter.OutputData(event)
	},
}

// Create flags
var (
	calendarCreateCalendar    string
	calendarCreateTitle       string
	calendarCreateStart       string
	calendarCreateEnd         string
	calendarCreateDescription string
	calendarCreateLocation    string
	calendarCreateAttendees   string
)

var calendarCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an event",
	Long:  `Create a new calendar event.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if calendarCreateTitle == "" {
			formatter.OutputError("INVALID_ARGS", "title required (--title)")
			return nil
		}
		if calendarCreateStart == "" {
			formatter.OutputError("INVALID_ARGS", "start time required (--start)")
			return nil
		}
		if calendarCreateEnd == "" {
			formatter.OutputError("INVALID_ARGS", "end time required (--end)")
			return nil
		}

		startTime, err := parseDateTime(calendarCreateStart)
		if err != nil {
			formatter.OutputError("INVALID_DATE", "invalid --start: "+err.Error())
			return nil
		}

		endTime, err := parseDateTime(calendarCreateEnd)
		if err != nil {
			formatter.OutputError("INVALID_DATE", "invalid --end: "+err.Error())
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

		client, err := calendar.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		opts := calendar.CreateEventOptions{
			CalendarID:  calendarCreateCalendar,
			Summary:     calendarCreateTitle,
			Description: calendarCreateDescription,
			Location:    calendarCreateLocation,
			Start:       startTime,
			End:         endTime,
		}

		// Parse attendees if provided
		if calendarCreateAttendees != "" {
			attendees := strings.Split(calendarCreateAttendees, ",")
			for i := range attendees {
				attendees[i] = strings.TrimSpace(attendees[i])
			}
			opts.Attendees = attendees
		}

		event, err := client.CreateEvent(ctx, opts)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		ref := formatter.AddRef(output.RefTypeEvent, event.ID)
		result := map[string]interface{}{
			"ref":      ref,
			"id":       event.ID,
			"summary":  event.Summary,
			"start":    event.Start,
			"end":      event.End,
			"htmlLink": event.HTMLLink,
			"message":  "Event created successfully",
		}

		return formatter.OutputData(result)
	},
}

// Update flags
var (
	calendarUpdateCalendar    string
	calendarUpdateTitle       string
	calendarUpdateStart       string
	calendarUpdateEnd         string
	calendarUpdateDescription string
	calendarUpdateLocation    string
	calendarUpdateAttendees   string
)

var calendarUpdateCmd = &cobra.Command{
	Use:   "update <ref>",
	Short: "Update an event",
	Long:  `Update an existing calendar event.`,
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

		client, err := calendar.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		eventID := output.ResolveRef(args[0])

		opts := calendar.UpdateEventOptions{
			CalendarID: calendarUpdateCalendar,
			EventID:    eventID,
		}

		if calendarUpdateTitle != "" {
			opts.Summary = &calendarUpdateTitle
		}
		if calendarUpdateDescription != "" {
			opts.Description = &calendarUpdateDescription
		}
		if calendarUpdateLocation != "" {
			opts.Location = &calendarUpdateLocation
		}
		if calendarUpdateStart != "" {
			t, err := parseDateTime(calendarUpdateStart)
			if err != nil {
				formatter.OutputError("INVALID_DATE", "invalid --start: "+err.Error())
				return nil
			}
			opts.Start = &t
		}
		if calendarUpdateEnd != "" {
			t, err := parseDateTime(calendarUpdateEnd)
			if err != nil {
				formatter.OutputError("INVALID_DATE", "invalid --end: "+err.Error())
				return nil
			}
			opts.End = &t
		}
		if calendarUpdateAttendees != "" {
			attendees := strings.Split(calendarUpdateAttendees, ",")
			for i := range attendees {
				attendees[i] = strings.TrimSpace(attendees[i])
			}
			opts.Attendees = &attendees
		}

		event, err := client.UpdateEvent(ctx, opts)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		result := map[string]interface{}{
			"id":       event.ID,
			"summary":  event.Summary,
			"start":    event.Start,
			"end":      event.End,
			"htmlLink": event.HTMLLink,
			"message":  "Event updated successfully",
		}

		return formatter.OutputData(result)
	},
}

// Delete flags
var calendarDeleteCalendar string

var calendarDeleteCmd = &cobra.Command{
	Use:   "delete <ref>",
	Short: "Delete an event",
	Long:  `Delete a calendar event.`,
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

		client, err := calendar.NewClient(ctx, httpClient)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		eventID := output.ResolveRef(args[0])

		err = client.DeleteEvent(ctx, calendarDeleteCalendar, eventID)
		if err != nil {
			formatter.OutputError("API_ERROR", err.Error())
			return nil
		}

		result := map[string]interface{}{
			"message": "Event deleted successfully",
		}

		return formatter.OutputData(result)
	},
}

// parseDateTime parses various date/time formats
func parseDateTime(s string) (time.Time, error) {
	t, _, err := parseDateTimeWithInfo(s)
	return t, err
}

// parseDateTimeAsEndOfDay parses a date/time string, and if it's a date-only
// format, returns the end of that day (23:59:59) instead of the start.
func parseDateTimeAsEndOfDay(s string) (time.Time, error) {
	t, isDateOnly, err := parseDateTimeWithInfo(s)
	if err != nil {
		return t, err
	}
	if isDateOnly {
		return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, t.Location()), nil
	}
	return t, nil
}

// parseDateTimeWithInfo parses various date/time formats and returns whether
// the input was a date-only format (no time component).
func parseDateTimeWithInfo(s string) (time.Time, bool, error) {
	s = strings.TrimSpace(s)

	// Try date-time formats first
	dateTimeFormats := []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04",
		"2006-01-02 15:04",
	}

	for _, format := range dateTimeFormats {
		if t, err := time.ParseInLocation(format, s, time.Local); err == nil {
			return t, false, nil
		}
	}

	// Try date-only format
	if t, err := time.ParseInLocation("2006-01-02", s, time.Local); err == nil {
		return t, true, nil
	}

	return time.Time{}, false, fmt.Errorf("unable to parse date/time: %s", s)
}

func init() {
	// Events command flags
	calendarEventsCmd.Flags().StringVar(&calendarEventsFrom, "from", "", "Start date (default: today)")
	calendarEventsCmd.Flags().StringVar(&calendarEventsTo, "to", "", "End date (default: 7 days from start)")
	calendarEventsCmd.Flags().Int64Var(&calendarEventsLimit, "limit", 50, "Maximum number of events")
	calendarEventsCmd.Flags().StringVar(&calendarEventsQuery, "query", "", "Search query")

	// Get command flags
	calendarGetCmd.Flags().StringVar(&calendarGetCalendar, "calendar", "primary", "Calendar ID")

	// Create command flags
	calendarCreateCmd.Flags().StringVar(&calendarCreateCalendar, "calendar", "primary", "Calendar ID")
	calendarCreateCmd.Flags().StringVar(&calendarCreateTitle, "title", "", "Event title")
	calendarCreateCmd.Flags().StringVar(&calendarCreateStart, "start", "", "Start time (e.g., 2024-01-15T10:00:00)")
	calendarCreateCmd.Flags().StringVar(&calendarCreateEnd, "end", "", "End time (e.g., 2024-01-15T11:00:00)")
	calendarCreateCmd.Flags().StringVar(&calendarCreateDescription, "description", "", "Event description")
	calendarCreateCmd.Flags().StringVar(&calendarCreateLocation, "location", "", "Event location")
	calendarCreateCmd.Flags().StringVar(&calendarCreateAttendees, "attendees", "", "Comma-separated list of attendee emails")

	// Update command flags
	calendarUpdateCmd.Flags().StringVar(&calendarUpdateCalendar, "calendar", "primary", "Calendar ID")
	calendarUpdateCmd.Flags().StringVar(&calendarUpdateTitle, "title", "", "New event title")
	calendarUpdateCmd.Flags().StringVar(&calendarUpdateStart, "start", "", "New start time")
	calendarUpdateCmd.Flags().StringVar(&calendarUpdateEnd, "end", "", "New end time")
	calendarUpdateCmd.Flags().StringVar(&calendarUpdateDescription, "description", "", "New event description")
	calendarUpdateCmd.Flags().StringVar(&calendarUpdateLocation, "location", "", "New event location")
	calendarUpdateCmd.Flags().StringVar(&calendarUpdateAttendees, "attendees", "", "Comma-separated list of attendee emails (replaces existing)")

	// Delete command flags
	calendarDeleteCmd.Flags().StringVar(&calendarDeleteCalendar, "calendar", "primary", "Calendar ID")

	// Add subcommands
	calendarCmd.AddCommand(calendarListCmd)
	calendarCmd.AddCommand(calendarEventsCmd)
	calendarCmd.AddCommand(calendarGetCmd)
	calendarCmd.AddCommand(calendarCreateCmd)
	calendarCmd.AddCommand(calendarUpdateCmd)
	calendarCmd.AddCommand(calendarDeleteCmd)
}
