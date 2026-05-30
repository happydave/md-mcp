package markdown

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestValidateLinks(t *testing.T) {
	dir := t.TempDir()

	// Create a target file with a known heading
	targetPath := filepath.Join(dir, "target.md")
	if err := os.WriteFile(targetPath, []byte("# Real Section\nContent."), 0o644); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name       string
		content    string
		wantIssues int
		wantTypes  []string
	}{
		{
			name:       "no links",
			content:    "just text",
			wantIssues: 0,
		},
		{
			name:       "external links skipped",
			content:    "[link](https://example.com)",
			wantIssues: 0,
		},
		{
			name:       "valid anchor-only link",
			content:    "# My Heading\n[link](#my-heading)",
			wantIssues: 0,
		},
		{
			name:       "missing anchor in source",
			content:    "[link](#nonexistent-anchor)",
			wantIssues: 1,
			wantTypes:  []string{"missing-anchor"},
		},
		{
			name:       "broken file link",
			content:    "[link](nonexistent.md)",
			wantIssues: 1,
			wantTypes:  []string{"broken-file"},
		},
		{
			name:       "valid cross-file link with matching anchor",
			content:    "[link](target.md#real-section)",
			wantIssues: 0,
		},
		{
			name:       "cross-file link missing anchor in target",
			content:    "[link](target.md#no-such-section)",
			wantIssues: 1,
			wantTypes:  []string{"missing-anchor"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srcPath := filepath.Join(dir, "src.md")
			if err := os.WriteFile(srcPath, []byte(tc.content), 0o644); err != nil {
				t.Fatal(err)
			}
			raw, err := ValidateLinks(srcPath)
			if err != nil {
				t.Fatal(err)
			}
			var result LinkValidationResult
			if err := json.Unmarshal([]byte(raw), &result); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if len(result.Issues) != tc.wantIssues {
				t.Errorf("got %d issues, want %d: %+v", len(result.Issues), tc.wantIssues, result.Issues)
			}
			for i, wantType := range tc.wantTypes {
				if i < len(result.Issues) && result.Issues[i].IssueType != wantType {
					t.Errorf("issue %d: got type %q, want %q", i, result.Issues[i].IssueType, wantType)
				}
			}
		})
	}
}
