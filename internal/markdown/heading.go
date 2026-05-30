package markdown

import (
	"fmt"
	"regexp"
	"strings"
)

var headingRe = regexp.MustCompile(`^(#{1,6}) (.+)$`)
var numericPrefixRe = regexp.MustCompile(`^\d+ `)

// Heading represents a single markdown heading.
type Heading struct {
	Level      int    `json:"level"`
	Text       string `json:"text"`
	LineNumber int    `json:"line_number"`
}

// ListHeadings returns all headings in the file, excluding those inside code fences.
func ListHeadings(filename string) ([]Heading, error) {
	content, err := readFile(filename)
	if err != nil {
		return nil, err
	}
	lines := splitLines(content)
	inBlock := codeBlockLines(lines)
	headings := make([]Heading, 0)
	for i, line := range lines {
		if inBlock[i] {
			continue
		}
		m := headingRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		headings = append(headings, Heading{
			Level:      len(m[1]),
			Text:       m[2],
			LineNumber: i + 1,
		})
	}
	return headings, nil
}

// RenumberHeadings assigns sequential numbers to all headings, stripping old numeric prefixes first.
// Lines inside fenced code blocks are left unchanged.
// Returns the number of lines changed.
func RenumberHeadings(filename string) (int, error) {
	content, err := readFile(filename)
	if err != nil {
		return 0, err
	}
	lines := splitLines(content)
	inBlock := codeBlockLines(lines)
	counters := make(map[int]int)
	changed := 0
	for i, line := range lines {
		if inBlock[i] {
			continue
		}
		m := headingRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		level := len(m[1])
		text := numericPrefixRe.ReplaceAllString(m[2], "")
		for l := level + 1; l <= 6; l++ {
			delete(counters, l)
		}
		counters[level]++
		newLine := fmt.Sprintf("%s %d %s", m[1], counters[level], text)
		if newLine != line {
			lines[i] = newLine
			changed++
		}
	}
	return changed, atomicWrite(filename, strings.Join(lines, "\n"))
}

// PromoteHeading removes one # from the heading at lineNumber (1-indexed).
// Returns an error if the line is inside a code fence, is not a heading, or is already H1.
func PromoteHeading(filename string, lineNumber int) error {
	content, err := readFile(filename)
	if err != nil {
		return err
	}
	lines := splitLines(content)
	if err := validateLineNumber(lineNumber, len(lines)); err != nil {
		return err
	}
	idx := lineNumber - 1
	inBlock := codeBlockLines(lines)
	if inBlock[idx] {
		return fmt.Errorf("line %d is not a heading", lineNumber)
	}
	m := headingRe.FindStringSubmatch(lines[idx])
	if m == nil {
		return fmt.Errorf("line %d is not a heading", lineNumber)
	}
	level := len(m[1])
	if level == 1 {
		return fmt.Errorf("line %d is already H1 and cannot be promoted", lineNumber)
	}
	lines[idx] = strings.Repeat("#", level-1) + " " + m[2]
	return atomicWrite(filename, strings.Join(lines, "\n"))
}

// DemoteHeading adds one # to the heading at lineNumber (1-indexed).
// Returns an error if the line is inside a code fence, is not a heading, or is already H6.
func DemoteHeading(filename string, lineNumber int) error {
	content, err := readFile(filename)
	if err != nil {
		return err
	}
	lines := splitLines(content)
	if err := validateLineNumber(lineNumber, len(lines)); err != nil {
		return err
	}
	idx := lineNumber - 1
	inBlock := codeBlockLines(lines)
	if inBlock[idx] {
		return fmt.Errorf("line %d is not a heading", lineNumber)
	}
	m := headingRe.FindStringSubmatch(lines[idx])
	if m == nil {
		return fmt.Errorf("line %d is not a heading", lineNumber)
	}
	level := len(m[1])
	if level >= 6 {
		return fmt.Errorf("line %d is already H6 and cannot be demoted", lineNumber)
	}
	lines[idx] = strings.Repeat("#", level+1) + " " + m[2]
	return atomicWrite(filename, strings.Join(lines, "\n"))
}
