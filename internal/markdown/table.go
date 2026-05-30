package markdown

import (
	"fmt"
	"strings"
)

// FormatTables aligns all markdown tables in the file by padding columns to their maximum width.
// Malformed tables are skipped silently. Returns the number of tables formatted.
func FormatTables(filename string) (int, error) {
	content, err := readFile(filename)
	if err != nil {
		return 0, err
	}
	lines := splitLines(content)
	tables := findTableBounds(lines)
	formatted := 0
	for _, t := range tables {
		result := formatSingleTable(lines, t[0], t[1])
		if result != nil {
			for k, l := range result {
				lines[t[0]+k] = l
			}
			formatted++
		}
	}
	return formatted, atomicWrite(filename, strings.Join(lines, "\n"))
}

// InsertTable inserts a skeleton table into the file.
// position=nil appends to end; otherwise inserts after line position (1-indexed; 0 = before first line).
// Returns the number of lines inserted.
func InsertTable(filename string, rows, columns int, position *int, hasHeader bool) (int, error) {
	if rows < 1 || columns < 1 {
		return 0, fmt.Errorf("rows and columns must be >= 1")
	}
	content, err := readFile(filename)
	if err != nil {
		return 0, err
	}
	lines := splitLines(content)
	tableLines := generateTable(rows, columns, hasHeader)

	var insertIdx int
	if position == nil {
		insertIdx = len(lines)
	} else {
		pos := *position
		if pos < 0 || pos > len(lines) {
			return 0, fmt.Errorf("invalid position %d: document has %d lines", pos, len(lines))
		}
		insertIdx = pos
	}

	newLines := make([]string, 0, len(lines)+len(tableLines))
	newLines = append(newLines, lines[:insertIdx]...)
	newLines = append(newLines, tableLines...)
	newLines = append(newLines, lines[insertIdx:]...)
	return len(tableLines), atomicWrite(filename, strings.Join(newLines, "\n"))
}

func findTableBounds(lines []string) [][2]int {
	var tables [][2]int
	i := 0
	for i < len(lines) {
		if !strings.Contains(lines[i], "|") {
			i++
			continue
		}
		start := i
		j := i + 1
		for j < len(lines) && strings.TrimSpace(lines[j]) != "" {
			if !strings.Contains(lines[j], "|") && !isSeparator(lines[j]) {
				break
			}
			j++
		}
		end := j - 1
		if end > start {
			tables = append(tables, [2]int{start, end})
			i = j
		} else {
			i++
		}
	}
	return tables
}

func isSeparator(line string) bool {
	trimmed := strings.TrimSpace(line)
	if !strings.Contains(trimmed, "-") {
		return false
	}
	for _, ch := range trimmed {
		if ch != '-' && ch != ':' && ch != '|' && ch != ' ' {
			return false
		}
	}
	return true
}

func formatSingleTable(lines []string, start, end int) []string {
	rows := make([][]string, 0, end-start+1)
	for i := start; i <= end; i++ {
		cells := parseRow(lines[i])
		if cells == nil {
			return nil
		}
		rows = append(rows, cells)
	}
	if len(rows) < 2 {
		return nil
	}
	colCount := 0
	for _, r := range rows {
		if len(r) > colCount {
			colCount = len(r)
		}
	}
	maxWidths := make([]int, colCount)
	for _, r := range rows {
		for c, cell := range r {
			if len(cell) > maxWidths[c] {
				maxWidths[c] = len(cell)
			}
		}
	}
	out := make([]string, len(rows))
	for ri, row := range rows {
		sep := isSeparator(lines[start+ri])
		cells := make([]string, colCount)
		for c := 0; c < colCount; c++ {
			cell := ""
			if c < len(row) {
				cell = row[c]
			}
			w := maxWidths[c]
			if sep {
				cells[c] = formatSepCell(cell, w)
			} else {
				cells[c] = fmt.Sprintf(" %-*s ", w, cell)
			}
		}
		out[ri] = "|" + strings.Join(cells, "|") + "|"
	}
	return out
}

func parseRow(line string) []string {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "|") || !strings.HasSuffix(trimmed, "|") {
		return nil
	}
	inner := trimmed[1 : len(trimmed)-1]
	parts := strings.Split(inner, "|")
	cells := make([]string, len(parts))
	for i, p := range parts {
		cells[i] = strings.TrimSpace(p)
	}
	return cells
}

func formatSepCell(cell string, maxWidth int) string {
	trimmed := strings.TrimSpace(cell)
	leftColon := strings.HasPrefix(trimmed, ":")
	rightColon := strings.HasSuffix(trimmed, ":") && !leftColon
	w := maxWidth
	if w < 1 {
		w = 1
	}
	base := strings.Repeat("-", w)
	if leftColon {
		base = ":" + base
	}
	if rightColon {
		base = base + ":"
	}
	return " " + base + " "
}

func generateTable(rows, columns int, hasHeader bool) []string {
	var lines []string
	if hasHeader {
		headers := make([]string, columns)
		for i := range headers {
			headers[i] = fmt.Sprintf("Column %d", i+1)
		}
		lines = append(lines, "| "+strings.Join(headers, " | ")+" |")
		seps := make([]string, columns)
		for i := range seps {
			seps[i] = "-"
		}
		lines = append(lines, "| "+strings.Join(seps, " | ")+" |")
	}
	empty := make([]string, columns)
	for r := 0; r < rows; r++ {
		lines = append(lines, "| "+strings.Join(empty, " | ")+" |")
	}
	return lines
}
