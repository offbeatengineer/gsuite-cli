---
name: gsuite-cli
description: |
  CLI for interacting with Google Workspace services (Gmail, Drive, Docs, Sheets, Slides, Calendar).
  Use when user wants to: read/send emails, manage Drive files, edit Google Docs/Sheets/Slides,
  or manage calendar events. Triggers: "check my email", "list my Drive files", "create a doc",
  "read the spreadsheet", "schedule a meeting", "what's on my calendar", or any Google Workspace task.
---

# GSuite CLI

CLI wrapper for Google Workspace APIs with JSON output and reference system.

## Quick Start

```bash
gsuite auth status   # Check authentication
gsuite auth login    # Authenticate if needed
```

## Reference System

List commands return short refs for use in subsequent commands:

| Prefix | Resource | Example |
|--------|----------|---------|
| m | Gmail messages | m1, m2 |
| f | Drive files | f1, f2 |
| d | Documents | d1, d2 |
| s | Spreadsheets | s1, s2 |
| p | Presentations | p1, p2 |
| c | Calendars | c1, c2 |
| e | Calendar events | e1, e2 |

**Refs reset on each `list` or `search` command.** Use immediately after the command that created them.

## Critical Gotchas

These are the most common mistakes:

1. **Gmail inbox requires `--label INBOX`**
   ```bash
   # WRONG - searches ALL mail including sent/trash/spam
   gsuite gmail list --unread

   # CORRECT
   gsuite gmail list --label INBOX --unread
   ```

2. **Sheet values must be JSON arrays**
   ```bash
   # WRONG
   gsuite sheets write s1 --range "A1" --values "hello"

   # CORRECT
   gsuite sheets write s1 --range "A1" --values '[["hello"]]'
   ```

3. **Calendar defaults to future events only**
   - Use `--from "YYYY-MM-DD"` to see past events

4. **Gmail `list --label` accepts only ONE label**
   - For multiple labels, use `search` with query syntax:
   ```bash
   gsuite gmail search "label:INBOX label:IMPORTANT is:unread"
   ```

## Output Format

All commands return JSON:
```json
{"success": true, "data": [...], "refs": {"m1": "id1"}, "meta": {"count": 1}}
```

On error:
```json
{"success": false, "error": {"code": "ERROR_CODE", "message": "description"}}
```

Always check `success` field before processing data.

## Service Reference

Detailed commands, gotchas, and examples for each service:

| Service | Reference | Common Commands |
|---------|-----------|-----------------|
| Gmail | [references/gmail.md](references/gmail.md) | `list`, `get`, `send`, `reply`, `search`, `attachment download` |
| Calendar | [references/calendar.md](references/calendar.md) | `list`, `events`, `get`, `create`, `update`, `delete` |
| Drive | [references/drive.md](references/drive.md) | `list`, `get`, `download`, `upload`, `create`, `share`, `delete` |
| Docs | [references/docs.md](references/docs.md) | `list`, `get`, `create`, `append`, `export` |
| Sheets | [references/sheets.md](references/sheets.md) | `list`, `get`, `read`, `write`, `append`, `export` |
| Slides | [references/slides.md](references/slides.md) | `list`, `get`, `create`, `add-slide`, `export` |
