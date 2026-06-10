package markdown

import (
	"fmt"
	"regexp"
	"strings"
)

// SetFrontmatter sets a top-level YAML frontmatter key. If the key exists it is replaced in
// place; if the frontmatter block exists but lacks the key, the field is inserted before the
// closing delimiter; if there is no frontmatter block, one is created at the top of the file.
// Only top-level (unindented) keys are matched. The value is written verbatim — the caller is
// responsible for any YAML quoting.
func SetFrontmatter(filename, key, value string) error {
	content, err := readFile(filename)
	if err != nil {
		return err
	}
	lines := splitLines(content)
	keyRe := regexp.MustCompile(`^` + regexp.QuoteMeta(key) + `\s*:`)
	field := key + ": " + value

	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		closing := -1
		for i := 1; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) == "---" {
				closing = i
				break
			}
		}
		if closing == -1 {
			return fmt.Errorf("unterminated frontmatter block in %s", filename)
		}
		for i := 1; i < closing; i++ {
			if keyRe.MatchString(lines[i]) {
				lines[i] = field
				return atomicWrite(filename, strings.Join(lines, "\n"))
			}
		}
		result := make([]string, 0, len(lines)+1)
		result = append(result, lines[:closing]...)
		result = append(result, field)
		result = append(result, lines[closing:]...)
		return atomicWrite(filename, strings.Join(result, "\n"))
	}

	// No frontmatter block — create one at the top.
	header := []string{"---", field, "---", ""}
	result := make([]string, 0, len(header)+len(lines))
	result = append(result, header...)
	result = append(result, lines...)
	return atomicWrite(filename, strings.Join(result, "\n"))
}
