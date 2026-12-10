package wizard

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"

	"aimoat/internal/ui"
)

// PickItem is one choice in a Picker.
type PickItem struct {
	ID, Group, Name, Hint string
}

// Plain is the item's label in plain mode.
func (it PickItem) Plain() string {
	switch {
	case it.Group != "":
		return fmt.Sprintf("%-17s %s", it.Group, it.Name)
	case it.Hint != "":
		return fmt.Sprintf("%-20s %s", it.Name, it.Hint)
	}
	return it.Name
}

// Picker is a list to choose several items from. Unlike the form library's own
// list it shows group headings, a hint beside each item and a line with what is
// chosen so far.
type Picker struct {
	title    string
	items    []PickItem
	value    *[]string
	validate func([]string) error
	err      error

	cursor    int // position among the visible items
	offset    int // first shown line when the list is taller than the screen
	filter    string
	filtering bool
	focused   bool
	width     int
	height    int
	nameW     int
	theme     *huh.Theme
	keys      pickerKeys
}

type pickerKeys struct {
	Toggle, Up, Down, Top, Bottom, PageUp, PageDown key.Binding
	Filter, EndFilter, ClearFilter, All, Next, Prev key.Binding
}

// NewPicker makes a list of items; the chosen IDs are kept in value.
func NewPicker(items []PickItem, value *[]string) *Picker {
	p := &Picker{items: items, value: value, theme: ui.FormTheme(), keys: pickerKeys{
		Toggle:      key.NewBinding(key.WithKeys(" ", "x"), key.WithHelp("space", "select")),
		Up:          key.NewBinding(key.WithKeys("up", "k", "ctrl+p"), key.WithHelp("↑", "up")),
		Down:        key.NewBinding(key.WithKeys("down", "j", "ctrl+n"), key.WithHelp("↓", "down")),
		Top:         key.NewBinding(key.WithKeys("home", "g")),
		Bottom:      key.NewBinding(key.WithKeys("end", "G")),
		PageUp:      key.NewBinding(key.WithKeys("pgup", "ctrl+u")),
		PageDown:    key.NewBinding(key.WithKeys("pgdown", "ctrl+d")),
		Filter:      key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
		EndFilter:   key.NewBinding(key.WithKeys("enter", "esc", "down", "up")),
		ClearFilter: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "clear filter")),
		All:         key.NewBinding(key.WithKeys("ctrl+a"), key.WithHelp("ctrl+a", "all")),
		Next:        key.NewBinding(key.WithKeys("enter", "tab"), key.WithHelp("enter", "next")),
		Prev:        key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "back")),
	}}
	for _, it := range items {
		p.nameW = max(p.nameW, lipgloss.Width(it.Name))
	}
	return p
}

// Title sets a heading shown above the list.
func (p *Picker) Title(s string) *Picker { p.title = s; return p }

// Validate sets a check that must pass before moving on.
func (p *Picker) Validate(f func([]string) error) *Picker { p.validate = f; return p }

func (p *Picker) visible() []PickItem {
	f := strings.ToLower(strings.TrimSpace(p.filter))
	if f == "" {
		return p.items
	}
	var out []PickItem
	for _, it := range p.items {
		if strings.Contains(strings.ToLower(it.Group+" "+it.Name+" "+it.Hint), f) {
			out = append(out, it)
		}
	}
	return out
}

func (p *Picker) has(id string) bool { return slices.Contains(*p.value, id) }

// set keeps the chosen IDs in the order of the list.
func (p *Picker) set(chosen func(id string) bool) {
	var out []string
	for _, it := range p.items {
		if chosen(it.ID) {
			out = append(out, it.ID)
		}
	}
	*p.value = out
	p.err = nil
}

func (p *Picker) Init() tea.Cmd { return nil }

func (p *Picker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok || !p.focused {
		return p, nil
	}
	vis := p.visible()
	if p.filtering {
		switch {
		case key.Matches(k, p.keys.EndFilter):
			p.filtering = false
		case k.Type == tea.KeyBackspace:
			if r := []rune(p.filter); len(r) > 0 {
				p.filter = string(r[:len(r)-1])
			}
			p.cursor = 0
		case k.Type == tea.KeyRunes || k.Type == tea.KeySpace:
			p.filter += string(k.Runes)
			p.cursor = 0
		}
		return p, nil
	}
	switch {
	case key.Matches(k, p.keys.Filter):
		p.filtering = true
	case key.Matches(k, p.keys.ClearFilter):
		p.filter, p.cursor = "", 0
	case key.Matches(k, p.keys.Up):
		p.cursor = max(p.cursor-1, 0)
	case key.Matches(k, p.keys.Down):
		p.cursor = min(p.cursor+1, max(len(vis)-1, 0))
	case key.Matches(k, p.keys.Top):
		p.cursor = 0
	case key.Matches(k, p.keys.Bottom):
		p.cursor = max(len(vis)-1, 0)
	case key.Matches(k, p.keys.PageUp):
		p.cursor = max(p.cursor-8, 0)
	case key.Matches(k, p.keys.PageDown):
		p.cursor = min(p.cursor+8, max(len(vis)-1, 0))
	case key.Matches(k, p.keys.Toggle):
		if p.cursor < len(vis) {
			id := vis[p.cursor].ID
			was := p.has(id)
			p.set(func(x string) bool {
				if x == id {
					return !was
				}
				return p.has(x)
			})
		}
	case key.Matches(k, p.keys.All):
		all := true
		for _, it := range vis {
			all = all && p.has(it.ID)
		}
		shown := map[string]bool{}
		for _, it := range vis {
			shown[it.ID] = true
		}
		p.set(func(x string) bool {
			if shown[x] {
				return !all
			}
			return p.has(x)
		})
	case key.Matches(k, p.keys.Prev):
		return p, huh.PrevField
	case key.Matches(k, p.keys.Next):
		if p.validate != nil {
			if p.err = p.validate(*p.value); p.err != nil {
				return p, nil
			}
		}
		return p, huh.NextField
	}
	return p, nil
}

