package ui

import (
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

// The one palette every screen uses. Each colour has a light and a dark
// variant. Ordinary text keeps the terminal's own colour, so it stays readable
// even where the background can't be detected (most Windows consoles).
var (
	Text    = lipgloss.NoColor{}
	Accent  = lipgloss.AdaptiveColor{Light: "#0B7285", Dark: "#4FD1C5"}
	Muted   = lipgloss.AdaptiveColor{Light: "243", Dark: "245"}
	Faint   = lipgloss.AdaptiveColor{Light: "247", Dark: "242"}
	Good    = lipgloss.AdaptiveColor{Light: "#2B8A3E", Dark: "#51CF66"}
	Caution = lipgloss.AdaptiveColor{Light: "#B25E00", Dark: "#FFB454"}
	Bad     = lipgloss.AdaptiveColor{Light: "#C92A2A", Dark: "#FF6B6B"}
	onFill  = lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#0B1F22"}
)

// Styles shared by the screens.
var (
	AccentStyle = lipgloss.NewStyle().Foreground(Accent)
	BoldStyle   = lipgloss.NewStyle().Bold(true)
	MutedStyle  = lipgloss.NewStyle().Foreground(Muted)
	FaintStyle  = lipgloss.NewStyle().Foreground(Faint)
	GoodStyle   = lipgloss.NewStyle().Foreground(Good)

	brand = lipgloss.NewStyle().Bold(true).Foreground(Accent)
	head  = lipgloss.NewStyle().Bold(true)
	dim   = MutedStyle
	ok    = lipgloss.NewStyle().Foreground(Good).Bold(true)
	warn  = lipgloss.NewStyle().Foreground(Caution).Bold(true)
	cmd   = lipgloss.NewStyle().Foreground(Text)
	link  = lipgloss.NewStyle().Foreground(Accent)
	label = lipgloss.NewStyle().Foreground(Muted)
	line  = lipgloss.NewStyle().Foreground(Faint)
	key   = lipgloss.NewStyle().Foreground(Caution).Bold(true)
)

// FormTheme is the look of every question.
func FormTheme() *huh.Theme {
	t := huh.ThemeBase()

	t.Focused.Base = lipgloss.NewStyle().PaddingLeft(1).BorderStyle(lipgloss.ThickBorder()).BorderLeft(true).BorderForeground(Accent)
	t.Focused.Card = t.Focused.Base
	t.Focused.Title = lipgloss.NewStyle().Foreground(Text).Bold(true)
	t.Focused.NoteTitle = lipgloss.NewStyle().Foreground(Text).Bold(true).MarginBottom(1)
	t.Focused.Description = lipgloss.NewStyle().Foreground(Muted)
	t.Focused.ErrorIndicator = t.Focused.ErrorIndicator.Foreground(Bad)
	t.Focused.ErrorMessage = t.Focused.ErrorMessage.Foreground(Bad)
	t.Focused.SelectSelector = lipgloss.NewStyle().Foreground(Accent).SetString("❯ ")
	t.Focused.NextIndicator = t.Focused.NextIndicator.Foreground(Accent)
	t.Focused.PrevIndicator = t.Focused.PrevIndicator.Foreground(Accent)
	t.Focused.Option = lipgloss.NewStyle().Foreground(Text)
	t.Focused.MultiSelectSelector = lipgloss.NewStyle().Foreground(Accent).SetString("❯ ")
	t.Focused.SelectedOption = lipgloss.NewStyle().Foreground(Accent)
	t.Focused.SelectedPrefix = lipgloss.NewStyle().Foreground(Accent).SetString("◉ ")
	t.Focused.UnselectedOption = lipgloss.NewStyle().Foreground(Text)
	t.Focused.UnselectedPrefix = lipgloss.NewStyle().Foreground(Muted).SetString("○ ")
	t.Focused.FocusedButton = t.Focused.FocusedButton.Foreground(onFill).Background(Accent).Bold(true)
	t.Focused.Next = t.Focused.FocusedButton
	t.Focused.BlurredButton = t.Focused.BlurredButton.Foreground(Muted).Background(lipgloss.AdaptiveColor{Light: "254", Dark: "236"})
	t.Focused.TextInput.Cursor = t.Focused.TextInput.Cursor.Foreground(Accent)
	t.Focused.TextInput.Placeholder = t.Focused.TextInput.Placeholder.Foreground(Faint)
	t.Focused.TextInput.Prompt = t.Focused.TextInput.Prompt.Foreground(Accent)
	t.Focused.TextInput.Text = lipgloss.NewStyle().Foreground(Text)

	t.Blurred = t.Focused
	t.Blurred.Base = t.Focused.Base.BorderStyle(lipgloss.HiddenBorder())
	t.Blurred.Card = t.Blurred.Base
	t.Blurred.Title = lipgloss.NewStyle().Foreground(Muted).Bold(true)
	t.Blurred.SelectSelector = lipgloss.NewStyle().SetString("  ")
	t.Blurred.MultiSelectSelector = lipgloss.NewStyle().SetString("  ")
	t.Blurred.NextIndicator = lipgloss.NewStyle()
	t.Blurred.PrevIndicator = lipgloss.NewStyle()
	t.Blurred.TextInput.Prompt = lipgloss.NewStyle().Foreground(Faint)

	t.Group.Title = lipgloss.NewStyle().Foreground(Text).Bold(true)
	t.Group.Description = lipgloss.NewStyle().Foreground(Muted).MarginBottom(1)

	t.Help.ShortKey = lipgloss.NewStyle().Foreground(Muted)
	t.Help.ShortDesc = lipgloss.NewStyle().Foreground(Faint)
	t.Help.ShortSeparator = lipgloss.NewStyle().Foreground(Faint)
	return t
}
