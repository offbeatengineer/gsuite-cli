# Slides Reference

## Commands

```bash
gsuite slides list [--limit N]
gsuite slides get <ref>
gsuite slides create --title "title"
gsuite slides add-slide <ref> [--layout blank|title|title-body|section]
gsuite slides export <ref> --format pdf|pptx
```

## Gotchas

1. **Layout options:**
   - `blank`: Empty slide
   - `title`: Title only
   - `title-body`: Title with content area (most common)
   - `section`: Section header/divider

2. **Export formats:**
   - `pdf`: For sharing/printing (read-only)
   - `pptx`: For editing in PowerPoint

3. **No direct content editing** - Use `add-slide` to add slides; edit content via Slides web UI

4. **Slides are added at the end** - New slides append to presentation

## Examples

### Basic Operations

```bash
# List all presentations
gsuite slides list

# List with limit
gsuite slides list --limit 10

# Get presentation metadata
gsuite slides get p1
```

### Creating Presentations

```bash
# Create empty presentation
gsuite slides create --title "Q4 Review"

# Create with descriptive title
gsuite slides create --title "Product Roadmap 2024"
```

### Adding Slides

```bash
# Add title slide
gsuite slides add-slide p1 --layout title

# Add content slide
gsuite slides add-slide p1 --layout title-body

# Add section divider
gsuite slides add-slide p1 --layout section

# Add blank slide
gsuite slides add-slide p1 --layout blank

# Add multiple slides
gsuite slides add-slide p1 --layout title
gsuite slides add-slide p1 --layout title-body
gsuite slides add-slide p1 --layout title-body
gsuite slides add-slide p1 --layout section
gsuite slides add-slide p1 --layout title-body
```

### Exporting Presentations

```bash
# Export as PDF (for sharing)
gsuite slides export p1 --format pdf

# Export as PowerPoint (for editing)
gsuite slides export p1 --format pptx
```

## Multi-Step Workflows

### Create Presentation Structure

```bash
# 1. Create presentation
gsuite slides create --title "Quarterly Business Review"

# 2. Add title slide
gsuite slides add-slide p1 --layout title

# 3. Add agenda slide
gsuite slides add-slide p1 --layout title-body

# 4. Add section: Financials
gsuite slides add-slide p1 --layout section
gsuite slides add-slide p1 --layout title-body
gsuite slides add-slide p1 --layout title-body

# 5. Add section: Operations
gsuite slides add-slide p1 --layout section
gsuite slides add-slide p1 --layout title-body

# 6. Add section: Next Steps
gsuite slides add-slide p1 --layout section
gsuite slides add-slide p1 --layout title-body

# 7. Share with team
gsuite drive share p1 --email "team@company.com" --role writer
```

### Prepare for External Sharing

```bash
# 1. Find presentation
gsuite slides list --limit 10

# 2. Review metadata
gsuite slides get p1

# 3. Export as PDF
gsuite slides export p1 --format pdf

# 4. Upload PDF to shared folder
gsuite drive list --type folder
gsuite drive upload ./presentation.pdf --folder f1 --name "Q4 Review - Final.pdf"
```

### Create Template Deck

```bash
# 1. Create template
gsuite slides create --title "Meeting Template"

# 2. Add standard structure
gsuite slides add-slide p1 --layout title      # Title slide
gsuite slides add-slide p1 --layout title-body # Agenda
gsuite slides add-slide p1 --layout title-body # Discussion 1
gsuite slides add-slide p1 --layout title-body # Discussion 2
gsuite slides add-slide p1 --layout title-body # Action Items
gsuite slides add-slide p1 --layout title-body # Next Steps

# 3. Share as view-only template
gsuite drive share p1 --email "team@company.com" --role reader
```

### Export for PowerPoint Editing

```bash
# 1. Find presentation
gsuite slides list

# 2. Export as pptx
gsuite slides export p1 --format pptx

# 3. (User edits in PowerPoint locally)

# 4. Re-upload edited version
gsuite drive upload ./edited-presentation.pptx --name "Updated Deck"
```

### Batch Create Presentations

```bash
# Create multiple presentations for different topics
gsuite slides create --title "Project Alpha - Kickoff"
gsuite slides create --title "Project Beta - Status"
gsuite slides create --title "Project Gamma - Proposal"

# Add basic structure to each
gsuite slides list --limit 3

# Add slides to first (p1)
gsuite slides add-slide p1 --layout title
gsuite slides add-slide p1 --layout title-body
gsuite slides add-slide p1 --layout title-body

# Add slides to second (p2)
gsuite slides add-slide p2 --layout title
gsuite slides add-slide p2 --layout title-body

# Add slides to third (p3)
gsuite slides add-slide p3 --layout title
gsuite slides add-slide p3 --layout title-body
gsuite slides add-slide p3 --layout title-body
gsuite slides add-slide p3 --layout title-body
```
