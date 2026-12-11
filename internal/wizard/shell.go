package wizard

import (
	"errors"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"

	"aimoat/internal/ui"
)

// Steps are the names shown in the progress line, in order.
var Steps = []string{"Where", "Folders", "Agents", "Languages", "Services", "Ports", "Internet", "Desktop", "Size"}

// Lines the header takes: progress bar, step names, a blank line, and the blank
// line the form adds above its key help without counting it.
const headerHeight = 4

// shell draws the progress header above the questions.
type shell struct {
	form   *huh.Form
	stepOf map[huh.Field]int // 1-based step of each question
	step   int
	width  int
}

func newShell(groups []*huh.Group, stepOf map[huh.Field]int, theme *huh.Theme) *shell {
	form := huh.NewForm(groups...).WithTheme(theme).WithShowHelp(true)
	form.SubmitCmd, form.CancelCmd = tea.Quit, tea.Interrupt
	return &shell{form: form, stepOf: stepOf, step: 1, width: 80}
}

func (s *shell) Init() tea.Cmd { return s.form.Init() }

func (s *shell) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		s.width = ws.Width
		ws.Height = max(ws.Height-headerHeight, 6)
		msg = ws
	}
	_, cmd := s.form.Update(msg)
	return s, cmd
}

func (s *shell) View() string {
	if s.form.State != huh.StateNormal {
		return ""
	}
	body := s.form.View()
	if body == "" {
		return ""
	}
	return s.header() + "\n\n" + body
}

func (s *shell) header() string {
	if n := s.stepOf[s.form.GetFocusedField()]; n > 0 {
		s.step = n
	}
	total := len(Steps)
	w := max(min(s.width, 76), 20)
	done := w * s.step / total
	bar := ui.AccentStyle.Render(strings.Repeat("━", done)) + ui.FaintStyle.Render(strings.Repeat("━", w-done))

	var parts []string
	for i, name := range Steps {
		switch {
		case i+1 < s.step:
			parts = append(parts, ui.GoodStyle.Render("✓ ")+ui.MutedStyle.Render(name))
		case i+1 == s.step:
			parts = append(parts, ui.AccentStyle.Bold(true).Render("● "+name))
		default:
			parts = append(parts, ui.FaintStyle.Render("○ "+name))
		}
	}
	names := strings.Join(parts, "  ")
	if lipgloss.Width(names) > s.width {
		names = ui.AccentStyle.Bold(true).Render(fmt.Sprintf("Step %d of %d", s.step, total))
	}
	return bar + "\n" + names
}

// runShell shows the questions with the progress header.
func runShell(groups []*huh.Group, stepOf map[huh.Field]int, theme *huh.Theme) error {
	s := newShell(groups, stepOf, theme)
	opts := []tea.ProgramOption{tea.WithOutput(os.Stderr), tea.WithReportFocus()}
	if Input != nil {
		opts = append(opts, tea.WithInput(Input))
	}
	if Output != nil {
		opts = append(opts, tea.WithOutput(Output))
	}
	_, err := tea.NewProgram(s, opts...).Run()
	if s.form.State == huh.StateAborted || errors.Is(err, tea.ErrInterrupted) {
		return huh.ErrUserAborted
	}
	return err
}
