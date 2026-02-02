# Drive Reference

## Commands

```bash
gsuite drive list [--folder <ref>] [--type doc|sheet|slide|folder]
gsuite drive get <ref>
gsuite drive download <ref> [--format pdf|docx|xlsx|csv]
gsuite drive upload <path> [--folder <ref>] [--name "name"]
gsuite drive create --type doc|sheet|slide|folder --name "name"
gsuite drive share <ref> --email "user@example.com" --role reader|writer|commenter
gsuite drive delete <ref> [--permanent]
```

## Gotchas

1. **`--type` values are lowercase** - `doc`, `sheet`, `slide`, `folder` (not `Doc` or `document`)

2. **Delete moves to trash by default** - Use `--permanent` to skip trash (irreversible)

3. **Share roles:** `reader`, `writer`, `commenter` only - cannot transfer ownership

4. **Download formats depend on file type:**
   - Docs: `pdf`, `docx`, `txt`
   - Sheets: `pdf`, `xlsx`, `csv`
   - Slides: `pdf`, `pptx`

## Examples

### Basic Operations

```bash
# List all files
gsuite drive list

# List with limit
gsuite drive list --limit 20

# Filter by type
gsuite drive list --type doc
gsuite drive list --type sheet
gsuite drive list --type folder

# Get file details
gsuite drive get f1
```

### Working with Folders

```bash
# List folders
gsuite drive list --type folder

# List contents of a folder
gsuite drive list --folder f1

# List only docs in a folder
gsuite drive list --folder f1 --type doc

# Create new folder
gsuite drive create --type folder --name "Project Alpha"

# Create nested folder (first list parent, then create)
gsuite drive list --type folder
gsuite drive create --type folder --name "Subfolder"
```

### Uploading Files

```bash
# Upload to root
gsuite drive upload ./report.pdf

# Upload with custom name
gsuite drive upload ./report.pdf --name "Q4 Report 2024"

# Upload to specific folder
gsuite drive list --type folder
gsuite drive upload ./data.xlsx --folder f1

# Upload with name to folder
gsuite drive upload ./presentation.pptx --folder f1 --name "Client Pitch Deck"
```

### Downloading Files

```bash
# Download Google Doc as PDF
gsuite drive list --type doc
gsuite drive download d1 --format pdf

# Download as Word doc
gsuite drive download d1 --format docx

# Download Sheet as CSV
gsuite drive list --type sheet
gsuite drive download s1 --format csv

# Download Sheet as Excel
gsuite drive download s1 --format xlsx
```

### Sharing Files

```bash
# Share as viewer
gsuite drive share f1 --email "colleague@company.com" --role reader

# Share as editor
gsuite drive share f1 --email "collaborator@company.com" --role writer

# Share as commenter
gsuite drive share f1 --email "reviewer@company.com" --role commenter
```

### Deleting Files

```bash
# Move to trash (recoverable)
gsuite drive delete f1

# Permanent delete (irreversible)
gsuite drive delete f1 --permanent
```

### Creating Google Workspace Files

```bash
# Create empty document
gsuite drive create --type doc --name "Meeting Notes"

# Create empty spreadsheet
gsuite drive create --type sheet --name "Budget Tracker"

# Create empty presentation
gsuite drive create --type slide --name "Quarterly Review"

# Create folder
gsuite drive create --type folder --name "2024 Projects"
```

## Multi-Step Workflows

### Organize Project Files

```bash
# 1. Create project folder
gsuite drive create --type folder --name "Project Alpha"

# 2. Create subfolders (f1 is the project folder)
gsuite drive create --type folder --name "Documents"
gsuite drive create --type folder --name "Data"

# 3. Upload files to appropriate folders
gsuite drive list --type folder  # Find folder refs
gsuite drive upload ./spec.pdf --folder f2 --name "Technical Spec"
gsuite drive upload ./metrics.xlsx --folder f3 --name "KPI Metrics"

# 4. Share project folder with team
gsuite drive share f1 --email "team@company.com" --role writer
```

### Export All Docs in Folder as PDF

```bash
# 1. List docs in folder
gsuite drive list --folder f1 --type doc

# 2. Download each as PDF
gsuite drive download d1 --format pdf
gsuite drive download d2 --format pdf
gsuite drive download d3 --format pdf
```

### Backup Spreadsheets

```bash
# 1. List all spreadsheets
gsuite drive list --type sheet

# 2. Download as Excel files
gsuite drive download s1 --format xlsx
gsuite drive download s2 --format xlsx
gsuite drive download s3 --format xlsx
```

### Share Folder with Multiple People

```bash
# 1. Find or create the folder
gsuite drive list --type folder
# or
gsuite drive create --type folder --name "Shared Resources"

# 2. Share with different access levels
gsuite drive share f1 --email "manager@company.com" --role writer
gsuite drive share f1 --email "intern@company.com" --role reader
gsuite drive share f1 --email "contractor@external.com" --role commenter
```

### Move Files Between Folders

```bash
# Note: gsuite-cli doesn't have a move command
# Workflow: Download and re-upload, or use Drive web UI

# Alternative: Download locally, upload to new location
gsuite drive download f1 --format pdf
gsuite drive upload ./downloaded-file.pdf --folder f2
```
