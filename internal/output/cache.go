package output

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// CacheThreshold is the minimum size (bytes) for content to be cached
	CacheThreshold = 1024 // 1KB
	// PreviewLength is the maximum length of the preview
	PreviewLength = 200
	// CacheDirBase is the base directory name for cached files
	CacheDirBase = ".gsuite-cli/cache"
)

// CacheInfo contains metadata about a cached file
type CacheInfo struct {
	Path    string `json:"path"`
	Lines   int    `json:"lines"`
	Bytes   int    `json:"bytes"`
	Preview string `json:"preview"`
}

// CacheManager handles caching of large content
type CacheManager struct {
	cacheDir string
	profile  string
}

// NewCacheManager creates a new cache manager for the given profile
func NewCacheManager(profile string) *CacheManager {
	if profile == "" {
		profile = "default"
	}
	return &CacheManager{
		cacheDir: filepath.Join(CacheDirBase, profile),
		profile:  profile,
	}
}

// ensureCacheDir creates the cache directory if it doesn't exist
func (cm *CacheManager) ensureCacheDir() error {
	return os.MkdirAll(cm.cacheDir, 0755)
}

// GetExportPath returns the full path for an exported file and ensures the cache directory exists
func (cm *CacheManager) GetExportPath(filename string) (string, error) {
	if err := cm.ensureCacheDir(); err != nil {
		return "", err
	}
	// Sanitize filename to remove path separators and other problematic characters
	sanitized := sanitizeID(filename)
	return filepath.Join(cm.cacheDir, sanitized), nil
}

// GetAttachmentPath returns the full path for an attachment file and ensures the cache directory exists
// The path includes the message ID to handle duplicate filenames across messages
func (cm *CacheManager) GetAttachmentPath(messageID, filename string) (string, error) {
	if err := cm.ensureCacheDir(); err != nil {
		return "", err
	}
	// Sanitize both messageID and filename
	sanitizedMsgID := sanitizeID(messageID)
	sanitizedFilename := sanitizeID(filename)
	// Use format: attachment-{msgID}-{filename}
	finalFilename := fmt.Sprintf("attachment-%s-%s", sanitizedMsgID, sanitizedFilename)
	return filepath.Join(cm.cacheDir, finalFilename), nil
}

// ShouldCache returns true if content should be cached (based on size threshold)
func (cm *CacheManager) ShouldCache(content string) bool {
	return len(content) >= CacheThreshold
}

// CacheGmail caches email content in a partial-read friendly format
func (cm *CacheManager) CacheGmail(messageID, subject, from, to, date, body string) (*CacheInfo, error) {
	if err := cm.ensureCacheDir(); err != nil {
		return nil, err
	}

	timestamp := time.Now().Unix()
	filename := fmt.Sprintf("gmail-%s-%d.txt", sanitizeID(messageID), timestamp)
	path := filepath.Join(cm.cacheDir, filename)

	// Format: headers followed by body
	var content strings.Builder
	content.WriteString(fmt.Sprintf("Subject: %s\n", subject))
	content.WriteString(fmt.Sprintf("From: %s\n", from))
	content.WriteString(fmt.Sprintf("To: %s\n", to))
	content.WriteString(fmt.Sprintf("Date: %s\n", date))
	content.WriteString("---\n")
	content.WriteString(body)

	contentStr := content.String()
	if err := os.WriteFile(path, []byte(contentStr), 0644); err != nil {
		return nil, err
	}

	return &CacheInfo{
		Path:    path,
		Lines:   countLines(contentStr),
		Bytes:   len(contentStr),
		Preview: generatePreview(body),
	}, nil
}

// CacheDocs caches document content (markdown or text)
func (cm *CacheManager) CacheDocs(docID, content string, isMarkdown bool) (*CacheInfo, error) {
	if err := cm.ensureCacheDir(); err != nil {
		return nil, err
	}

	timestamp := time.Now().Unix()
	ext := ".txt"
	if isMarkdown {
		ext = ".md"
	}
	filename := fmt.Sprintf("docs-%s-%d%s", sanitizeID(docID), timestamp, ext)
	path := filepath.Join(cm.cacheDir, filename)

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return nil, err
	}

	return &CacheInfo{
		Path:    path,
		Lines:   countLines(content),
		Bytes:   len(content),
		Preview: generatePreview(content),
	}, nil
}

