# GSuite CLI

A command-line interface for Google Workspace services (Gmail, Drive, Docs, Sheets, Slides, Calendar) designed for AI agent efficiency.

## Features

- **Gmail**: List, read, send, reply to emails
- **Drive**: List, upload, download, create, share, delete files
- **Docs**: List, read, create, append to documents
- **Sheets**: List, read, write, append to spreadsheets
- **Slides**: List, read, create presentations, add slides
- **Calendar**: List calendars, view/create/update/delete events
- **AI-Optimized Output**: JSON responses with short reference IDs
- **Secure**: OAuth tokens stored in OS keychain

## Installation

### Homebrew (macOS/Linux)

```bash
brew tap offbeatengineer/tap
brew install gsuite
```

### From Source

```bash
go install github.com/offbeatengineer/gsuite-cli/cmd/gsuite@latest
```

### Build Locally

```bash
git clone https://github.com/offbeatengineer/gsuite-cli.git
cd gsuite-cli
make build
```

## Setup

### 1. Create OAuth Credentials

1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Create a new project or select existing
3. Enable APIs: Gmail, Drive, Docs, Sheets, Slides, Calendar
4. Create OAuth 2.0 credentials (Desktop app type)
5. Download the client ID and secret

### 2. Configure Credentials

Set environment variables:

```bash
export GSUITE_CLIENT_ID="your-client-id.apps.googleusercontent.com"
export GSUITE_CLIENT_SECRET="your-client-secret"
```

Or create `~/.config/gsuite/config.yaml`:

```yaml
client_id: "your-client-id.apps.googleusercontent.com"
client_secret: "your-client-secret"
```

### 3. Authenticate

```bash
gsuite auth login
```

This opens a browser for OAuth consent. Tokens are securely stored in your OS keychain.

## Usage

### Global Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--profile` | `-p` | Profile name (default: "default") |

### Reference System

Commands that list items return short reference IDs that can be used in subsequent commands:

- `m1`, `m2`... - Gmail messages
- `f1`, `f2`... - Drive files
- `d1`, `d2`... - Documents
- `s1`, `s2`... - Spreadsheets
- `p1`, `p2`... - Presentations
- `c1`, `c2`... - Calendars
- `e1`, `e2`... - Calendar events

Example workflow:
```bash
# List emails
gsuite gmail list --limit 5
# Output includes refs: {"ref": "m1", "id": "18abc123", ...}

# Get email using ref
gsuite gmail get m1

# Or use full ID
gsuite gmail get 18abc123
```

### Gmail Commands

```bash
# List messages
gsuite gmail list
gsuite gmail list --limit 10 --unread
gsuite gmail list --label INBOX --query "from:boss@company.com"

# Get message details
gsuite gmail get m1
gsuite gmail get m1 --format full

# Send email
gsuite gmail send --to "user@example.com" --subject "Hello" --body "Message body"

# Reply to email
gsuite gmail reply m1 --body "Thanks for your message"
gsuite gmail reply m1 --body "Reply to all" --all

# Search
gsuite gmail search "subject:invoice after:2024/01/01"

# List labels
gsuite gmail labels
```

### Drive Commands

```bash
# List files
gsuite drive list
gsuite drive list --folder f1 --type doc
gsuite drive list --limit 50

# Get file info
gsuite drive get f1

# Download file
gsuite drive download f1
gsuite drive download f1 --output ./local-copy.pdf
gsuite drive download d1 --format pdf  # Export Google Doc

# Upload file
gsuite drive upload ./document.pdf
gsuite drive upload ./document.pdf --folder f1 --name "New Name"

# Create file/folder
gsuite drive create --type doc --name "New Document"
gsuite drive create --type sheet --name "New Spreadsheet"
gsuite drive create --type folder --name "New Folder"

# Share file
gsuite drive share f1 --email "user@example.com" --role writer

# Delete file
gsuite drive delete f1
gsuite drive delete f1 --permanent
```

### Docs Commands

```bash
# List documents
gsuite docs list --limit 20

# Get document content
gsuite docs get d1
gsuite docs get d1 --format text
gsuite docs get d1 --format markdown

# Create document
gsuite docs create --title "New Document"
gsuite docs create --title "New Doc" --content "Initial content"

# Append text
gsuite docs append d1 --text "Additional content"

# Export
gsuite docs export d1 --format pdf
gsuite docs export d1 --format docx
```

### Sheets Commands

```bash
# List spreadsheets
gsuite sheets list

# Get spreadsheet info
gsuite sheets get s1

# Read data
gsuite sheets read s1 --range "A1:D10"
gsuite sheets read s1 --sheet "Sheet2" --range "A:C"

# Write data
gsuite sheets write s1 --range "A1:B2" --values '[["Name","Age"],["Alice",30]]'

# Append rows
gsuite sheets append s1 --values '[["Bob",25],["Carol",28]]'

# Export
gsuite sheets export s1 --format xlsx
gsuite sheets export s1 --format csv
```

### Slides Commands

```bash
# List presentations
gsuite slides list

# Get presentation info
gsuite slides get p1

# Create presentation
gsuite slides create --title "New Presentation"

# Add slide
gsuite slides add-slide p1
gsuite slides add-slide p1 --layout title-body

# Available layouts: blank, title, title-body, title-two-cols,
# title-only, section, section-title, one-column, main-point,
# big-number, caption

# Export
gsuite slides export p1 --format pdf
gsuite slides export p1 --format pptx
```

### Calendar Commands

```bash
# List calendars
gsuite calendar list

# List events (default: primary calendar, next 7 days)
gsuite calendar events
gsuite calendar events --from 2024-01-01 --to 2024-01-31
gsuite calendar events work@group.calendar.google.com --limit 20

# Get event details
gsuite calendar get e1

# Create event
gsuite calendar create --title "Meeting" --start "2024-01-15T10:00" --end "2024-01-15T11:00"
gsuite calendar create --title "Lunch" --start "2024-01-15T12:00" --end "2024-01-15T13:00" \
  --location "Cafe" --description "Team lunch"

# Update event
gsuite calendar update e1 --title "Updated Meeting"
gsuite calendar update e1 --start "2024-01-15T11:00" --end "2024-01-15T12:00"

# Delete event
gsuite calendar delete e1
```

## Output Format

### Success Response

```json
{
  "success": true,
  "data": [...],
  "refs": {"m1": "18abc123", "m2": "18abc456"},
  "meta": {"count": 2, "hasMore": false}
}
```

### Error Response

```json
{
  "success": false,
  "error": {
    "code": "AUTH_REQUIRED",
    "message": "Run: gsuite auth login"
  }
}
```

## Shell Completions

Generate completions for your shell:

```bash
# Bash
gsuite completion bash > /etc/bash_completion.d/gsuite

# Zsh
gsuite completion zsh > "${fpath[1]}/_gsuite"

# Fish
gsuite completion fish > ~/.config/fish/completions/gsuite.fish
```

## Multiple Profiles

Use profiles to manage multiple Google accounts:

```bash
gsuite auth login --profile work
gsuite auth login --profile personal

gsuite gmail list --profile work
gsuite drive list --profile personal
```

## License

MIT
