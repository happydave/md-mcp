package markdown

import (
	"os"
	"testing"
)

func TestReadSection(t *testing.T) {
	doc := "# Intro\nIntro text.\n## Background\nBG text.\n### Sub\nSub text.\n## Details\nDetails text.\n# Conclusion\nEnd."

	cases := []struct {
		name    string
		heading string
		want    string
		wantErr string
	}{
		{
			name:    "top-level section",
			heading: "Intro",
			want:    "# Intro\nIntro text.\n## Background\nBG text.\n### Sub\nSub text.\n## Details\nDetails text.",
		},
		{
			name:    "mid-level section",
			heading: "Background",
			want:    "## Background\nBG text.\n### Sub\nSub text.",
		},
		{
			name:    "subsection",
			heading: "Sub",
			want:    "### Sub\nSub text.",
		},
		{
			name:    "last section to EOF",
			heading: "Conclusion",
			want:    "# Conclusion\nEnd.",
		},
		{
			name:    "case-insensitive",
			heading: "intro",
			want:    "# Intro\nIntro text.\n## Background\nBG text.\n### Sub\nSub text.\n## Details\nDetails text.",
		},
		{
			name:    "not found",
			heading: "Nonexistent",
			wantErr: "heading not found",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTmp(t, doc)
			got, err := ReadSection(path, tc.heading)
			if tc.wantErr != "" {
				if err == nil || !containsStr(err.Error(), tc.wantErr) {
					t.Errorf("got err=%v, want containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("got:\n%q\nwant:\n%q", got, tc.want)
			}
		})
	}
}

func TestReplaceSection(t *testing.T) {
	doc := "# Intro\nOld text.\n## Sub\nSub text.\n# End\nFinal."

	cases := []struct {
		name       string
		heading    string
		newContent string
		wantDoc    string
		wantErr    string
	}{
		{
			name:       "replace middle section",
			heading:    "Sub",
			newContent: "## Sub\nNew sub text.",
			wantDoc:    "# Intro\nOld text.\n## Sub\nNew sub text.\n# End\nFinal.",
		},
		{
			name:       "replace first section",
			heading:    "Intro",
			newContent: "# Intro\nReplaced intro.\n## Sub\nKept sub.",
			wantDoc:    "# Intro\nReplaced intro.\n## Sub\nKept sub.\n# End\nFinal.",
		},
		{
			name:    "heading not found",
			heading: "Missing",
			wantErr: "heading not found",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTmp(t, doc)
			err := ReplaceSection(path, tc.heading, tc.newContent)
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
			if string(data) != tc.wantDoc {
				t.Errorf("got:\n%q\nwant:\n%q", string(data), tc.wantDoc)
			}
		})
	}
}
