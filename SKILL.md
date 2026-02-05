# GSuite CLI Skill

Use this skill when the user wants to interact with Google Workspace services.

## Prerequisites

The user must have authenticated first:
```bash
gsuite auth status  # Check if authenticated
gsuite auth login   # Authenticate if needed
```

## Reference System

List commands return short refs that can be used in subsequent commands:
- `m1`, `m2`... = Gmail messages
- `f1`, `f2`... = Drive files
- `d1`, `d2`... = Documents
- `s1`, `s2`... = Spreadsheets
- `p1`, `p2`... = Presentations
- `c1`, `c2`... = Calendars
- `e1`, `e2`... = Calendar events

**Important:** Refs reset on each `list` or `search` command. Use refs immediately after the command that created them.

---

## Gmail

### Commands
```bash
gsuite gmail list [--limit N] [--unread] [--label LABEL] [--query "search"]
gsuite gmail get <ref> [--body-format auto|markdown|text|html]
gsuite gmail send --to "email" --subject "subj" --body "text"
gsuite gmail reply <ref> --body "text" [--all]
gsuite gmail search "query"
gsuite gmail labels
gsuite gmail attachment download <ref> <index> [--output path]
```

### ⚠️ Conventions & Gotchas

1. **`--label INBOX` is required for inbox emails**
   - Without `--label`, `list` searches ALL mail (including sent, trash, spam)
   - ❌ Wrong: `gsuite gmail list --unread` (returns unread from everywhere)
   - ✅ Correct: `gsuite gmail list --label INBOX --unread`

2. **`--unread` appends `is:unread` to the query**
   - It doesn't set a separate filter; it modifies the search query
   - Combine with `--label INBOX` for inbox unread messages

3. **`list --label` accepts only ONE label**
   - For multiple labels, use `search` with Gmail query syntax:
   - `gsuite gmail search "label:INBOX label:IMPORTANT is:unread"`

4. **Send and reply are plain text only**
   - No HTML formatting supported
   - Newlines work: `--body "Line 1\n\nLine 2"`

5. **Attachments are shown in `get` output**
   - `gmail get` includes an `attachments` array with metadata
   - Use `gmail attachment download <ref> <index>` to download
   - Index is 1-based (first attachment is 1, not 0)
   - Inline images (embedded in HTML) have `isInline: true`

6. **Attachment downloads go to cache by default**
   - Default path: `.gsuite-cli/cache/<profile>/attachment-<msgId>-<filename>`
   - Use `--output` to specify a custom path

7. **`--body-format` controls email body output**
   - `auto` (default): Prefers HTML converted to Markdown, falls back to plain text
   - `markdown`: Forces HTML to Markdown conversion
   - `text`: Returns plain text (strips HTML if only HTML exists)
   - `html`: Returns raw HTML content
   - Tables, links, and formatting are preserved in Markdown output
   - Inline images (CID) are replaced with `[Inline Image: attachment N]` placeholders

### Examples
```bash
# List unread inbox messages (CORRECT way)
gsuite gmail list --label INBOX --unread --limit 10

# Search with complex criteria
gsuite gmail search "label:INBOX label:IMPORTANT is:unread"
gsuite gmail search "from:boss@company.com after:2024/01/01"

# Read and reply
gsuite gmail get m1
gsuite gmail reply m1 --body "Thanks for the update!"

# Get email body in different formats
gsuite gmail get m1                          # Auto: Markdown if HTML exists
gsuite gmail get m1 --body-format markdown   # Force Markdown
gsuite gmail get m1 --body-format text       # Plain text only
gsuite gmail get m1 --body-format html       # Raw HTML

# View attachments (shown in get output)
gsuite gmail search "has:attachment" --limit 1
gsuite gmail get m1  # Shows attachments array

# Download attachment (1-based index)
gsuite gmail attachment download m1 1

# Download to specific path
gsuite gmail attachment download m1 2 --output "./report.pdf"
```

---

## Calendar

### Commands
```bash
gsuite calendar list
gsuite calendar events [calendar-id] [--from "date"] [--to "date"] [--limit N]
gsuite calendar get <ref> [--calendar "calendar-id"]
gsuite calendar create --title "title" --start "datetime" --end "datetime" [--location "loc"] [--description "desc"] [--attendees "email1,email2"]
gsuite calendar update <ref> [--title "new"] [--start "datetime"] [--end "datetime"] [--attendees "email1,email2"]
gsuite calendar delete <ref>
```

### ⚠️ Conventions & Gotchas

1. **Default date range is today → 7 days forward**
   - Without `--from`/`--to`, shows future events only (not past)
   - To see past events, explicitly set `--from`

2. **Date-only values expand to full day boundaries**
   - `--from "2024-01-15"` → starts at 00:00:00
   - `--to "2024-01-15"` → ends at 23:59:59

3. **`--calendar` defaults to "primary"**
   - Use `gsuite calendar list` to see all calendars and their IDs

4. **Refs reset on each `list` or `events` command**
   - Use event refs (e1, e2) immediately after listing

5. **Attendees are comma-separated emails**
   - `--attendees "alice@co.com,bob@co.com"`
   - Invites are sent automatically by Google Calendar
   - When updating, `--attendees` replaces all existing attendees

### Examples
```bash
# List today's events (default behavior)
gsuite calendar events

# List events for a specific date range
gsuite calendar events --from "2024-01-15" --to "2024-01-20"

# Create a meeting
gsuite calendar create --title "Team Sync" --start "2024-01-15T14:00" --end "2024-01-15T15:00" --location "Room A"

# Create a meeting with invitees
gsuite calendar create --title "Project Kickoff" --start "2024-01-15T10:00" --end "2024-01-15T11:00" --attendees "alice@co.com,bob@co.com"

# Add attendees to an existing event
gsuite calendar update e1 --attendees "alice@co.com,bob@co.com,charlie@co.com"

# List all calendars, then query a specific one
gsuite calendar list
gsuite calendar events c2 --from "2024-01-01"
```

