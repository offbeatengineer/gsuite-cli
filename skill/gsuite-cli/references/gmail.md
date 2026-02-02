# Gmail Reference

## Commands

```bash
gsuite gmail list [--limit N] [--unread] [--label LABEL] [--query "search"]
gsuite gmail get <ref> [--body-format auto|markdown|text|html]
gsuite gmail send --to "email" --subject "subj" --body "text"
gsuite gmail reply <ref> --body "text" [--all]
gsuite gmail search "query"
gsuite gmail labels
gsuite gmail attachment download <ref> <index> [--output path]
```

## Gotchas

1. **`--label INBOX` required for inbox emails**
   - Without it, `list` searches ALL mail (sent, trash, spam)
   - Always use `--label INBOX` for inbox queries

2. **`--unread` modifies query** - Appends `is:unread`; combine with `--label INBOX`

3. **`list --label` accepts ONE label only**
   - For multiple labels, use `search` with query syntax

4. **Send/reply are plain text only** - No HTML; newlines work with `\n`

5. **Attachment index is 1-based** - First attachment is `1`, not `0`

6. **`--body-format` options:**
   - `auto` (default): HTML→Markdown, falls back to text
   - `markdown`: Force HTML→Markdown
   - `text`: Plain text only
   - `html`: Raw HTML

## Examples

### Basic Operations

```bash
# List unread inbox (CORRECT way)
gsuite gmail list --label INBOX --unread --limit 10

# List recent inbox messages
gsuite gmail list --label INBOX --limit 20

# Read a message
gsuite gmail get m1

# Get message as plain text
gsuite gmail get m1 --body-format text
```

### Search Queries

```bash
# Multiple labels
gsuite gmail search "label:INBOX label:IMPORTANT is:unread"

# From specific sender
gsuite gmail search "from:boss@company.com"

# Date range
gsuite gmail search "after:2024/01/01 before:2024/02/01"

# With attachment
gsuite gmail search "has:attachment filename:pdf"

# Subject contains
gsuite gmail search "subject:invoice"

# Combine criteria
gsuite gmail search "from:client@example.com has:attachment after:2024/01/01"
```

### Send and Reply

```bash
# Send new email
gsuite gmail send --to "colleague@company.com" --subject "Meeting Notes" --body "Hi,\n\nHere are the notes from today.\n\nBest"

# Reply to message
gsuite gmail reply m1 --body "Thanks for the update!"

# Reply all
gsuite gmail reply m1 --body "Sounds good to everyone." --all
```

### Attachments

```bash
# Find emails with attachments
gsuite gmail search "has:attachment" --limit 5

# View message (shows attachments array)
gsuite gmail get m1

# Download first attachment (index is 1-based)
gsuite gmail attachment download m1 1

# Download to specific path
gsuite gmail attachment download m1 1 --output "./downloads/report.pdf"

# Download second attachment
gsuite gmail attachment download m1 2 --output "./contract.docx"
```

## Multi-Step Workflows

### Process Unread Emails from Sender

```bash
# 1. Find unread from specific sender
gsuite gmail search "from:reports@company.com is:unread label:INBOX" --limit 10

# 2. Read first message
gsuite gmail get m1

# 3. Download attachment if present
gsuite gmail attachment download m1 1 --output "./latest-report.pdf"

# 4. Reply to confirm receipt
gsuite gmail reply m1 --body "Received the report, thanks!"
```

### Find and Save All Attachments from Thread

```bash
# 1. Search for the email thread
gsuite gmail search "subject:Q4 Financial Report has:attachment"

# 2. Check each message for attachments
gsuite gmail get m1  # Check attachments array in output

# 3. Download each attachment
gsuite gmail attachment download m1 1 --output "./q4-summary.xlsx"
gsuite gmail attachment download m1 2 --output "./q4-details.pdf"
```

### Draft Review Workflow

```bash
# 1. Find emails needing response
gsuite gmail search "label:INBOX is:unread from:client"

# 2. Read and understand context
gsuite gmail get m1 --body-format markdown

# 3. Send response
gsuite gmail send --to "client@example.com" --subject "Re: Project Update" --body "Thank you for the update.\n\nI've reviewed the documents and have a few questions:\n\n1. ...\n2. ...\n\nBest regards"
```
