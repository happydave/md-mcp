package markdown

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// LinkIssue represents a single link validation problem.
type LinkIssue struct {
	LineNumber  int    `json:"line_number"`
	LinkText    string `json:"link_text"`
	LinkTarget  string `json:"link_target"`
	IssueType   string `json:"issue_type"`
	Description string `json:"description"`
}

// LinkValidationResult is returned by ValidateLinks.
type LinkValidationResult struct {
	Issues  []LinkIssue `json:"issues"`
	Message string      `json:"message"`
}

var inlineLinkRe = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
var refLinkRe = regexp.MustCompile(`\[([^\]]+)\]\[([^\]]*)\]`)
var nonAlphanumRe = regexp.MustCompile(`[^\w-]`)
var multiHyphenRe = regexp.MustCompile(`-{2,}`)

// ValidateLinks validates all internal links in the file and returns a JSON-encoded result.
func ValidateLinks(filename string) (string, error) {
	content, err := readFile(filename)
	if err != nil {
		return "", err
	}
	lines := splitLines(content)
	srcSlugs := extractSlugs(lines, codeBlockLines(lines))
	dir := filepath.Dir(filename)
	issues := make([]LinkIssue, 0)

	for i, line := range lines {
		lineNum := i + 1
		for _, m := range inlineLinkRe.FindAllStringSubmatch(line, -1) {
			target := m[2]
			if isExternalURL(target) {
				continue
			}
			issues = appendLinkIssues(issues, target, m[1], lineNum, dir, srcSlugs)
		}
		for _, m := range refLinkRe.FindAllStringSubmatch(line, -1) {
			linkText := m[1]
			ref := m[2]
			if ref == "" {
				ref = linkText
			}
			// Skip if this looks like it could overlap with an inline link match
			if strings.Contains(ref, "(") {
				continue
			}
			if isExternalURL(ref) {
				continue
			}
			issues = appendLinkIssues(issues, ref, linkText, lineNum, dir, srcSlugs)
		}
	}

	msg := "No issues found"
	if len(issues) > 0 {
		msg = fmt.Sprintf("Found %d issue(s)", len(issues))
	}
	result := LinkValidationResult{Issues: issues, Message: msg}
	data, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("failed to marshal result: %w", err)
	}
	return string(data), nil
}

func appendLinkIssues(issues []LinkIssue, target, linkText string, lineNum int, dir string, srcSlugs map[string]bool) []LinkIssue {
	filePart, anchor := splitLinkTarget(target)

	if filePart == "" && anchor != "" {
		// Anchor-only: check in source
		if !srcSlugs[gfmSlug(anchor)] {
			issues = append(issues, LinkIssue{
				LineNumber:  lineNum,
				LinkText:    linkText,
				LinkTarget:  target,
				IssueType:   "missing-anchor",
				Description: fmt.Sprintf("anchor not found: #%s", anchor),
			})
		}
		return issues
	}

	if filePart != "" {
		resolved := filepath.Join(dir, filePart)
		if _, err := os.Stat(resolved); err != nil {
			issues = append(issues, LinkIssue{
				LineNumber:  lineNum,
				LinkText:    linkText,
				LinkTarget:  target,
				IssueType:   "broken-file",
				Description: fmt.Sprintf("file not found: %s", filePart),
			})
			return issues
		}
		if anchor != "" {
			if data, rerr := os.ReadFile(resolved); rerr == nil {
				tgtLines := splitLines(string(data))
				tgtSlugs := extractSlugs(tgtLines, codeBlockLines(tgtLines))
				if !tgtSlugs[gfmSlug(anchor)] {
					issues = append(issues, LinkIssue{
						LineNumber:  lineNum,
						LinkText:    linkText,
						LinkTarget:  target,
						IssueType:   "missing-anchor",
						Description: fmt.Sprintf("anchor not found in %s: #%s", filePart, anchor),
					})
				}
			}
		}
	}
	return issues
}

func isExternalURL(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

func splitLinkTarget(target string) (string, string) {
	file, anchor, _ := strings.Cut(target, "#")
	return file, anchor
}

func extractSlugs(lines []string, inBlock []bool) map[string]bool {
	slugs := make(map[string]bool)
	for i, line := range lines {
		if inBlock[i] {
			continue
		}
		m := headingRe.FindStringSubmatch(line)
		if m != nil {
			slugs[gfmSlug(m[2])] = true
		}
	}
	return slugs
}

func gfmSlug(text string) string {
	s := strings.ToLower(text)
	s = strings.ReplaceAll(s, " ", "-")
	s = nonAlphanumRe.ReplaceAllString(s, "")
	s = multiHyphenRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}
