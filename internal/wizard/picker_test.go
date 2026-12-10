package wizard

import (
	"errors"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func pickerKeys3(p *Picker, keys ...tea.KeyMsg) tea.Cmd {
	var cmd tea.Cmd
	for _, k := range keys {
		_, cmd = p.Update(k)
	}
	return cmd
}

func runes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func TestPickerSelectsFiltersAndScrolls(t *testing.T) {
	items := []PickItem{
		{ID: "pg", Group: "Databases", Name: "PostgreSQL", Hint: ":5432"},
		{ID: "my", Group: "Databases", Name: "MySQL", Hint: ":3306"},
		{ID: "redis", Group: "Cache", Name: "Redis", Hint: ":6379"},
		{ID: "mail", Group: "Dev tools", Name: "Mailpit", Hint: "inbox"},
	}
	var chosen []string
	p := NewPicker(items, &chosen).Validate(func(v []string) error {
		if len(v) == 0 {
			return errors.New("choose one")
		}
		return nil
	})
	p.WithWidth(60)
	p.Focus()
	down, enterK := keyOf(tea.KeyDown), keyOf(tea.KeyEnter)

	if cmd := pickerKeys3(p, enterK); cmd != nil || p.Error() == nil {
		t.Fatalf("an empty choice must be refused")
	}
	pickerKeys3(p, down, down, spaceKey, keyOf(tea.KeyUp), keyOf(tea.KeyUp), spaceKey)
	if !slices.Equal(chosen, []string{"pg", "redis"}) {
		t.Fatalf("chosen %v, want them in list order", chosen)
	}
	v := ansiRE.ReplaceAllString(p.View(), "")
	for _, want := range []string{"Databases", "Cache", "Dev tools", ":5432", "2 selected · PostgreSQL, Redis"} {
		if !strings.Contains(v, want) {
			t.Errorf("view lacks %q:\n%s", want, v)
		}
	}

	// Filter to one item, pick it, clear the filter.
	pickerKeys3(p, runes("/"), runes("m"), runes("a"), runes("i"), enterK, spaceKey)
	if !slices.Equal(chosen, []string{"pg", "redis", "mail"}) {
		t.Fatalf("filtered pick gave %v", chosen)
	}
	if v := ansiRE.ReplaceAllString(p.View(), ""); strings.Contains(v, "MySQL") {
		t.Errorf("the filter should hide MySQL:\n%s", v)
	}
	pickerKeys3(p, keyOf(tea.KeyEsc))
	if cmd := pickerKeys3(p, enterK); cmd == nil {
		t.Errorf("enter should move on once something is chosen")
	}

	// A short screen keeps the cursor's row and the status line in view.
	p.WithHeight(5)
	pickerKeys3(p, keyOf(tea.KeyEnd))
	v = ansiRE.ReplaceAllString(p.View(), "")
	if n := strings.Count(v, "\n") + 1; n > 5 {
		t.Errorf("view is %d lines, more than the 5 it was given:\n%s", n, v)
	}
	if !strings.Contains(v, "Mailpit") || !strings.Contains(v, "3 selected") || !strings.Contains(v, "more") {
		t.Errorf("short view should show the last item, the count and that there is more:\n%s", v)
	}
	for _, l := range strings.Split(v, "\n") {
		if len([]rune(l)) > 60 {
			t.Errorf("line wider than the field: %q", l)
		}
	}
}
