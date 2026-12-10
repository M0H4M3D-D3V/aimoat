// Package ui prints the parts of the generator that aren't questions: the header,
// the review of everything chosen, and the next steps.
package ui

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"aimoat/internal/catalog"
	"aimoat/internal/model"
	"aimoat/internal/writer"
)

var (
	brand = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	head  = lipgloss.NewStyle().Bold(true)
	dim   = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	ok    = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true)
	warn  = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)
	cmd   = lipgloss.NewStyle().Foreground(lipgloss.Color("86"))
	box   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("240")).Padding(0, 1)
)

// Header prints the title.
func Header(w io.Writer, version, computer string) {
	fmt.Fprintln(w, box.Render(brand.Render("AIMoat "+version)+"\n"+
		"An isolated Docker box for AI coding agents.\n"+
		dim.Render("This computer: "+computer)))
}

// Warn prints a warning line.
func Warn(w io.Writer, msg string) { fmt.Fprintln(w, warn.Render(" ! ")+msg) }

// OK prints a success line.
func OK(w io.Writer, msg string) { fmt.Fprintln(w, ok.Render(" ✓ ")+msg) }

func names[T any](all []T, id func(T) string, name func(T) string, chosen []string) string {
	var out []string
	for _, x := range all {
		if slices.Contains(chosen, id(x)) {
			out = append(out, name(x))
		}
	}
	if len(out) == 0 {
		return "none"
	}
	return strings.Join(out, ", ")
}

// Summary prints everything chosen.
func Summary(w io.Writer, c model.Config, folder, guide string) {
	row := func(k, v string) { fmt.Fprintf(w, "  %-14s %s\n", k, v) }
	fmt.Fprintln(w, "\n"+head.Render("Review"))
	row("Folder", folder)
	row("Project", c.Name+" · "+model.SystemName(c.System))
	var agents []string
	for _, a := range catalog.Agents {
		if c.HasAgent(a.ID) {
			v := c.Versions[a.ID]
			if a.Method == catalog.Script {
				v = "newest"
			}
			agents = append(agents, a.Name+" "+v)
		}
	}
	row("Agents", strings.Join(agents, ", "))
	if len(c.Providers) > 0 {
		row("Providers", names(catalog.Providers, func(p catalog.Provider) string { return p.ID }, func(p catalog.Provider) string { return p.Name }, c.Providers))
	}
	row("Languages", "Node.js, Python, Playwright "+c.Playwright+
		map[bool]string{true: ", " + names(catalog.Langs, func(l catalog.Lang) string { return l.ID }, func(l catalog.Lang) string { return l.Name }, c.Langs), false: ""}[len(c.Langs) > 0])
	var svcs []string
	for _, s := range c.Services {
		k, _ := catalog.ServiceByID(s.ID)
		t := k.Name + " " + s.Version
		if s.Publish {
			t += " (on this computer)"
		}
		svcs = append(svcs, t)
	}
	if len(svcs) == 0 {
		svcs = []string{"none"}
	}
	row("Services", strings.Join(svcs, ", "))
	if c.NeedsDBPassword() {
		row("Database login", "root / "+c.DBPassword)
	}
	var ports []string
	for _, f := range c.Forwards() {
		if f.Target == "devbox" {
			if f.Host == f.Port {
				ports = append(ports, fmt.Sprint(f.Port))
			} else {
				ports = append(ports, fmt.Sprintf("%d→%d", f.Host, f.Port))
			}
		}
	}
	if len(ports) == 0 {
		ports = []string{"none"}
	}
	row("App ports", strings.Join(ports, ", "))
	n := 0
	for _, g := range c.Allowlist() {
		n += len(g.Sites)
	}
	row("Internet", fmt.Sprintf("%d allowed sites (listed in %s)", n, guide))
	if s, ok := catalog.SizeByID(c.Size); ok {
		row("Resources", s.Name)
	}
}

// Plan prints what will be written.
func Plan(w io.Writer, plan []writer.Planned, folders []string) {
	fmt.Fprintln(w, "\n"+head.Render("Will write"))
	for _, p := range plan {
		var mark, info string
		switch p.Status {
		case writer.New:
			mark, info = ok.Render("+"), "new"
		case writer.Changed:
			mark, info = warn.Render("~"), fmt.Sprintf("changed (%d line changes; old copy kept as .bak)", len(p.Diff))
		default:
			mark, info = dim.Render("="), "unchanged"
		}
		fmt.Fprintf(w, "  %s %-16s %s\n", mark, p.Path, dim.Render(info))
	}
	for _, f := range folders {
		fmt.Fprintf(w, "  %s %-16s %s\n", ok.Render("+"), f+"/", dim.Render("new folder"))
	}
	fmt.Fprintln(w, dim.Render("  Nothing else on this computer is changed."))
}

// Next prints the commands to start.
func Next(w io.Writer, c model.Config, readmeName string, foldersReady bool) {
	fmt.Fprintln(w, "\n"+head.Render("Next"))
	if !foldersReady {
		if c.System == model.Windows {
			fmt.Fprintln(w, "  "+cmd.Render("mkdir projects, agent-home"))
		} else {
			fmt.Fprintln(w, "  "+cmd.Render("mkdir -p projects agent-home"))
		}
	}
	fmt.Fprintln(w, "  "+cmd.Render("docker compose up -d --build")+dim.Render("    first build takes a few minutes"))
	fmt.Fprintln(w, "  "+cmd.Render("docker compose exec devbox bash"))
	fmt.Fprintln(w, dim.Render("\n  Everything else, including Git with deploy keys and isolation checks, is in "+readmeName+"."))
}
