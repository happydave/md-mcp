package markdown

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp: %v", err)
	}
	return p
}

func readBack(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	return string(b)
}

func TestAppendToSection(t *testing.T) {
	p := writeTemp(t, "a.md", "# Doc\n\n## Items\n\n- one\n- two\n\n## Next\n\nbody\n")
	if err := AppendToSection(p, "Items", "- three"); err != nil {
		t.Fatalf("append: %v", err)
	}
	got := readBack(t, p)
	want := "# Doc\n\n## Items\n\n- one\n- two\n- three\n\n## Next\n\nbody\n"
	if got != want {
		t.Fatalf("append mismatch:\n got: %q\nwant: %q", got, want)
	}
}

func TestAppendToEmptySection(t *testing.T) {
	p := writeTemp(t, "a.md", "## Empty\n\n## Next\nx\n")
	if err := AppendToSection(p, "Empty", "first line"); err != nil {
		t.Fatalf("append: %v", err)
	}
	got := readBack(t, p)
	want := "## Empty\nfirst line\n\n## Next\nx\n"
	if got != want {
		t.Fatalf("append-empty mismatch:\n got: %q\nwant: %q", got, want)
	}
}

func TestAppendToSectionMissing(t *testing.T) {
	p := writeTemp(t, "a.md", "## Only\n\nx\n")
	if err := AppendToSection(p, "Nope", "y"); err == nil {
		t.Fatal("expected error for missing heading")
	}
}

func TestMoveSection(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.md")
	dst := filepath.Join(dir, "dst.md")
	if err := os.WriteFile(src, []byte("# Src\n\n## Move Me\n\nbody line\n\n## Keep\n\nkept\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, []byte("# Dst\n\n## Existing\n\nstuff\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := MoveSection(src, "Move Me", dst); err != nil {
		t.Fatalf("move: %v", err)
	}
	gotSrc := readBack(t, src)
	gotDst := readBack(t, dst)
	if strings.Contains(gotSrc, "Move Me") {
		t.Fatalf("section still in src:\n%s", gotSrc)
	}
	if !strings.Contains(gotSrc, "## Keep") {
		t.Fatalf("kept section lost from src:\n%s", gotSrc)
	}
	if !strings.HasSuffix(gotDst, "## Move Me\n\nbody line\n") {
		t.Fatalf("dst suffix mismatch:\n%q", gotDst)
	}
	if !strings.Contains(gotDst, "## Existing") {
		t.Fatalf("dst lost existing content:\n%s", gotDst)
	}
}

func TestSetFrontmatterUpdate(t *testing.T) {
	p := writeTemp(t, "a.md", "---\ntitle: X\nstatus: draft\n---\n\nbody\n")
	if err := SetFrontmatter(p, "status", "ratified"); err != nil {
		t.Fatalf("set: %v", err)
	}
	got := readBack(t, p)
	want := "---\ntitle: X\nstatus: ratified\n---\n\nbody\n"
	if got != want {
		t.Fatalf("update mismatch:\n got: %q\nwant: %q", got, want)
	}
}

func TestSetFrontmatterInsert(t *testing.T) {
	p := writeTemp(t, "a.md", "---\ntitle: X\n---\nbody\n")
	if err := SetFrontmatter(p, "status", "draft"); err != nil {
		t.Fatalf("set: %v", err)
	}
	got := readBack(t, p)
	want := "---\ntitle: X\nstatus: draft\n---\nbody\n"
	if got != want {
		t.Fatalf("insert mismatch:\n got: %q\nwant: %q", got, want)
	}
}

func TestSetFrontmatterCreate(t *testing.T) {
	p := writeTemp(t, "a.md", "# Doc\n\nbody\n")
	if err := SetFrontmatter(p, "status", "new"); err != nil {
		t.Fatalf("set: %v", err)
	}
	got := readBack(t, p)
	want := "---\nstatus: new\n---\n\n# Doc\n\nbody\n"
	if got != want {
		t.Fatalf("create mismatch:\n got: %q\nwant: %q", got, want)
	}
}
