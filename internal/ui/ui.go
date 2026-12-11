// Package ui prints the parts of the generator that aren't questions: the header,
// the review of everything chosen, and the next steps. It also holds the colours
// and the form theme every screen shares.
package ui

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"aimoat/internal/catalog"
	"aimoat/internal/model"
	"aimoat/internal/writer"
)

// Width is the terminal's width in columns; the caller sets it when it is known.
var Width = 80

// Header prints the title.
func Header(w io.Writer, version, computer string) {
	fmt.Fprintln(w)
	fmt.Fprintln(w, " "+brand.Render("AIMoat")+" "+dim.Render(version)+dim.Render("  ·  an isolated Docker box for AI coding agents"))
	fmt.Fprintln(w, " "+dim.Render("This computer: "+computer))
	fmt.Fprintln(w)
}

// Warn prints a warning line.
func Warn(w io.Writer, msg string) { fmt.Fprintln(w, warn.Render(" ! ")+msg) }

// OK prints a success line.
func OK(w io.Writer, msg string) { fmt.Fprintln(w, ok.Render(" ✓ ")+msg) }

// pad cuts or fills s to exactly n columns.
func pad(s string, n int) string {
	if lipgloss.Width(s) > n {
		s = lipgloss.NewStyle().MaxWidth(max(n-1, 0)).Render(s) + "…"
	}
	return s + strings.Repeat(" ", max(n-lipgloss.Width(s), 0))
}

