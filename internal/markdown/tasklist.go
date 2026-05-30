package markdown

import (
	"fmt"
	"regexp"
	"strings"
)

var taskItemRe = regexp.MustCompile(`^(\s*-\s+)\[([ xX])\](.*)$`)
var fenceRe = regexp.MustCompile(`^(` + "```" + `|~~~)`)

// ToggleTaskList toggles task list items in the file.
// If lineNumber > 0, toggles only that line (returns error if not a task item).
// If lineNumber == 0, toggles all task items, skipping those inside fenced code blocks.
// Returns the count of items toggled.
func ToggleTaskList(filename string, lineNumber int) (int, error) {
	content, err := readFile(filename)
	if err != nil {
		return 0, err
	}
	lines := splitLines(content)

	if lineNumber > 0 {
		if err := validateLineNumber(lineNumber, len(lines)); err != nil {
			return 0, err
		}
		idx := lineNumber - 1
		toggled, newLine := toggleLine(lines[idx])
		if !toggled {
			return 0, fmt.Errorf("line %d is not a task list item", lineNumber)
		}
		lines[idx] = newLine
		return 1, atomicWrite(filename, strings.Join(lines, "\n"))
	}

	// Toggle all task items, skipping code fences
	count := 0
	inBlock := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if fenceRe.MatchString(trimmed) {
			inBlock = !inBlock
			continue
		}
		if inBlock {
			continue
		}
		if toggled, newLine := toggleLine(line); toggled {
			lines[i] = newLine
			count++
		}
	}
	return count, atomicWrite(filename, strings.Join(lines, "\n"))
}

func toggleLine(line string) (bool, string) {
	m := taskItemRe.FindStringSubmatch(line)
	if m == nil {
		return false, line
	}
	newState := "x"
	if m[2] != " " {
		newState = " "
	}
	return true, m[1] + "[" + newState + "]" + m[3]
}
