# Sheets Reference

## Commands

```bash
gsuite sheets list [--limit N]
gsuite sheets get <ref>
gsuite sheets read <ref> --range "A1:D10" [--sheet "Sheet1"]
gsuite sheets write <ref> --range "A1:B2" --values '[["a","b"],["c","d"]]'
gsuite sheets append <ref> --values '[["row1col1","row1col2"]]'
gsuite sheets export <ref> --format xlsx|csv|pdf
```

## Gotchas

1. **Values MUST be JSON arrays**
   ```bash
   # WRONG
   --values "a,b,c"

   # CORRECT (each inner array = one row)
   --values '[["a","b","c"]]'
   ```

2. **`append` always targets Sheet1** - Use `write` with explicit range for other sheets

3. **Range formats:**
   - `A1:D10` → First sheet
   - `Sheet1!A1:D10` → Named sheet
   - `'Sheet With Spaces'!A1:D10` → Quoted sheet name

4. **Write overwrites existing data** - No merge; cells in range are replaced

5. **Append adds after last row with data** - Finds last row and adds below

## Examples

### Basic Operations

```bash
# List all spreadsheets
gsuite sheets list

# List with limit
gsuite sheets list --limit 10

# Get spreadsheet metadata
gsuite sheets get s1
```

### Reading Data

```bash
# Read range from first sheet
gsuite sheets read s1 --range "A1:D10"

# Read from named sheet
gsuite sheets read s1 --range "Data!A1:Z100"

# Read from sheet with spaces in name
gsuite sheets read s1 --range "'Sales Data'!A1:F50"

# Read entire column
gsuite sheets read s1 --range "A:A"

# Read entire row
gsuite sheets read s1 --range "1:1"

# Specify sheet parameter
gsuite sheets read s1 --range "A1:D10" --sheet "Sheet2"
```

### Writing Data

```bash
# Write single cell
gsuite sheets write s1 --range "A1" --values '[["Hello"]]'

# Write single row
gsuite sheets write s1 --range "A1:C1" --values '[["Name","Email","Role"]]'

# Write multiple rows
gsuite sheets write s1 --range "A1:C3" --values '[["Name","Email","Role"],["Alice","alice@co.com","Admin"],["Bob","bob@co.com","User"]]'

# Write to specific sheet
gsuite sheets write s1 --range "Sheet2!A1:B2" --values '[["X","Y"],["1","2"]]'

# Write numbers (still as strings in JSON, Sheets converts)
gsuite sheets write s1 --range "A1:C1" --values '[["100","200","300"]]'
```

### Appending Data

```bash
# Append single row
gsuite sheets append s1 --values '[["New Item","new@example.com","Member"]]'

# Append multiple rows
gsuite sheets append s1 --values '[["Row1Col1","Row1Col2"],["Row2Col1","Row2Col2"]]'
```

### Exporting

```bash
# Export as Excel
gsuite sheets export s1 --format xlsx

# Export as CSV
gsuite sheets export s1 --format csv

# Export as PDF
gsuite sheets export s1 --format pdf
```

## Multi-Step Workflows

### Create and Populate Spreadsheet

```bash
# 1. Create spreadsheet via Drive
gsuite drive create --type sheet --name "Sales Tracker"

# 2. Add headers
gsuite sheets write s1 --range "A1:E1" --values '[["Date","Product","Quantity","Price","Total"]]'

# 3. Add initial data
gsuite sheets write s1 --range "A2:E4" --values '[["2024-01-15","Widget A","10","29.99","299.90"],["2024-01-15","Widget B","5","49.99","249.95"],["2024-01-16","Widget A","8","29.99","239.92"]]'

# 4. Share with team
gsuite drive share s1 --email "sales@company.com" --role writer
```

### Append Daily Data

```bash
# 1. Find the spreadsheet
gsuite sheets list --limit 10

# 2. Check current data
gsuite sheets read s1 --range "A1:E10"

# 3. Append today's entries
gsuite sheets append s1 --values '[["2024-01-17","Widget A","12","29.99","359.88"],["2024-01-17","Widget C","3","99.99","299.97"]]'
```

### Read and Process Data

```bash
# 1. Read all data
gsuite sheets read s1 --range "A1:Z1000"

# 2. Read specific columns
gsuite sheets read s1 --range "A:B"

# 3. Read from specific sheet tab
gsuite sheets read s1 --range "Summary!A1:D20"
```

### Update Existing Records

```bash
# 1. Read current data to find position
gsuite sheets read s1 --range "A1:E20"

# 2. Overwrite specific rows (e.g., row 5)
gsuite sheets write s1 --range "A5:E5" --values '[["2024-01-15","Widget A","15","29.99","449.85"]]'
```

### Create Report from Multiple Sheets

```bash
# 1. Read from first sheet
gsuite sheets read s1 --range "Sales!A1:D100"

# 2. Read from second sheet
gsuite sheets read s1 --range "Inventory!A1:C50"

# 3. Read from summary sheet
gsuite sheets read s1 --range "Summary!A1:B10"

# 4. Export final report
gsuite sheets export s1 --format pdf
```

### Backup Sheet Data

```bash
# 1. List spreadsheets
gsuite sheets list

# 2. Export as Excel for backup
gsuite sheets export s1 --format xlsx

# 3. Export as CSV for data processing
gsuite sheets export s1 --format csv
```

### Initialize Template Spreadsheet

```bash
# 1. Create new spreadsheet
gsuite drive create --type sheet --name "Weekly Report Template"

# 2. Add header structure
gsuite sheets write s1 --range "A1:F1" --values '[["Week","Monday","Tuesday","Wednesday","Thursday","Friday"]]'

# 3. Add row labels
gsuite sheets write s1 --range "A2:A6" --values '[["Tasks Completed"],["Hours Worked"],["Blockers"],["Notes"],["Score"]]'

# 4. Share as template
gsuite drive share s1 --email "team@company.com" --role reader
```