---

## Drive

### Commands
```bash
gsuite drive list [--folder <ref>] [--type doc|sheet|slide|folder]
gsuite drive get <ref>
gsuite drive download <ref> [--format pdf|docx|xlsx|csv]
gsuite drive upload <path> [--folder <ref>] [--name "name"]
gsuite drive create --type doc|sheet|slide|folder --name "name"
gsuite drive share <ref> --email "user@example.com" --role reader|writer|commenter
gsuite drive delete <ref> [--permanent]
```

### ⚠️ Conventions & Gotchas

1. **`--type` filter values are lowercase**
   - Valid: `doc`, `sheet`, `slide`, `folder`
   - Not: `Doc`, `document`, `spreadsheet`

2. **Delete moves to trash by default**
   - Files go to trash and can be recovered
   - Use `--permanent` to skip trash (irreversible)

3. **Share roles are limited**
   - Valid roles: `reader`, `writer`, `commenter`
   - Cannot transfer ownership via `share` command

### Examples
```bash
# List only documents
gsuite drive list --type doc

# Create folder and upload files
gsuite drive create --type folder --name "Project Files"
gsuite drive upload ./report.pdf --folder f1

# Share with collaborator
gsuite drive share f1 --email "colleague@company.com" --role writer
```

---

## Docs

### Commands
```bash
gsuite docs list [--limit N]
gsuite docs get <ref> [--format json|text|markdown]
gsuite docs create --title "title" [--content "text"]
gsuite docs append <ref> --text "text to add"
gsuite docs export <ref> --format pdf|docx|txt
```

### ⚠️ Conventions & Gotchas

1. **`--format` controls output format**
   - `json` (default): Structured document elements
   - `text`: Plain text content
   - `markdown`: Markdown formatted

2. **Large content is auto-cached to disk**
   - Very large documents write to a cache file
   - Response includes file path instead of inline content

3. **Export formats differ from get formats**
   - `get --format`: How to display content (json/text/markdown)
   - `export --format`: File format to download (pdf/docx/txt)

### Examples
```bash
# Get document as markdown
gsuite docs get d1 --format markdown

# Create and share
gsuite docs create --title "Meeting Notes" --content "# Agenda\n\n- Item 1\n- Item 2"
gsuite drive share d1 --email "team@company.com" --role writer

# Export to PDF
gsuite docs export d1 --format pdf
```

---

## Sheets

### Commands
```bash
gsuite sheets list [--limit N]
gsuite sheets get <ref>
gsuite sheets read <ref> --range "A1:D10" [--sheet "Sheet1"]
gsuite sheets write <ref> --range "A1:B2" --values '[["a","b"],["c","d"]]'
gsuite sheets append <ref> --values '[["row1col1","row1col2"]]'
gsuite sheets export <ref> --format xlsx|csv|pdf
```

### ⚠️ Conventions & Gotchas

1. **Values must be JSON arrays**
   - ❌ Wrong: `--values "a,b,c"`
   - ✅ Correct: `--values '[["a","b","c"]]'`
   - Each inner array is a row

2. **`append` always targets Sheet1**
   - No sheet selection available for append
   - Use `write` with explicit range for other sheets

3. **Range format options**
   - `A1:D10` → First sheet
   - `Sheet1!A1:D10` → Named sheet
   - `'Sheet Name With Spaces'!A1:D10` → Quoted sheet name

### Examples
```bash
# Read data from specific sheet
gsuite sheets read s1 --range "Data!A1:Z100"

# Write multiple rows
gsuite sheets write s1 --range "A1:C3" --values '[["Name","Email","Role"],["Alice","alice@co.com","Admin"],["Bob","bob@co.com","User"]]'

# Append a single row
gsuite sheets append s1 --values '[["New Item","new@co.com","Member"]]'

# Export to CSV
gsuite sheets export s1 --format csv
```

---

## Slides

### Commands
```bash
gsuite slides list [--limit N]
gsuite slides get <ref>
gsuite slides create --title "title"
gsuite slides add-slide <ref> [--layout blank|title|title-body|section]
gsuite slides export <ref> --format pdf|pptx
```

### ⚠️ Conventions & Gotchas

1. **Layout options for add-slide**
   - `blank`: Empty slide
   - `title`: Title only
   - `title-body`: Title with content area
   - `section`: Section header

2. **Export formats**
   - `pdf`: For sharing/printing
   - `pptx`: For editing in PowerPoint

### Examples
```bash
# Create presentation with slides
gsuite slides create --title "Q1 Report"
gsuite slides add-slide p1 --layout title
gsuite slides add-slide p1 --layout title-body

# Export for distribution
gsuite slides export p1 --format pdf
```

---

## Output Format

All commands return JSON:
```json
{
  "success": true,
  "data": [...],
  "refs": {"m1": "full-id-1", "m2": "full-id-2"},
  "meta": {"count": 2, "hasMore": false}
}
```

On error:
```json
{
  "success": false,
  "error": {"code": "ERROR_CODE", "message": "description"}
}
```

---

## Tips for AI Agents

1. **Always check `success` field** before processing data
2. **Use refs immediately** after the command that created them (they reset on each list/search)
3. **For Gmail inbox, always use `--label INBOX`** - this is the most common mistake
4. **Use `--limit`** to control result count and avoid overwhelming responses
5. **Sheet values must be JSON arrays** - double-check the format
6. **Calendar defaults to future events** - use `--from` for past events
7. **Drive delete is reversible** unless `--permanent` is specified
8. **Process large operations in batches** to avoid timeouts
