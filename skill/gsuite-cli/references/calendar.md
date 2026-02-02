# Calendar Reference

## Commands

```bash
gsuite calendar list
gsuite calendar events [calendar-id] [--from "date"] [--to "date"] [--limit N]
gsuite calendar get <ref> [--calendar "calendar-id"]
gsuite calendar create --title "title" --start "datetime" --end "datetime" [--location "loc"] [--description "desc"]
gsuite calendar update <ref> [--title "new"] [--start "datetime"] [--end "datetime"]
gsuite calendar delete <ref>
```

## Gotchas

1. **Default: today → 7 days forward** - Use `--from` for past events

2. **Date-only values expand to full day**
   - `--from "2024-01-15"` → 00:00:00
   - `--to "2024-01-15"` → 23:59:59

3. **`--calendar` defaults to "primary"** - Use `list` to see all calendar IDs

4. **Refs reset on each `events` or `list` command**

## Examples

### Basic Operations

```bash
# List all calendars
gsuite calendar list

# Today's events (default)
gsuite calendar events

# Events with limit
gsuite calendar events --limit 5

# Specific date range
gsuite calendar events --from "2024-01-15" --to "2024-01-20"

# Past events (must specify --from)
gsuite calendar events --from "2024-01-01" --to "2024-01-31"

# Get event details
gsuite calendar get e1
```

### Working with Multiple Calendars

```bash
# List all calendars to find IDs
gsuite calendar list

# Query specific calendar (use ref from list)
gsuite calendar events c2 --from "2024-01-01"

# Query by calendar ID directly
gsuite calendar events "work@group.calendar.google.com" --limit 10
```

### Creating Events

```bash
# Simple meeting
gsuite calendar create --title "Team Sync" --start "2024-01-15T14:00" --end "2024-01-15T15:00"

# With location
gsuite calendar create --title "Client Meeting" --start "2024-01-16T10:00" --end "2024-01-16T11:00" --location "Conference Room A"

# With description
gsuite calendar create --title "Project Kickoff" --start "2024-01-17T09:00" --end "2024-01-17T10:30" --description "Agenda:\n- Introductions\n- Project overview\n- Q&A"

# All-day event (date only, no time)
gsuite calendar create --title "Company Holiday" --start "2024-01-20" --end "2024-01-20"
```

### Updating Events

```bash
# First, list events to get ref
gsuite calendar events --from "2024-01-15" --to "2024-01-15"

# Update title
gsuite calendar update e1 --title "Updated: Team Sync"

# Reschedule
gsuite calendar update e1 --start "2024-01-15T15:00" --end "2024-01-15T16:00"

# Update multiple fields
gsuite calendar update e1 --title "Rescheduled Meeting" --start "2024-01-16T14:00" --end "2024-01-16T15:00"
```

### Deleting Events

```bash
# List to find event
gsuite calendar events --from "2024-01-15"

# Delete
gsuite calendar delete e1
```

## Multi-Step Workflows

### Check Availability and Schedule

```bash
# 1. Check existing events for the day
gsuite calendar events --from "2024-01-15" --to "2024-01-15"

# 2. Find a free slot and create meeting
gsuite calendar create --title "Interview - John Doe" --start "2024-01-15T14:00" --end "2024-01-15T15:00" --location "Zoom" --description "Technical interview for Senior Developer position"
```

### Reschedule a Meeting

```bash
# 1. Find the meeting
gsuite calendar events --from "2024-01-15" --to "2024-01-20"

# 2. Get details to confirm
gsuite calendar get e3

# 3. Update to new time
gsuite calendar update e3 --start "2024-01-17T10:00" --end "2024-01-17T11:00"
```

### Review Week and Identify Conflicts

```bash
# 1. Get all events for the week
gsuite calendar events --from "2024-01-15" --to "2024-01-19" --limit 50

# 2. Check specific busy day
gsuite calendar events --from "2024-01-17" --to "2024-01-17"

# 3. Reschedule conflicting meeting
gsuite calendar update e2 --start "2024-01-18T09:00" --end "2024-01-18T10:00"
```

### Sync Across Calendars

```bash
# 1. List all calendars
gsuite calendar list

# 2. Check work calendar
gsuite calendar events c1 --from "2024-01-15" --to "2024-01-19"

# 3. Check personal calendar
gsuite calendar events c2 --from "2024-01-15" --to "2024-01-19"

# 4. Block time on work calendar
gsuite calendar create --title "Personal - Blocked" --start "2024-01-16T12:00" --end "2024-01-16T13:00"
```