// CacheSheets caches spreadsheet data as CSV
func (cm *CacheManager) CacheSheets(sheetID, rangeSpec string, data [][]interface{}) (*CacheInfo, error) {
	if err := cm.ensureCacheDir(); err != nil {
		return nil, err
	}

	timestamp := time.Now().Unix()
	rangePart := sanitizeID(rangeSpec)
	if rangePart == "" {
		rangePart = "all"
	}
	filename := fmt.Sprintf("sheets-%s-%s-%d.csv", sanitizeID(sheetID), rangePart, timestamp)
	path := filepath.Join(cm.cacheDir, filename)

	file, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Convert [][]interface{} to [][]string for CSV
	for _, row := range data {
		strRow := make([]string, len(row))
		for i, cell := range row {
			strRow[i] = fmt.Sprintf("%v", cell)
		}
		if err := writer.Write(strRow); err != nil {
			return nil, err
		}
	}
	writer.Flush()

	// Read back file info
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	// Generate preview from first few rows
	preview := generateCSVPreview(data)

	return &CacheInfo{
		Path:    path,
		Lines:   len(data),
		Bytes:   int(info.Size()),
		Preview: preview,
	}, nil
}

// Cleanup removes cached files older than maxAge
func (cm *CacheManager) Cleanup(maxAge time.Duration) (int, error) {
	entries, err := os.ReadDir(cm.cacheDir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}

	cutoff := time.Now().Add(-maxAge)
	removed := 0

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		if info.ModTime().Before(cutoff) {
			path := filepath.Join(cm.cacheDir, entry.Name())
			if err := os.Remove(path); err == nil {
				removed++
			}
		}
	}

	return removed, nil
}

// CleanupAll removes all cached files
func (cm *CacheManager) CleanupAll() (int, error) {
	entries, err := os.ReadDir(cm.cacheDir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}

	removed := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		path := filepath.Join(cm.cacheDir, entry.Name())
		if err := os.Remove(path); err == nil {
			removed++
		}
	}

	return removed, nil
}

// ListCachedFiles returns a list of cached files with their info
func (cm *CacheManager) ListCachedFiles() ([]map[string]interface{}, error) {
	entries, err := os.ReadDir(cm.cacheDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []map[string]interface{}{}, nil
		}
		return nil, err
	}

	files := make([]map[string]interface{}, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		files = append(files, map[string]interface{}{
			"name":     entry.Name(),
			"path":     filepath.Join(cm.cacheDir, entry.Name()),
			"bytes":    info.Size(),
			"modified": info.ModTime().Format(time.RFC3339),
		})
	}

	return files, nil
}

// Helper functions

func sanitizeID(id string) string {
	// Replace characters that aren't safe for filenames
	replacer := strings.NewReplacer(
		"/", "-",
		"\\", "-",
		":", "-",
		"!", "-",
		"*", "-",
		"?", "-",
		"\"", "-",
		"<", "-",
		">", "-",
		"|", "-",
	)
	return replacer.Replace(id)
}

func countLines(content string) int {
	if content == "" {
		return 0
	}
	lines := strings.Count(content, "\n")
	// Add 1 if content doesn't end with newline
	if !strings.HasSuffix(content, "\n") {
		lines++
	}
	return lines
}

func generatePreview(content string) string {
	if len(content) <= PreviewLength {
		return content
	}
	// Try to cut at a word boundary
	preview := content[:PreviewLength]
	lastSpace := strings.LastIndex(preview, " ")
	if lastSpace > PreviewLength/2 {
		preview = preview[:lastSpace]
	}
	return preview + "..."
}

func generateCSVPreview(data [][]interface{}) string {
	if len(data) == 0 {
		return ""
	}

	var preview strings.Builder
	maxRows := 3
	if len(data) < maxRows {
		maxRows = len(data)
	}

	for i := 0; i < maxRows; i++ {
		row := data[i]
		rowStr := make([]string, len(row))
		for j, cell := range row {
			rowStr[j] = fmt.Sprintf("%v", cell)
		}
		preview.WriteString(strings.Join(rowStr, ","))
		if i < maxRows-1 {
			preview.WriteString("\n")
		}
	}

	if len(data) > maxRows {
		preview.WriteString(fmt.Sprintf("\n... (%d more rows)", len(data)-maxRows))
	}

	return preview.String()
}

// GetCSVContentSize estimates the size of CSV content from data
func GetCSVContentSize(data [][]interface{}) int {
	size := 0
	for _, row := range data {
		for _, cell := range row {
			size += len(fmt.Sprintf("%v", cell)) + 1 // +1 for comma/newline
		}
	}
	return size
}
