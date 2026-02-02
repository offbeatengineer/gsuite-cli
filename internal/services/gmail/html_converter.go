package gmail

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/table"
)

// HTMLConverter converts HTML email content to Markdown
type HTMLConverter struct {
	attachments []Attachment
}

// NewHTMLConverter creates a new HTML to Markdown converter with email-specific settings
func NewHTMLConverter(attachments []Attachment) *HTMLConverter {
	return &HTMLConverter{
		attachments: attachments,
	}
}

// Convert transforms HTML content to Markdown, handling CID references and cleanup
func (h *HTMLConverter) Convert(html string) (string, error) {
	// Replace CID references with attachment placeholders before conversion
	html = h.replaceCIDReferences(html)

	// Create converter with table plugin for proper table support
	conv := converter.NewConverter(
		converter.WithPlugins(
			base.NewBasePlugin(),
			commonmark.NewCommonmarkPlugin(),
			table.NewTablePlugin(),
		),
	)

	// Convert HTML to Markdown
	markdown, err := conv.ConvertString(html)
	if err != nil {
		return "", fmt.Errorf("failed to convert HTML to Markdown: %w", err)
	}

	// Clean up the Markdown output
	markdown = h.cleanupMarkdown(markdown)

	return markdown, nil
}

// replaceCIDReferences replaces cid: URLs with attachment placeholders
func (h *HTMLConverter) replaceCIDReferences(html string) string {
	// Match src="cid:xxx" or src='cid:xxx' patterns
	cidPattern := regexp.MustCompile(`(?i)(<img[^>]*\ssrc=["'])cid:([^"']+)(["'][^>]*>)`)

	return cidPattern.ReplaceAllStringFunc(html, func(match string) string {
		// Extract the CID from the match
		submatches := cidPattern.FindStringSubmatch(match)
		if len(submatches) < 3 {
			return match
		}

		cid := submatches[2]
		// CID may be wrapped in angle brackets like <xxx@yyy>
		cid = strings.Trim(cid, "<>")

		// Find matching attachment by Content-ID
		for _, att := range h.attachments {
			attCID := strings.Trim(att.ContentID, "<>")
			if attCID == cid || strings.Contains(attCID, cid) || strings.Contains(cid, attCID) {
				return fmt.Sprintf("[Inline Image: attachment %d (%s)]", att.Index, att.Filename)
			}
		}

		// No matching attachment found, use generic placeholder
		return "[Inline Image]"
	})
}

// cleanupMarkdown removes excessive whitespace and formatting artifacts
func (h *HTMLConverter) cleanupMarkdown(markdown string) string {
	// Normalize line endings
	markdown = strings.ReplaceAll(markdown, "\r\n", "\n")

	// Replace sequences of more than 2 blank lines with exactly 2
	multipleBlankLines := regexp.MustCompile(`\n{4,}`)
	markdown = multipleBlankLines.ReplaceAllString(markdown, "\n\n\n")

	// Remove trailing whitespace from lines
	lines := strings.Split(markdown, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	markdown = strings.Join(lines, "\n")

	// Trim leading and trailing whitespace
	markdown = strings.TrimSpace(markdown)

	return markdown
}

// stripHTMLTags removes HTML tags and returns plain text
// Used as fallback when only HTML is available but text format is requested
func stripHTMLTags(html string) string {
	// Remove script and style elements entirely
	scriptPattern := regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	html = scriptPattern.ReplaceAllString(html, "")

	stylePattern := regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	html = stylePattern.ReplaceAllString(html, "")

	// Replace common block elements with newlines
	blockTags := []string{"</p>", "</div>", "</tr>", "</li>", "<br>", "<br/>", "<br />"}
	for _, tag := range blockTags {
		html = strings.ReplaceAll(html, tag, "\n")
		html = strings.ReplaceAll(html, strings.ToUpper(tag), "\n")
	}

	// Remove all remaining HTML tags
	tagPattern := regexp.MustCompile(`<[^>]*>`)
	text := tagPattern.ReplaceAllString(html, "")

	// Decode common HTML entities
	text = strings.ReplaceAll(text, "&nbsp;", " ")
	text = strings.ReplaceAll(text, "&amp;", "&")
	text = strings.ReplaceAll(text, "&lt;", "<")
	text = strings.ReplaceAll(text, "&gt;", ">")
	text = strings.ReplaceAll(text, "&quot;", "\"")
	text = strings.ReplaceAll(text, "&#39;", "'")
	text = strings.ReplaceAll(text, "&apos;", "'")

	// Clean up whitespace
	// Replace multiple spaces with single space
	multipleSpaces := regexp.MustCompile(`[ \t]+`)
	text = multipleSpaces.ReplaceAllString(text, " ")

	// Replace multiple newlines with double newline
	multipleNewlines := regexp.MustCompile(`\n{3,}`)
	text = multipleNewlines.ReplaceAllString(text, "\n\n")

	// Trim each line
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	text = strings.Join(lines, "\n")

	return strings.TrimSpace(text)
}
