package auth

import (
	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/docs/v1"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/sheets/v4"
	"google.golang.org/api/slides/v1"
)

// AllScopes returns all OAuth scopes required by the CLI
func AllScopes() []string {
	return []string{
		// Gmail scopes
		gmail.GmailReadonlyScope,
		gmail.GmailModifyScope,
		gmail.GmailSendScope,
		// Drive scopes
		drive.DriveScope,
		drive.DriveFileScope,
		// Docs scope
		docs.DocumentsScope,
		// Sheets scope
		sheets.SpreadsheetsScope,
		// Slides scope
		slides.PresentationsScope,
		// Calendar scopes
		calendar.CalendarScope,
		calendar.CalendarEventsScope,
	}
}
