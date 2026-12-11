package wizard

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"aimoat/internal/model"
)

var ansiRE = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

// runCmd runs a command, dropping ones that block (cursor blink timers).
func runCmd(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	ch := make(chan tea.Msg, 1)
	go func() { ch <- cmd() }()
	select {
	case msg := <-ch:
		if b, ok := msg.(tea.BatchMsg); ok {
			var out []tea.Msg
			for _, c := range b {
				out = append(out, runCmd(c)...)
			}
			return out
		}
		if msg == nil {
			return nil
		}
		return []tea.Msg{msg}
	case <-time.After(30 * time.Millisecond):
		return nil
	}
}

func pump(m tea.Model, msgs ...tea.Msg) tea.Model {
	q := msgs
	for i := 0; len(q) > 0 && i < 500; i++ {
		msg := q[0]
		q = q[1:]
		if _, ok := msg.(tea.QuitMsg); ok {
			continue
		}
		var cmd tea.Cmd
		m, cmd = m.Update(msg)
		q = append(q, runCmd(cmd)...)
	}
	return m
}

type keyStep struct {
	name string
	keys []tea.KeyMsg
}

func keyOf(t tea.KeyType) tea.KeyMsg { return tea.KeyMsg{Type: t} }

var spaceKey = tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}

// frames drives the real form and returns each distinct screen, as text.
func frames(t *testing.T, w, h int, script []keyStep) (map[string]string, *answers) {
	t.Helper()
	groups, _, a, theme, stepOf := build(model.Defaults(model.Windows), FolderStatus{}, false)
	f := newShell(groups, stepOf, theme)
	var m tea.Model = f
	m = pump(m, runCmd(f.Init())...)
	m = pump(m, tea.WindowSizeMsg{Width: w, Height: h})
	out := map[string]string{}
	for _, s := range script {
		out[s.name] = ansiRE.ReplaceAllString(m.View(), "")
		for _, k := range s.keys {
			m = pump(m, k)
		}
	}
	return out, a
}

func TestScreensRenderAndReveal(t *testing.T) {
	enterK := keyOf(tea.KeyEnter)
	downK := keyOf(tea.KeyDown)
	script := []keyStep{
		{"1 where", []tea.KeyMsg{enterK, enterK}},
		{"2 folders", []tea.KeyMsg{enterK}},
		{"3 agents", append(append([]tea.KeyMsg{}, downK, downK, downK, downK, downK), spaceKey, enterK)}, // OpenCode
		{"3b providers", []tea.KeyMsg{downK, downK, downK, spaceKey, enterK}},                             // OpenRouter
		{"4 languages", []tea.KeyMsg{enterK}},
		{"5 services", []tea.KeyMsg{spaceKey, enterK}}, // PostgreSQL
		{"5b postgres", []tea.KeyMsg{enterK, enterK}},
		{"6 ports", []tea.KeyMsg{enterK, enterK}},
		{"7 internet", []tea.KeyMsg{enterK}},
		{"7b sites", []tea.KeyMsg{enterK, enterK, enterK}},
		{"8 desktop", []tea.KeyMsg{downK, enterK}},  // XFCE
		{"8b apps", []tea.KeyMsg{spaceKey, enterK}}, // the first app
		{"9 resources", []tea.KeyMsg{enterK}},
	}
	for _, size := range [][2]int{{80, 24}, {120, 40}} {
		got, a := frames(t, size[0], size[1], script)
		if os.Getenv("FRAMES") != "" {
			for _, s := range script {
				t.Logf("\n==== %dx%d %s ====\n%s", size[0], size[1], s.name, got[s.name])
			}
		}
		want := map[string]string{
			"1 where":      "Which system runs Docker?",
			"2 folders":    "Create the missing folders now?",
			"3 agents":     "Which agents?",
			"3b providers": "Model providers",
			"4 languages":  "always included",
			"5 services":   "Cache and queues",
			"5b postgres":  "Also open it on this computer?",
			"6 ports":      "Your dev servers",
			"7 internet":   "What may the box reach?",
			"7b sites":     "Git hosts you push to",
			"8 desktop":    "Desktop in the box",
			"8b apps":      "Which apps should be installed",
			"9 resources":  "How much of this computer may the box use?",
		}
		for name, text := range want {
			if !strings.Contains(got[name], text) {
				t.Errorf("%dx%d screen %q doesn't show %q:\n%s", size[0], size[1], name, text, got[name])
			}
			if n := strings.Count(strings.TrimRight(got[name], "\n"), "\n") + 1; n > size[1] {
				t.Errorf("%dx%d screen %q is %d lines tall", size[0], size[1], name, n)
			}
			for _, line := range strings.Split(got[name], "\n") {
				if len([]rune(line)) > size[0] {
					t.Errorf("%dx%d screen %q has a line wider than the terminal: %q", size[0], size[1], name, line)
				}
			}
		}
		if !strings.Contains(strings.Join(a.agents, ","), "opencode") || !strings.Contains(strings.Join(a.providers, ","), "openrouter") ||
			!strings.Contains(strings.Join(a.services, ","), "postgres") {
			t.Errorf("selections didn't register: agents %v providers %v services %v", a.agents, a.providers, a.services)
		}
		if a.desktop != "xfce" || a.internet != model.InternetAllowlist || len(a.desktopApps) != 1 {
			t.Errorf("desktop %q internet %q, want xfce and the allowlist", a.desktop, a.internet)
		}
	}
}
