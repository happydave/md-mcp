package markdown

import (
	"os"
	"testing"
)

func TestToggleTaskList(t *testing.T) {
	cases := []struct {
		name       string
		content    string
		lineNumber int
		wantCount  int
		wantErr    string
		wantResult string
	}{
		{
			name:       "toggle all unchecked",
			content:    "- [ ] item1\n- [ ] item2\n- [ ] item3",
			lineNumber: 0,
			wantCount:  3,
			wantResult: "- [x] item1\n- [x] item2\n- [x] item3",
		},
		{
			name:       "toggle mixed state",
			content:    "- [x] done\n- [ ] todo",
			lineNumber: 0,
			wantCount:  2,
			wantResult: "- [ ] done\n- [x] todo",
		},
		{
			name:       "toggle specific line",
			content:    "- [ ] item1\n- [ ] item2",
			lineNumber: 2,
			wantCount:  1,
			wantResult: "- [ ] item1\n- [x] item2",
		},
		{
			name:       "skip code block items",
			content:    "- [ ] real\n```\n- [ ] fake\n```\n- [ ] also real",
			lineNumber: 0,
			wantCount:  2,
			wantResult: "- [x] real\n```\n- [ ] fake\n```\n- [x] also real",
		},
		{
			name:       "line not a task item",
			content:    "just text\n",
			lineNumber: 1,
			wantErr:    "not a task list item",
		},
		{
			name:       "invalid line number",
			content:    "- [ ] item",
			lineNumber: 99,
			wantErr:    "invalid line number",
		},
		{
			name:       "case insensitive x",
			content:    "- [X] done",
			lineNumber: 0,
			wantCount:  1,
			wantResult: "- [ ] done",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTmp(t, tc.content)
			count, err := ToggleTaskList(path, tc.lineNumber)
			if tc.wantErr != "" {
				if err == nil || !containsStr(err.Error(), tc.wantErr) {
					t.Errorf("got err=%v, want containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if count != tc.wantCount {
				t.Errorf("count=%d, want %d", count, tc.wantCount)
			}
			data, _ := os.ReadFile(path)
			if string(data) != tc.wantResult {
				t.Errorf("got:\n%q\nwant:\n%q", string(data), tc.wantResult)
			}
		})
	}
}
