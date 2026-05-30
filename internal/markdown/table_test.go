package markdown

import (
	"os"
	"strings"
	"testing"
)

func TestFormatTables(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
		count int
	}{
		{
			name:  "single table aligned",
			input: "| A | B |\n| - | - |\n| short | longer value |",
			want:  "| A     | B            |\n| ----- | ------------ |\n| short | longer value |",
			count: 1,
		},
		{
			name:  "no tables",
			input: "just text",
			want:  "just text",
			count: 0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTmp(t, tc.input)
			count, err := FormatTables(path)
			if err != nil {
				t.Fatal(err)
			}
			if count != tc.count {
				t.Errorf("count=%d, want %d", count, tc.count)
			}
			data, _ := os.ReadFile(path)
			if string(data) != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", data, tc.want)
			}
		})
	}
}

func TestInsertTable(t *testing.T) {
	ptr := func(i int) *int { return &i }

	cases := []struct {
		name      string
		input     string
		rows      int
		columns   int
		position  *int
		hasHeader bool
		wantErr   string
		check     func(t *testing.T, data string)
	}{
		{
			name:      "append 2x3",
			input:     "existing line",
			rows:      2,
			columns:   3,
			hasHeader: true,
			check: func(t *testing.T, data string) {
				if !strings.Contains(data, "Column 1") {
					t.Error("missing Column 1")
				}
				if !strings.Contains(data, "existing line") {
					t.Error("missing existing content")
				}
			},
		},
		{
			name:      "insert before first line",
			input:     "line1\nline2",
			rows:      1,
			columns:   2,
			position:  ptr(0),
			hasHeader: true,
			check: func(t *testing.T, data string) {
				lines := splitLines(data)
				if !strings.Contains(lines[0], "Column") {
					t.Errorf("first line should be table header, got %q", lines[0])
				}
			},
		},
		{
			name:      "insert after line 1",
			input:     "line1\nline2",
			rows:      1,
			columns:   2,
			position:  ptr(1),
			hasHeader: true,
			check: func(t *testing.T, data string) {
				lines := splitLines(data)
				if lines[0] != "line1" {
					t.Errorf("line 0 should be 'line1', got %q", lines[0])
				}
				if !strings.Contains(lines[1], "Column") {
					t.Errorf("line 1 should be table header, got %q", lines[1])
				}
			},
		},
		{
			name:    "rows < 1 error",
			input:   "text",
			rows:    0,
			columns: 2,
			wantErr: "rows and columns must be >= 1",
		},
		{
			name:     "position out of range",
			input:    "one line",
			rows:     1,
			columns:  1,
			position: ptr(99),
			wantErr:  "invalid position",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTmp(t, tc.input)
			_, err := InsertTable(path, tc.rows, tc.columns, tc.position, tc.hasHeader)
			if tc.wantErr != "" {
				if err == nil || !containsStr(err.Error(), tc.wantErr) {
					t.Errorf("got err=%v, want containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			data, _ := os.ReadFile(path)
			tc.check(t, string(data))
		})
	}
}

func TestGfmSlug(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"Hello World", "hello-world"},
		{"Section 1.2", "section-12"},
		{"My  Section", "my-section"},
		{"Under_score", "under_score"},
		{"With-Hyphen", "with-hyphen"},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			got := gfmSlug(tc.input)
			if got != tc.want {
				t.Errorf("gfmSlug(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}
