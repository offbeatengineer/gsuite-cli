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

Always use refs from the most recent list command. Refs reset on each list.

## Quick Reference

### Gmail
```bash
gsuite gmail list [--limit N] [--unread] [--query "search"]
gsuite gmail get <ref>
gsuite gmail send --to "email" --subject "subj" --body "text"
gsuite gmail reply <ref> --body "text" [--all]
gsuite gmail search "query"
gsuite gmail labels
```

### Drive
```bash
gsuite drive list [--folder <ref>] [--type doc|sheet|slide|folder]
gsuite drive get <ref>
gsuite drive download <ref> [--format pdf|docx|xlsx|csv]
gsuite drive upload <path> [--folder <ref>] [--name "name"]
gsuite drive create --type doc|sheet|slide|folder --name "name"
gsuite drive share <ref> --email "user@example.com" --role reader|writer|commenter
gsuite drive delete <ref> [--permanent]
```

### Docs
```bash
gsuite docs list [--limit N]
gsuite docs get <ref> [--format json|text|markdown]
gsuite docs create --title "title" [--content "text"]
gsuite docs append <ref> --text "text to add"
gsuite docs export <ref> --format pdf|docx|txt
```

### Sheets
```bash
gsuite sheets list [--limit N]
gsuite sheets get <ref>
gsuite sheets read <ref> --range "A1:D10" [--sheet "Sheet1"]
gsuite sheets write <ref> --range "A1:B2" --values '[["a","b"],["c","d"]]'
gsuite sheets append <ref> --values '[["row1col1","row1col2"]]'
gsuite sheets export <ref> --format xlsx|csv|pdf
```

### Slides
```bash
gsuite slides list [--limit N]
gsuite slides get <ref>
gsuite slides create --title "title"
gsuite slides add-slide <ref> [--layout blank|title|title-body|section]
gsuite slides export <ref> --format pdf|pptx
```

### Calendar
```bash
gsuite calendar list
gsuite calendar events [calendar-id] [--from "date"] [--to "date"] [--limit N]
gsuite calendar get <ref> [--calendar "calendar-id"]
gsuite calendar create --title "title" --start "datetime" --end "datetime" [--location "loc"] [--description "desc"]
gsuite calendar update <ref> [--title "new"] [--start "datetime"] [--end "datetime"]
gsuite calendar delete <ref>
```

## Common Workflows

### Read and respond to email
```bash
gsuite gmail list --unread --limit 5
gsuite gmail get m1
gsuite gmail reply m1 --body "Your response here"
```

### Create and share a document
```bash
gsuite docs create --title "Meeting Notes" --content "# Meeting Notes\n\nAgenda..."
gsuite drive share d1 --email "colleague@company.com" --role writer
```

### Export spreadsheet data
```bash
gsuite sheets list
gsuite sheets read s1 --range "A1:Z100"
gsuite sheets export s1 --format csv
```

### Upload and organize files
```bash
gsuite drive create --type folder --name "Project Files"
gsuite drive upload ./report.pdf --folder f1
gsuite drive upload ./data.xlsx --folder f1
```

### Schedule a meeting
```bash
gsuite calendar events --from "2024-01-15" --to "2024-01-15"
gsuite calendar create --title "Team Sync" --start "2024-01-15T14:00" --end "2024-01-15T15:00"
gsuite calendar get e1
```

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

## Tips

1. Always check `success` field before processing data
2. Use `--limit` to control result count
3. Use refs from the immediate previous list command
4. For large operations, process in batches
5. Sheet values must be JSON arrays: `'[["a","b"],["c","d"]]'`
