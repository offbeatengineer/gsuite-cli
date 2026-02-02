# Docs Reference

## Commands

```bash
gsuite docs list [--limit N]
gsuite docs get <ref> [--format json|text|markdown]
gsuite docs create --title "title" [--content "text"]
gsuite docs append <ref> --text "text to add"
gsuite docs export <ref> --format pdf|docx|txt
```

## Gotchas

1. **`--format` for `get`:** json (default), text, markdown - controls how content is displayed

2. **`--format` for `export`:** pdf, docx, txt - controls file format for download

3. **Large content auto-cached** - Very large docs write to cache file; response includes path

4. **`append` adds to end** - No insert-at-position; content goes at document end

5. **Content supports newlines** - Use `\n` for line breaks in `--content`

## Examples

### Basic Operations

```bash
# List all documents
gsuite docs list

# List with limit
gsuite docs list --limit 10

# Get document content (structured JSON)
gsuite docs get d1

# Get as plain text
gsuite docs get d1 --format text

# Get as markdown
gsuite docs get d1 --format markdown
```

### Creating Documents

```bash
# Create empty document
gsuite docs create --title "Meeting Notes"

# Create with initial content
gsuite docs create --title "Project Spec" --content "# Overview\n\nThis document describes..."

# Create with structured content
gsuite docs create --title "Weekly Report" --content "# Week of Jan 15\n\n## Accomplishments\n- Item 1\n- Item 2\n\n## Next Week\n- Plan 1"
```

### Appending Content

```bash
# Add text to end of document
gsuite docs append d1 --text "\n\n## New Section\n\nAdditional content here."

# Add a simple note
gsuite docs append d1 --text "\n\nUpdated on 2024-01-15."

# Add bullet points
gsuite docs append d1 --text "\n\n## Action Items\n- Follow up with client\n- Review proposal\n- Schedule meeting"
```

### Exporting Documents

```bash
# Export as PDF
gsuite docs export d1 --format pdf

# Export as Word document
gsuite docs export d1 --format docx

# Export as plain text
gsuite docs export d1 --format txt
```

## Multi-Step Workflows

### Create and Share Meeting Notes

```bash
# 1. Create the document
gsuite docs create --title "Team Meeting - Jan 15" --content "# Team Meeting\nDate: January 15, 2024\n\n## Attendees\n- \n\n## Agenda\n1. \n\n## Notes\n\n## Action Items\n"

# 2. Share with team (use Drive share)
gsuite drive share d1 --email "team@company.com" --role writer
```

### Build a Report Incrementally

```bash
# 1. Create document structure
gsuite docs create --title "Q4 Report" --content "# Q4 2024 Report\n\n## Executive Summary\n\n## Key Metrics\n\n## Challenges\n\n## Next Steps"

# 2. Add executive summary
gsuite docs append d1 --text "\n\nRevenue increased 15% QoQ. Customer satisfaction remained high at 4.5/5."

# 3. Add metrics section
gsuite docs append d1 --text "\n\n### Revenue\n- Q4: $1.2M\n- Q3: $1.04M\n- Growth: 15%"

# 4. Export final version
gsuite docs export d1 --format pdf
```

### Review Document Content

```bash
# 1. List recent documents
gsuite docs list --limit 5

# 2. Read content as markdown for easy review
gsuite docs get d1 --format markdown

# 3. Read as plain text for word count / simple view
gsuite docs get d1 --format text
```

### Create Template-Based Documents

```bash
# 1. Read existing template
gsuite docs list --limit 20  # Find template
gsuite docs get d5 --format text  # Read template content

# 2. Create new doc with template structure
gsuite docs create --title "Project X Spec" --content "# Project X\n\n## Overview\n[Description]\n\n## Requirements\n### Functional\n- \n\n### Non-Functional\n- \n\n## Timeline\n\n## Resources"

# 3. Fill in content
gsuite docs append d1 --text "\n\nThis project aims to improve customer onboarding..."
```

### Document to PDF Pipeline

```bash
# 1. Find the document
gsuite docs list --limit 10

# 2. Review content
gsuite docs get d1 --format markdown

# 3. Make final additions
gsuite docs append d1 --text "\n\n---\nDocument finalized on 2024-01-15"

# 4. Export to PDF
gsuite docs export d1 --format pdf

# 5. Upload PDF to shared folder (optional)
gsuite drive list --type folder
gsuite drive upload ./document.pdf --folder f1 --name "Final Report.pdf"
```
