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

// AppendToSection inserts content at the end of the named section — after its last
// non-blank line and before the next heading of equal or shallower depth. Use it to add a
// list item or paragraph without rewriting the whole section. Content is inserted verbatim;
// the caller controls any leading blank line.
func AppendToSection(filename, heading, content string) error {
	fileContent, err := readFile(filename)
	if err != nil {
		return err
	}
	lines := splitLines(fileContent)
	start, level, err := findHeadingIdx(lines, heading)
	if err != nil {
		return err
	}
	end := sectionEnd(lines, start, level)
	// Insert after the last non-blank line within the section body (or right after the
	// heading if the body is empty), so the new content stays attached to the section
	// rather than landing after its trailing blank lines.
	insertAt := start
	for i := end - 1; i > start; i-- {
		if strings.TrimSpace(lines[i]) != "" {
			insertAt = i
			break
		}
	}
	newLines := splitLines(content)
	result := make([]string, 0, len(lines)+len(newLines))
	result = append(result, lines[:insertAt+1]...)
	result = append(result, newLines...)
	result = append(result, lines[insertAt+1:]...)
	return atomicWrite(filename, strings.Join(result, "\n"))
}

// MoveSection moves the named section from srcFile to the end of destFile. Both files are
// read and validated before any write. It is NOT atomic across files: the destination is
// written first, then the source — so an interrupted move leaves a duplicate, never a loss.
// The section is appended after one blank line, with a single trailing newline.
func MoveSection(srcFile, heading, destFile string) error {
	srcContent, err := readFile(srcFile)
	if err != nil {
		return err
	}
	destContent, err := readFile(destFile)
	if err != nil {
		return err
	}
	lines := splitLines(srcContent)
	start, level, err := findHeadingIdx(lines, heading)
	if err != nil {
		return err
	}
	end := sectionEnd(lines, start, level)
	section := strings.TrimRight(strings.Join(lines[start:end], "\n"), "\n")

	// Destination: existing content + one blank line + the section + trailing newline.
	trimmedDest := strings.TrimRight(destContent, "\n")
	newDest := section + "\n"
	if trimmedDest != "" {
		newDest = trimmedDest + "\n\n" + section + "\n"
	}

	// Source with the section removed.
	remaining := make([]string, 0, len(lines)-(end-start))
	remaining = append(remaining, lines[:start]...)
	remaining = append(remaining, lines[end:]...)

	// Destination first (failure here leaves the source untouched), then source.
	if err := atomicWrite(destFile, newDest); err != nil {
		return err
	}
	return atomicWrite(srcFile, strings.Join(remaining, "\n"))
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
