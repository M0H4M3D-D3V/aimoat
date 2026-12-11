package wizard

import (
	"errors"
	"io"
	"slices"
	"testing"
	"time"

	"aimoat/internal/catalog"
	"aimoat/internal/model"
)

const (
	enter = "\r"
	down  = "\x1b[B"
	space = " "
	ctrlC = "\x03"
)

func drive(t *testing.T, start model.Config, folders FolderStatus, keys []string) (Result, error) {
	t.Helper()
	pr, pw := io.Pipe()
	Input, Output = pr, io.Discard
	t.Cleanup(func() { Input, Output = nil, nil; pw.Close() })
	go func() {
		for _, k := range keys {
			time.Sleep(10 * time.Millisecond)
			if _, err := pw.Write([]byte(k)); err != nil {
				return
			}
		}
	}()
	type res struct {
		r   Result
		err error
	}
	done := make(chan res, 1)
	go func() { r, err := Run(start, folders, false); done <- res{r, err} }()
	select {
	case r := <-done:
		return r.r, r.err
	case <-time.After(60 * time.Second):
		t.Fatal("the form did not finish")
	}
	return Result{}, nil
}

func repeat(k string, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = k
	}
	return out
}

func TestEnterAcceptsEveryDefault(t *testing.T) {
	start := model.Defaults(model.Linux)
	r, err := drive(t, start, FolderStatus{}, repeat(enter, 80))
	if err != nil {
		t.Fatal(err)
	}
	c := r.Config
	if c.Name != "devbox" || c.System != model.Linux || !slices.Equal(c.Agents, []string{"claude"}) {
		t.Errorf("answers changed: %q %q %v", c.Name, c.System, c.Agents)
	}
	if len(c.Services) != 0 || len(c.Langs) != 0 || len(c.Ports) != 4 || c.Size != "medium" {
		t.Errorf("hidden or default answers changed: services %v langs %v ports %v size %q", c.Services, c.Langs, c.Ports, c.Size)
	}
	if !r.CreateFolders {
		t.Errorf("missing folders should be created by default")
	}
	if c.OpenInternet() || c.Internet != "" || c.Desktop != "" {
		t.Errorf("the defaults must be the allowlist and no desktop, got %q %q", c.Internet, c.Desktop)
	}
}

func TestArrowKeysPickAnotherSystem(t *testing.T) {
	start := model.Defaults(model.Windows)
	r, err := drive(t, start, FolderStatus{Projects: true, AgentHome: true, Logs: true}, append([]string{down}, repeat(enter, 80)...))
	if err != nil {
		t.Fatal(err)
	}
	if r.Config.System != model.WindowsWSL {
		t.Errorf("down arrow on the first question should pick WSL, got %q", r.Config.System)
	}
	if r.CreateFolders {
		t.Errorf("existing folders must not be created again")
	}
}

func TestCtrlCAborts(t *testing.T) {
	_, err := drive(t, model.Defaults(model.MacOS), FolderStatus{}, []string{enter, ctrlC})
	if !errors.Is(err, ErrAborted) {
		t.Fatalf("want ErrAborted, got %v", err)
	}
}

func TestEarlierAnswersSurviveTheForm(t *testing.T) {
	start := model.Defaults(model.Linux)
	start.Agents = []string{"claude", "opencode", "aider"}
	start.Providers = []string{"openrouter"}
	start.Langs = []string{"go", "rust"}
	start.Services = []model.Service{{ID: "postgres", Version: "17", Publish: true, HostPorts: map[int]int{5432: 15432}}, {ID: "redis", Version: "8"}}
	start.Ports = []model.Port{{Box: 3000, Host: 3001}, {Box: 9000, Host: 9000}}
	start.CustomGit = "git.example.com"
	start.Extra = []string{".example.com"}
	start.Size = "large"
	start.Internet, start.Desktop, start.DesktopPort, start.DesktopPassword = model.InternetOpen, "xfce", 6090, "otter427"
	start.Normalize()
	a := fromConfig(start)
	got := a.toConfig(start)
	if got.JSON() != start.JSON() {
		t.Errorf("answers changed in the round trip:\n%s\n%s", got.JSON(), start.JSON())
	}
}

func TestEveryServicePublishedWithDefaultsStillValidates(t *testing.T) {
	c := model.Defaults(model.Linux)
	c.Playwright = "1.65.2"
	for _, s := range catalog.Services {
		c.Services = append(c.Services, model.Service{ID: s.ID, Version: s.Versions[0], Publish: !s.NoPublish})
	}
	c.EnsureDBPassword()
	c.Normalize()
	if err := c.Validate(); err == nil {
		t.Fatal("expected clashes before resolving (MySQL/MariaDB, Redis/Valkey, search engines, Adminer/8080)")
	}
	fixed, notes, err := ResolvePortClashes(c, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := fixed.Validate(); err != nil {
		t.Fatalf("still invalid after resolving: %v", err)
	}
	if len(notes) == 0 {
		t.Errorf("clash changes should be reported")
	}
	seen := map[int]bool{}
	for _, f := range fixed.Forwards() {
		if seen[f.Host] {
			t.Errorf("port %d published twice", f.Host)
		}
		seen[f.Host] = true
	}
}