// wrapList joins items with ", " into lines of at most n columns.
func wrapList(items []string, n int) []string {
	var lines []string
	cur := ""
	for _, it := range items {
		switch {
		case cur == "":
			cur = it
		case lipgloss.Width(cur)+2+lipgloss.Width(it) <= n:
			cur += ", " + it
		default:
			lines = append(lines, cur+",")
			cur = it
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

const labelW = 11

// panel draws sections of lines in one frame, with a rule between sections.
func panel(w io.Writer, inner int, sections [][]string) {
	rule := strings.Repeat("─", inner+2)
	fmt.Fprintln(w, " "+line.Render("╭"+rule+"╮"))
	for i, sec := range sections {
		if i > 0 {
			fmt.Fprintln(w, " "+line.Render("├"+rule+"┤"))
		}
		for _, l := range sec {
			fmt.Fprintln(w, " "+line.Render("│")+" "+pad(l, inner)+" "+line.Render("│"))
		}
	}
	fmt.Fprintln(w, " "+line.Render("╰"+rule+"╯"))
}

// isWeb reports whether a service port is a page to open in a browser.
func isWeb(l string) bool { return strings.Contains(l, "web") || l == "browser" }

func localAddr(port int, lbl string) string {
	if isWeb(lbl) {
		return fmt.Sprintf("http://localhost:%d", port)
	}
	return fmt.Sprintf("localhost:%d", port)
}

// Summary prints everything chosen.
func Summary(w io.Writer, c model.Config, folder string) {
	inner := min(max(Width-5, 40), 74)
	valW := inner - labelW - 1
	kv := func(k string, vals ...string) []string {
		var out []string
		for i, v := range vals {
			if i > 0 {
				k = ""
			}
			out = append(out, label.Render(pad(k, labelW))+" "+v)
		}
		return out
	}

	fmt.Fprintln(w, "\n "+head.Render("Review")+dim.Render("  nothing is written until you confirm"))

	var agents []string
	for _, a := range catalog.Agents {
		if c.HasAgent(a.ID) {
			v := c.Versions[a.ID]
			if a.Method == catalog.Script {
				v = "newest"
			}
			agents = append(agents, strings.TrimSpace(a.Name+" "+v))
		}
	}
	langs := []string{"Node.js", "Python", "Playwright " + c.Playwright}
	for _, l := range catalog.Langs {
		if c.HasLang(l.ID) {
			langs = append(langs, l.Name)
		}
	}
	var first []string
	if r := []rune(folder); len(r) > valW {
		folder = "…" + string(r[len(r)-valW+1:])
	}
	first = append(first, kv("Folder", folder)...)
	first = append(first, kv("Project", c.Name+dim.Render(" · "+model.SystemName(c.System)))...)
	first = append(first, kv("Agents", wrapList(agents, valW)...)...)
	if len(c.Providers) > 0 {
		var ps []string
		for _, p := range catalog.Providers {
			for _, id := range c.Providers {
				if id == p.ID {
					ps = append(ps, p.Name)
				}
			}
		}
		first = append(first, kv("Providers", wrapList(ps, valW)...)...)
	}
	first = append(first, kv("Languages", wrapList(langs, valW)...)...)
	sections := [][]string{first}

	if len(c.Services) > 0 {
		type row struct{ name, box, local string }
		var rows []row
		nameW, boxW := len("Service"), len("In the box")
		for _, s := range c.Services {
			k, _ := catalog.ServiceByID(s.ID)
			r := row{name: k.Name + " " + s.Version, box: fmt.Sprintf("%s:%d", k.ID, k.Ports[0].Port), local: dim.Render("box only")}
			if s.Publish {
				var ls []string
				for _, sp := range k.Ports {
					ls = append(ls, localAddr(s.HostPort(sp.Port), sp.Label))
				}
				r.local = link.Render(strings.Join(ls, ", "))
			}
			rows = append(rows, r)
			nameW, boxW = max(nameW, lipgloss.Width(r.name)), max(boxW, lipgloss.Width(r.box))
		}
		nameW, boxW = min(nameW, 28), min(boxW, 18)
		sec := []string{label.Render(pad("Service", nameW) + "  " + pad("In the box", boxW) + "  On this computer")}
		for _, r := range rows {
			sec = append(sec, pad(r.name, nameW)+"  "+pad(r.box, boxW)+"  "+r.local)
		}
		if c.NeedsDBPassword() {
			sec = append(sec, label.Render(pad("Database login", nameW))+"  root / "+key.Render(c.DBPassword))
		}
		sections = append(sections, sec)
	}

	var ports []string
	for _, f := range c.Forwards() {
		if f.Target == "devbox" && f.Label != "desktop" {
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
	n := 0
	for _, g := range c.Allowlist() {
		n += len(g.Sites)
	}
	var last []string
	last = append(last, kv("App ports", wrapList(ports, valW)...)...)
	if c.OpenInternet() {
		last = append(last, kv("Internet", "any website"+dim.Render(" · web and SSH ports only"))...)
	} else {
		last = append(last, kv("Internet", fmt.Sprintf("%d allowed sites", n)+dim.Render(" · everything else blocked"))...)
	}
	last = append(last, kv("Traffic", "recorded in logs/"+dim.Render(fmt.Sprintf(" · kept %d days", model.LogDays)))...)
	if d, ok := catalog.DesktopByID(c.Desktop); ok {
		last = append(last, kv("Desktop", d.Name+" "+link.Render(fmt.Sprintf("http://localhost:%d", c.DesktopHostPort()))+dim.Render(" · password ")+key.Render(c.DesktopPassword))...)
		var apps []string
		for _, a := range catalog.DesktopApps {
			if c.HasDesktopApp(a.ID) {
				apps = append(apps, a.Name)
			}
		}
		if len(apps) > 0 {
			last = append(last, kv("Apps", wrapList(apps, valW)...)...)
		}
	}
	if s, ok := catalog.SizeByID(c.Size); ok {
		last = append(last, kv("Size", s.Name)...)
	}
	sections = append(sections, last)

	panel(w, inner, sections)
}

// Plan prints what will be written.
func Plan(w io.Writer, plan []writer.Planned, folders []string) {
	fmt.Fprintln(w)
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
		fmt.Fprintf(w, "  %s %-14s %s\n", mark, p.Path, dim.Render(info))
	}
	for _, f := range folders {
		fmt.Fprintf(w, "  %s %-14s %s\n", ok.Render("+"), f+"/", dim.Render("new folder"))
	}
	fmt.Fprintln(w, dim.Render("  Nothing else on this computer is changed."))
}

// Next prints the commands to start and the pages to open.
func Next(w io.Writer, c model.Config, readmeName string, foldersReady bool) {
	fmt.Fprintln(w, "\n "+head.Render("Next"))
	var steps [][2]string
	if !foldersReady {
		if c.System == model.Windows {
			steps = append(steps, [2]string{"mkdir projects, agent-home, logs -Force", ""})
		} else {
			steps = append(steps, [2]string{"mkdir -p projects agent-home logs", ""})
		}
	}
	steps = append(steps,
		[2]string{"docker compose up -d --build", "first build takes a few minutes"},
		[2]string{"docker compose exec devbox bash", "go inside the box"})
	for _, a := range catalog.Agents {
		if c.HasAgent(a.ID) {
			steps = append(steps, [2]string{a.Command, "start " + a.Name + ", inside the box"})
			break
		}
	}
	cw := 0
	for _, s := range steps {
		cw = max(cw, len(s[0]))
	}
	for i, s := range steps {
		fmt.Fprintf(w, "  %s  %s  %s\n", link.Render(fmt.Sprint(i+1)), cmd.Render(pad(s[0], cw)), dim.Render(s[1]))
	}

	var pages [][3]string
	if d, ok := catalog.DesktopByID(c.Desktop); ok {
		pages = append(pages, [3]string{d.Name + " desktop", fmt.Sprintf("http://localhost:%d", c.DesktopHostPort()), "password " + c.DesktopPassword})
	}
	loginShown := false
	for _, s := range c.Services {
		if !s.Publish {
			continue
		}
		k, _ := catalog.ServiceByID(s.ID)
		for _, sp := range k.Ports {
			if !isWeb(sp.Label) {
				continue
			}
			note := ""
			if s.ID == "phpmyadmin" && c.NeedsDBPassword() {
				note = "root / " + c.DBPassword
				loginShown = true
			}
			name := k.Name
			if i := strings.Index(name, " ("); i > 0 {
				name = name[:i]
			}
			pages = append(pages, [3]string{name, fmt.Sprintf("http://localhost:%d", s.HostPort(sp.Port)), note})
		}
	}
	if len(c.Ports) > 0 {
		var more []string
		for _, p := range c.Ports[1:] {
			more = append(more, fmt.Sprint(p.Host))
		}
		note := "once your dev server runs"
		if len(more) > 0 {
			note = "also " + strings.Join(more, ", ")
		}
		pages = append(pages, [3]string{"Your app", fmt.Sprintf("http://localhost:%d", c.Ports[0].Host), note})
	}
	if len(pages) > 0 {
		fmt.Fprintln(w, "\n "+head.Render("Open in your browser"))
		nw, uw := 0, 0
		for _, p := range pages {
			nw, uw = max(nw, len(p[0])), max(uw, len(p[1]))
		}
		for _, p := range pages {
			fmt.Fprintf(w, "  %s  %s  %s\n", pad(p[0], nw), link.Render(pad(p[1], uw)), dim.Render(p[2]))
		}
	}
	if c.NeedsDBPassword() && !loginShown {
		fmt.Fprintln(w, "\n "+head.Render("Database login")+"  root / "+key.Render(c.DBPassword))
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, dim.Render("  Everything else, including Git with deploy keys and isolation checks, is in "+readmeName+"."))
}
