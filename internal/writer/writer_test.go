package writer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aimoat/internal/render"
)

func TestPlanAndApply(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "same.txt"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "changed.txt"), []byte("one\ntwo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "mine.txt"), []byte("keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	files := []render.File{
		{Path: "same.txt", Data: []byte("a\n"), Mode: 0o644},
		{Path: "changed.txt", Data: []byte("one\nthree\n"), Mode: 0o644},
		{Path: "sub/new.txt", Data: []byte("n\n"), Mode: 0o644},
	}
	plan, err := Plan(root, files)
	if err != nil {
		t.Fatal(err)
	}
	want := []Status{Same, Changed, New}
	for i, p := range plan {
		if p.Status != want[i] {
			t.Errorf("%s: %v, want %v", p.Path, p.Status, want[i])
		}
	}
	if d := strings.Join(plan[1].Diff, "|"); d != "- two|+ three" {
		t.Errorf("diff %q", d)
	}
	backups, err := Apply(plan, time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 1 || !strings.HasSuffix(backups[0], "changed.txt.bak-20261209-100000") {
		t.Fatalf("backups %v", backups)
	}
	if b, _ := os.ReadFile(backups[0]); string(b) != "one\ntwo\n" {
		t.Errorf("backup content %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "changed.txt")); string(b) != "one\nthree\n" {
		t.Errorf("new content %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "mine.txt")); string(b) != "keep\n" {
		t.Errorf("an unrelated file was touched")
	}
	entries, _ := os.ReadDir(root)
	for _, e := range entries {
		if strings.Contains(e.Name(), ".tmp-") {
			t.Errorf("temporary file left behind: %s", e.Name())
		}
	}
	// A second plan finds nothing to do.
	plan, _ = Plan(root, files)
	for _, p := range plan {
		if p.Status != Same {
			t.Errorf("%s should be unchanged after writing", p.Path)
		}
	}
}

func TestRefusesPathsOutsideRoot(t *testing.T) {
	root := t.TempDir()
	for _, bad := range []string{"../escape.txt", "a/../../escape.txt", "/etc/passwd", ""} {
		if _, err := Plan(root, []render.File{{Path: bad, Data: []byte("x")}}); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}
