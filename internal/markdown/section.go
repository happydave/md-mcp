package markdown

import (
	"fmt"
	"strings"
)

// ReadSection extracts the section starting with the given heading text (case-insensitive).
// Returns content from the heading line up to (not including) the next heading of equal or
// shallower depth (level number ≤ matched level), or end of file.
func ReadSection(filename, heading string) (string, error) {
	content, err := readFile(filename)
	if err != nil {
		return "", err
	}
	lines := splitLines(content)
	start, level, err := findHeadingIdx(lines, heading)
	if err != nil {
		return "", err
	}
	end := sectionEnd(lines, start, level)
	return strings.Join(lines[start:end], "\n"), nil
}

// ReplaceSection replaces the named section with newContent (which must include the heading line).
// The file is only written if the heading is found and the write succeeds.
func ReplaceSection(filename, heading, newContent string) error {
	content, err := readFile(filename)
	if err != nil {
		return err
	}
	lines := splitLines(content)
	start, level, err := findHeadingIdx(lines, heading)
	if err != nil {
		return err
	}
	end := sectionEnd(lines, start, level)
	replacement := splitLines(newContent)
	result := make([]string, 0, len(lines)-(end-start)+len(replacement))
	result = append(result, lines[:start]...)
	result = append(result, replacement...)
	result = append(result, lines[end:]...)
	return atomicWrite(filename, strings.Join(result, "\n"))
}

// findHeadingIdx returns the 0-indexed line index and level of the first matching heading.
// Headings inside code fences are skipped.
func findHeadingIdx(lines []string, heading string) (int, int, error) {
	inBlock := codeBlockLines(lines)
	target := strings.ToLower(strings.TrimSpace(heading))
	for i, line := range lines {
		if inBlock[i] {
			continue
		}
		m := headingRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		if strings.ToLower(m[2]) == target {
			return i, len(m[1]), nil
		}
	}
	return 0, 0, fmt.Errorf("heading not found: %s", heading)
}

// sectionEnd returns the 0-indexed line index one past the end of the section.
// A section ends at the next heading whose level number ≤ the matched heading's level.
func sectionEnd(lines []string, start, level int) int {
	inBlock := codeBlockLines(lines)
	for i := start + 1; i < len(lines); i++ {
		if inBlock[i] {
			continue
		}
		m := headingRe.FindStringSubmatch(lines[i])
		if m != nil && len(m[1]) <= level {
			return i
		}
	}
	return len(lines)
}