func (p *Picker) styles() *huh.FieldStyles {
	if p.focused {
		return &p.theme.Focused
	}
	return &p.theme.Blurred
}

func (p *Picker) View() string {
	st := p.styles()
	inner := max(p.width-st.Base.GetHorizontalFrameSize(), 20)
	cut := lipgloss.NewStyle().MaxWidth(inner)

	var top []string
	if p.title != "" {
		top = append(top, st.Title.Render(p.title))
	}
	if p.filtering || p.filter != "" {
		cur := ""
		if p.filtering {
			cur = ui.AccentStyle.Render("▌")
		}
		top = append(top, ui.AccentStyle.Render("/ ")+p.filter+cur)
	}

	vis := p.visible()
	grouped := false
	for _, it := range p.items {
		grouped = grouped || it.Group != ""
	}
	var rows []string
	cursorRow, last := 0, ""
	for i, it := range vis {
		if grouped && it.Group != last {
			rows = append(rows, ui.MutedStyle.Render(it.Group))
			last = it.Group
		}
		pointer, mark := "  ", st.UnselectedPrefix.String()
		name := st.UnselectedOption.Render(fmt.Sprintf("%-*s", p.nameW, it.Name))
		if p.has(it.ID) {
			mark = st.SelectedPrefix.Render()
			name = st.SelectedOption.Render(fmt.Sprintf("%-*s", p.nameW, it.Name))
		} else {
			mark = st.UnselectedPrefix.Render()
		}
		if i == p.cursor && p.focused {
			pointer = st.MultiSelectSelector.Render()
			name = lipgloss.NewStyle().Bold(true).Inherit(lipgloss.NewStyle().Foreground(map[bool]lipgloss.TerminalColor{true: ui.Accent, false: ui.Text}[p.has(it.ID)])).Render(fmt.Sprintf("%-*s", p.nameW, it.Name))
			cursorRow = len(rows)
		}
		row := pointer + mark + name
		if it.Hint != "" {
			row += "  " + ui.MutedStyle.Render(it.Hint)
		}
		rows = append(rows, row)
	}
	if len(vis) == 0 {
		rows = append(rows, ui.MutedStyle.Render("  nothing matches"))
	}

	// Keep the list inside the height the form gives it, around the cursor.
	more := ""
	if room := p.height - len(top) - 2; p.height > 0 && len(rows) > room && room > 0 {
		if cursorRow < p.offset+1 {
			p.offset = max(cursorRow-1, 0) // keep the group heading in view
		}
		if cursorRow >= p.offset+room {
			p.offset = cursorRow - room + 1
		}
		p.offset = max(min(p.offset, len(rows)-room), 0)
		above, below := p.offset, len(rows)-p.offset-room
		rows = rows[p.offset : p.offset+room]
		switch {
		case above > 0 && below > 0:
			more = "  ↑↓ more"
		case above > 0:
			more = "  ↑ more"
		case below > 0:
			more = "  ↓ more"
		}
	} else {
		p.offset = 0
	}

	var names []string
	for _, it := range p.items {
		if p.has(it.ID) {
			names = append(names, it.Name)
		}
	}
	status := "nothing selected"
	if len(names) > 0 {
		status = fmt.Sprintf("%d selected · %s", len(names), strings.Join(names, ", "))
	}
	if w := inner - lipgloss.Width(more); lipgloss.Width(status) > w && w > 1 {
		status = lipgloss.NewStyle().MaxWidth(w-1).Render(status) + "…"
	}

	lines := append(top, rows...)
	lines = append(lines, "", ui.MutedStyle.Render(status)+ui.FaintStyle.Render(more))
	for i, l := range lines {
		lines[i] = cut.Render(l)
	}
	return st.Base.Render(strings.Join(lines, "\n"))
}

func (p *Picker) Focus() tea.Cmd { p.focused = true; return nil }
func (p *Picker) Blur() tea.Cmd  { p.focused, p.filtering = false, false; return nil }
func (p *Picker) Error() error   { return p.err }
func (p *Picker) Skip() bool     { return false }
func (p *Picker) Zoom() bool     { return false }
func (p *Picker) GetKey() string { return "" }
func (p *Picker) GetValue() any  { return *p.value }
func (p *Picker) Run() error     { return huh.Run(p) }

// RunAccessible is not used: plain mode asks with the form library's own list.
func (p *Picker) RunAccessible(io.Writer, io.Reader) error { return nil }

func (p *Picker) KeyBinds() []key.Binding {
	if p.filtering {
		return []key.Binding{key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "apply filter"))}
	}
	b := []key.Binding{p.keys.Toggle, p.keys.Up, p.keys.Down, p.keys.Filter}
	if p.filter != "" {
		b = append(b, p.keys.ClearFilter)
	}
	return append(b, p.keys.All, p.keys.Next, p.keys.Prev)
}

func (p *Picker) WithTheme(t *huh.Theme) huh.Field {
	if t != nil {
		p.theme = t
	}
	return p
}
func (p *Picker) WithAccessible(bool) huh.Field            { return p }
func (p *Picker) WithKeyMap(*huh.KeyMap) huh.Field         { return p }
func (p *Picker) WithWidth(w int) huh.Field                { p.width = w; return p }
func (p *Picker) WithHeight(h int) huh.Field               { p.height = h; return p }
func (p *Picker) WithPosition(huh.FieldPosition) huh.Field { return p }
