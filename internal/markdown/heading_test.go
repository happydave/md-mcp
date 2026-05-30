package markdown

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTmp(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "test.md")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestListHeadings(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    []Heading
	}{
		{
			name:    "no headings",
			content: "just text\nmore text",
			want:    nil,
		},
		{
			name:    "mixed levels",
			content: "# H1\n## H2\n### H3",
			want:    []Heading{{1, "H1", 1}, {2, "H2", 2}, {3, "H3", 3}},
		},
		{
			name:    "heading inside code block excluded",
			content: "# Real\n```\n# Fake\n```\n## Also Real",
			want:    []Heading{{1, "Real", 1}, {2, "Also Real", 5}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTmp(t, tc.content)
			got, err := ListHeadings(path)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %d headings, want %d: %v", len(got), len(tc.want), got)
			}
			for i, h := range got {
				if h != tc.want[i] {
					t.Errorf("heading %d: got %+v, want %+v", i, h, tc.want[i])
				}
			}
		})
	}
}

func TestRenumberHeadings(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		want    string
		changed int
	}{
		{
			name:    "unnumbered headings",
			input:   "# Intro\n## Background\n## Details\n# Conclusion",
			want:    "# 1 Intro\n## 1 Background\n## 2 Details\n# 2 Conclusion",
			changed: 4,
		},
		{
			name:    "idempotent on already-numbered",
			input:   "# 1 Intro\n## 1 Background\n## 2 Details\n# 2 Conclusion",
			want:    "# 1 Intro\n## 1 Background\n## 2 Details\n# 2 Conclusion",
			changed: 0,
		},
		{
			name:    "strips accumulated prefix",
			input:   "# 2 Intro\n## 2 Background",
			want:    "# 1 Intro\n## 1 Background",
			changed: 2,
		},
		{
			name:    "no headings",
			input:   "just text",
			want:    "just text",
			changed: 0,
		},
		{
			name:    "skips code block",
			input:   "# Real\n```\n# Fake\n```\n## Sub",
			want:    "# 1 Real\n```\n# Fake\n```\n## 1 Sub",
			changed: 2,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTmp(t, tc.input)
			changed, err := RenumberHeadings(path)
			if err != nil {
				t.Fatal(err)
			}
			if changed != tc.changed {
				t.Errorf("changed=%d, want %d", changed, tc.changed)
			}
			data, _ := os.ReadFile(path)
			if string(data) != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", data, tc.want)
			}
		})
	}
}

func TestRenumberIdempotent(t *testing.T) {
	input := "# Intro\n## Background\n## Details\n# Conclusion"
	path := writeTmp(t, input)
	if _, err := RenumberHeadings(path); err != nil {
		t.Fatal(err)
	}
	data1, _ := os.ReadFile(path)
	if _, err := RenumberHeadings(path); err != nil {
		t.Fatal(err)
	}
	data2, _ := os.ReadFile(path)
	if string(data1) != string(data2) {
		t.Errorf("not idempotent:\nfirst:  %s\nsecond: %s", data1, data2)
	}
}

func TestPromoteHeading(t *testing.T) {
	cases := []struct {
		name      string
		content   string
		line      int
		wantErr   string
		wantLine1 string
	}{
		{
			name:      "promote H2 to H1",
			content:   "# Top\n## Sub\n",
			line:      2,
			wantLine1: "# Sub",
		},
		{
			name:    "cannot promote H1",
			content: "# Top\n",
			line:    1,
			wantErr: "already H1",
		},
		{
			name:    "not a heading",
			content: "just text\n",
			line:    1,
			wantErr: "not a heading",
		},
		{
			name:    "inside code block",
			content: "```\n# Inside\n```\n",
			line:    2,
			wantErr: "not a heading",
		},
		{
			name:    "invalid line number",
			content: "# H\n",
			line:    99,
			wantErr: "invalid line number",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTmp(t, tc.content)
			err := PromoteHeading(path, tc.line)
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
			lines := splitLines(string(data))
			if lines[tc.line-1] != tc.wantLine1 {
				t.Errorf("line %d: got %q, want %q", tc.line, lines[tc.line-1], tc.wantLine1)
			}
		})
	}
}

func TestDemoteHeading(t *testing.T) {
	cases := []struct {
		name      string
		content   string
		line      int
		wantErr   string
		wantLine1 string
	}{
		{
			name:      "demote H1 to H2",
			content:   "# Top\n",
			line:      1,
			wantLine1: "## Top",
		},
		{
			name:    "cannot demote H6",
			content: "###### Deep\n",
			line:    1,
			wantErr: "already H6",
		},
		{
			name:    "inside code block",
			content: "```\n# Inside\n```\n",
			line:    2,
			wantErr: "not a heading",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTmp(t, tc.content)
			err := DemoteHeading(path, tc.line)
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
			lines := splitLines(string(data))
			if lines[tc.line-1] != tc.wantLine1 {
				t.Errorf("line %d: got %q, want %q", tc.line, lines[tc.line-1], tc.wantLine1)
			}
		})
	}
}

func containsStr(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 ||
		func() bool {
			for i := 0; i <= len(s)-len(sub); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
			return false
		}())
}
