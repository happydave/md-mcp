package markdown

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateMarkdownFile(t *testing.T) {
	cases := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{"valid .md", "/tmp/foo.md", false},
		{"valid .MD uppercase", "/tmp/foo.MD", false},
		{"txt file", "/tmp/foo.txt", true},
		{"no extension", "/tmp/foo", true},
		{"empty", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateMarkdownFile(tc.path)
			if (err != nil) != tc.wantErr {
				t.Errorf("got err=%v, wantErr=%v", err, tc.wantErr)
			}
		})
	}
}

func TestAtomicWrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.md")
	if err := atomicWrite(path, "hello"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hello" {
		t.Errorf("got %q, want %q", string(data), "hello")
	}
	// Overwrite
	if err := atomicWrite(path, "world"); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(path)
	if string(data) != "world" {
		t.Errorf("got %q, want %q", string(data), "world")
	}
}

func TestCodeBlockLines(t *testing.T) {
	lines := []string{
		"# Real heading",  // 0 — not in block
		"```",             // 1 — fence opener, not marked
		"# Fake heading",  // 2 — inside block, marked
		"some code",       // 3 — inside block, marked
		"```",             // 4 — fence closer, not marked
		"## Another real", // 5 — not in block
	}
	mask := codeBlockLines(lines)
	for i, want := range []bool{false, false, true, true, false, false} {
		if mask[i] != want {
			t.Errorf("line %d: got inBlock=%v, want %v", i, mask[i], want)
		}
	}
}
