// Package writer is the only code that writes to disk. It writes generated files
// inside the setup folder, never anywhere else, never deletes anything, and keeps a
// timestamped .bak copy of every file it replaces.
package writer

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"aimoat/internal/render"
)

// Status of a planned file.
type Status int

const (
	New Status = iota
	Changed
	Same
)

func (s Status) String() string {
	return [...]string{"new", "changed", "unchanged"}[s]
}

// Planned is one file and what writing it would do.
type Planned struct {
	render.File
	Status   Status
	Abs      string
	OldLines int
	NewLines int
	Diff     []string // changed lines, prefixed with - or +, for review
}

// Plan compares generated files with what is on disk. It reads only.
func Plan(root string, files []render.File) ([]Planned, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	var out []Planned
	for _, f := range files {
		abs, err := inside(root, f.Path)
		if err != nil {
			return nil, err
		}
		p := Planned{File: f, Abs: abs, NewLines: lines(f.Data)}
		old, err := os.ReadFile(abs)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			p.Status = New
		case err != nil:
			return nil, err
		case bytes.Equal(old, f.Data):
			p.Status = Same
		default:
			p.Status = Changed
			p.OldLines = lines(old)
			p.Diff = lineDiff(old, f.Data)
		}
		out = append(out, p)
	}
	return out, nil
}

// Apply writes new and changed files. Changed files are first copied to
// <name>.bak-<timestamp>. It returns the backup paths it created.
func Apply(plan []Planned, now time.Time) ([]string, error) {
	var backups []string
	stamp := now.Format("20060102-150405")
	for _, p := range plan {
		if p.Status == Same {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p.Abs), 0o755); err != nil {
			return backups, err
		}
		if p.Status == Changed {
			old, err := os.ReadFile(p.Abs)
			if err != nil {
				return backups, err
			}
			bak := p.Abs + ".bak-" + stamp
			if err := os.WriteFile(bak, old, 0o600); err != nil {
				return backups, err
			}
			backups = append(backups, bak)
		}
		if err := atomicWrite(p.Abs, p.Data, p.Mode); err != nil {
			return backups, err
		}
	}
	return backups, nil
}

func atomicWrite(path string, data []byte, mode fs.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name) // no-op after a successful rename
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(name, mode); err != nil {
		return err
	}
	return os.Rename(name, path)
}

// inside joins rel onto root and refuses anything that would land outside root.
func inside(root, rel string) (string, error) {
	if rel == "" || filepath.IsAbs(rel) || strings.HasPrefix(filepath.ToSlash(rel), "/") {
		return "", fmt.Errorf("refusing to write %q: not a relative path", rel)
	}
	abs := filepath.Join(root, filepath.FromSlash(rel))
	r, err := filepath.Rel(root, abs)
	if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("refusing to write %q: outside %s", rel, root)
	}
	return abs, nil
}

func lines(b []byte) int {
	if len(b) == 0 {
		return 0
	}
	return bytes.Count(b, []byte("\n")) + 1 - boolInt(b[len(b)-1] == '\n')
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// lineDiff lists lines removed and added, in order, using a longest-common-subsequence
// pass. Good enough for reviewing small config files.
func lineDiff(a, b []byte) []string {
	x := strings.Split(strings.TrimSuffix(string(a), "\n"), "\n")
	y := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	n, m := len(x), len(y)
	if n*m > 4_000_000 {
		return []string{fmt.Sprintf("(file too large to compare: %d -> %d lines)", n, m)}
	}
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if x[i] == y[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var out []string
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case x[i] == y[j]:
			i++
			j++
		case lcs[i+1][j] >= lcs[i][j+1]:
			out = append(out, "- "+x[i])
			i++
		default:
			out = append(out, "+ "+y[j])
			j++
		}
	}
	for ; i < n; i++ {
		out = append(out, "- "+x[i])
	}
	for ; j < m; j++ {
		out = append(out, "+ "+y[j])
	}
	return out
}
