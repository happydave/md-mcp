package markdown

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func validateMarkdownFile(filename string) error {
	if !strings.HasSuffix(strings.ToLower(filename), ".md") {
		return fmt.Errorf("unsupported file type: only .md files are supported")
	}
	return nil
}

func readFile(filename string) (string, error) {
	if err := validateMarkdownFile(filename); err != nil {
		return "", err
	}
	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("file not found: %s", filename)
		}
		return "", fmt.Errorf("failed to read file %s: %w", filename, err)
	}
	return string(data), nil
}

func atomicWrite(filename, content string) error {
	dir := filepath.Dir(filename)
	tmp, err := os.CreateTemp(dir, ".md-mcp-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpName := tmp.Name()
	if _, werr := tmp.WriteString(content); werr != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("failed to write temp file: %w", werr)
	}
	if cerr := tmp.Close(); cerr != nil {
		os.Remove(tmpName)
		return fmt.Errorf("failed to close temp file: %w", cerr)
	}
	if rerr := os.Rename(tmpName, filename); rerr != nil {
		os.Remove(tmpName)
		return fmt.Errorf("failed to rename temp file: %w", rerr)
	}
	return nil
}

// splitLines splits content into lines. A trailing newline produces a trailing empty string,
// which round-trips correctly through strings.Join(lines, "\n").
func splitLines(content string) []string {
	return strings.Split(content, "\n")
}

// codeBlockLines returns a boolean slice marking which lines are inside a fenced code block.
// The fence delimiter lines themselves are NOT marked; only interior lines are.
func codeBlockLines(lines []string) []bool {
	mask := make([]bool, len(lines))
	inside := false
	var fence string
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !inside {
			if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
				inside = true
				fence = trimmed[:3]
			}
		} else {
			if strings.HasPrefix(trimmed, fence) {
				inside = false
			} else {
				mask[i] = true
			}
		}
	}
	return mask
}

func validateLineNumber(lineNumber, total int) error {
	if lineNumber <= 0 || lineNumber > total {
		return fmt.Errorf("invalid line number %d: document has %d lines", lineNumber, total)
	}
	return nil
}
