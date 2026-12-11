// Package wizard asks the questions in a terminal UI and fills in a model.Config.
// It reads the disk (folder status) but never writes.
package wizard

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/huh"

	"aimoat/internal/catalog"
	"aimoat/internal/detect"
	"aimoat/internal/model"
	"aimoat/internal/ui"
)

// ErrAborted is returned when the user quits.
var ErrAborted = errors.New("cancelled: nothing was written")

// FolderStatus tells the wizard which working folders already exist.
type FolderStatus struct {
	Projects, AgentHome, Logs bool
}

func (f FolderStatus) all() bool { return f.Projects && f.AgentHome && f.Logs }

// Result is the outcome of the questions.
type Result struct {
	Config        model.Config
	CreateFolders bool
}

type answers struct {
	system, name          string
	create                bool
	agents, providers     []string
	langs, services       []string
	svcVersion            map[string]*string
	svcPublish            map[string]*bool
	ports                 []string
	extraPorts            string
	gitHosts              []string
	internet              string
	customGit, extraSites string
	desktop               string
	desktopApps           []string
	size                  string
}

func step(n int, title string) string {
	return fmt.Sprintf("AIMoat · %d/%d · %s", n, len(Steps), title)
}

// build creates every screen of the form; Run shows them. stepOf tells which
// step of the progress line each question belongs to.
func build(start model.Config, folders FolderStatus, accessible bool) ([]*huh.Group, map[*huh.Group]func() bool, *answers, *huh.Theme, map[huh.Field]int) {
	a := fromConfig(start)
	a.create = !folders.all()
	theme := ui.FormTheme()
	hides := map[*huh.Group]func() bool{}
	stepOf := map[huh.Field]int{}
	var groups []*huh.Group

	// screen adds one screen. With the progress header its title and description
	// sit above the questions; in plain mode they are a note before them.
	screen := func(n int, title, desc string, hide func() bool, fields ...huh.Field) {
		var g *huh.Group
		if accessible {
			g = huh.NewGroup(append([]huh.Field{huh.NewNote().Title(step(n, title)).Description(desc)}, fields...)...)
		} else {
			g = huh.NewGroup(fields...).Title(title).Description(desc)
			for _, f := range fields {
				stepOf[f] = n
			}
		}
		if hide != nil {
			hides[g] = hide
			g.WithHideFunc(hide)
		}
		groups = append(groups, g)
	}
	// multi is a list to pick several items from. The title is always read out in
	// plain mode; with show it is also drawn above the list.
	multi := func(title string, show bool, items []PickItem, value *[]string, validate func([]string) error) huh.Field {
		if !accessible {
			p := NewPicker(items, value).Validate(validate)
			if show {
				p.Title(title)
			}
			return p
		}
		var opts []huh.Option[string]
		for _, it := range items {
			opts = append(opts, huh.NewOption(it.Plain(), it.ID).Selected(slices.Contains(*value, it.ID)))
		}
		ms := huh.NewMultiSelect[string]().Title(title).Options(opts...).Value(value)
		if validate != nil {
			ms.Validate(validate)
		}
		return ms
	}

	var sysOpts []huh.Option[string]
	for _, s := range model.Systems {
		sysOpts = append(sysOpts, huh.NewOption(s.Name, s.ID))
	}
	status := func(exists bool) string {
		if exists {
			return "exists, kept as it is"
		}
		return "missing"
	}
	var agentItems, provItems, langItems, svcItems, portItems, gitItems []PickItem
	for _, ag := range catalog.Agents {
		agentItems = append(agentItems, PickItem{ID: ag.ID, Name: ag.Name, Hint: ag.Vendor})
	}
	for _, p := range catalog.Providers {
		provItems = append(provItems, PickItem{ID: p.ID, Name: p.Name})
	}
	for _, l := range catalog.Langs {
		langItems = append(langItems, PickItem{ID: l.ID, Name: l.Name})
	}
	for _, s := range catalog.Services {
		var ps []string
		for _, p := range s.Ports {
			if len(s.Ports) == 1 {
				ps = append(ps, fmt.Sprintf(":%d", p.Port))
			} else {
				ps = append(ps, fmt.Sprintf(":%d %s", p.Port, p.Label))
			}
		}
		svcItems = append(svcItems, PickItem{ID: s.ID, Group: s.Group, Name: s.Name, Hint: strings.Join(ps, " · ")})
	}
	for _, p := range catalog.Ports {
		portItems = append(portItems, PickItem{ID: strconv.Itoa(p.Port), Name: strconv.Itoa(p.Port), Hint: p.Label})
	}
	for _, g := range catalog.GitHosts {
		gitItems = append(gitItems, PickItem{ID: g.ID, Name: g.Name})
	}
	deskOpts := []huh.Option[string]{huh.NewOption("None: terminal only  (recommended)", "")}
	for _, d := range catalog.Desktops {
		deskOpts = append(deskOpts, huh.NewOption(d.Name+": "+d.Hint, d.ID))
	}
	var appItems []PickItem
	for _, ap := range catalog.DesktopApps {
		appItems = append(appItems, PickItem{ID: ap.ID, Name: ap.Name, Hint: ap.Vendor})
	}
	var sizeOpts []huh.Option[string]
	for _, s := range catalog.Sizes {
		l := s.Name
		if s.ID == "medium" {
			l += "  (recommended)"
		}
		sizeOpts = append(sizeOpts, huh.NewOption(l, s.ID))
	}

	screen(1, "Where", "Writes compose.yaml and README.md in this folder. Nothing is written until you confirm at the end.", nil,
		huh.NewSelect[string]().Title("Which system runs Docker?").
			Description("Decides the commands in your README and, on Linux, the box user's ID.").
			Options(sysOpts...).Value(&a.system),
		huh.NewInput().Title("Project name").
			Description("Lowercase letters, numbers, - or _. Use a different name for each box.").
			Value(&a.name).Validate(func(s string) error {
			if accessible && strings.TrimSpace(s) == "" {
				return nil
			}
			return validName(s)
		}))
	screen(2, "Folders", fmt.Sprintf("projects/     %s\nagent-home/   %s\nlogs/         %s\n\nprojects/ holds your code. agent-home/ is the box's home: agent settings, sign-ins\nand history. logs/ keeps the traffic records; the box can't see it.\nAll are ordinary folders next to compose.yaml.",
		status(folders.Projects), status(folders.AgentHome), status(folders.Logs)),
		folders.all,
		huh.NewConfirm().Title("Create the missing folders now?").
			Description("They'll belong to you. Existing folders are never touched.").
			Affirmative("Yes").Negative("No, I'll create them").Value(&a.create))
	screen(3, "Agents", "Which agents? Each installs at a pinned version and adds the sites it needs.", nil,
		multi("Agents", false, agentItems, &a.agents, func(v []string) error {
			if len(v) == 0 {
				return errors.New("choose at least one agent")
			}
			return nil
		}))
	screen(3, "Model providers", "Some of your agents can use any model provider. Pick the ones you use;\ntheir API sites are added to the allowlist.",
		func() bool { return !needsProviders(a.agents) },
		multi("Model providers", false, provItems, &a.providers, nil))
	screen(4, "Languages and tools", "Node.js, Python 3 and Playwright with its browsers are always included.\nAdd more; each adds the sites it needs to the allowlist.", nil,
		multi("Languages and tools", false, langItems, &a.langs, nil))
	screen(5, "Services", "Each runs in its own container on the internal network: no internet,\nreachable from the box by name, data kept across rebuilds.", nil,
		multi("Services", false, svcItems, &a.services, nil))
	for _, s := range catalog.Services {
		s := s
		var fields []huh.Field
		if len(s.Versions) > 1 {
			var vo []huh.Option[string]
			for _, v := range s.Versions {
				vo = append(vo, huh.NewOption(v, v))
			}
			fields = append(fields, huh.NewSelect[string]().Title("Version").Options(vo...).Value(a.svcVersion[s.ID]))
		}
		if !s.NoPublish {
			var ps []string
			for _, p := range s.Ports {
				ps = append(ps, fmt.Sprintf("%d %s", p.Port, p.Label))
			}
			fields = append(fields, huh.NewConfirm().Title("Also open it on this computer?").
				Description("On 127.0.0.1 only, never your network. Ports: "+strings.Join(ps, ", ")).
				Affirmative("Yes").Negative("No, box only").Value(a.svcPublish[s.ID]))
		}
		if len(fields) > 0 {
			screen(5, s.Name, "From the box: "+start.Expand(s.Connect), func() bool { return !slices.Contains(a.services, s.ID) }, fields...)
		}
	}
	screen(6, "App ports", "Your dev servers inside the box, opened at http://localhost:<port> on this computer only.", nil,
		multi("App ports", false, portItems, &a.ports, nil),
		huh.NewInput().Title("More ports (optional)").Description("Comma separated, for example 3002, 9000").
			Value(&a.extraPorts).Validate(func(s string) error { _, err := parsePorts(s); return err }))
	screen(7, "Internet", fmt.Sprintf("The box reaches the internet only through the gateway. Every request is\nrecorded either way, and kept in logs/ for %d days.", model.LogDays), nil,
		huh.NewSelect[string]().Title("What may the box reach?").
			Options(
				huh.NewOption("Only allowed sites: everything else is refused  (recommended)", model.InternetAllowlist),
				huh.NewOption("Any website: nothing stops data from being sent out", model.InternetOpen),
			).Value(&a.internet))
	screen(7, "Allowed sites", "Only these sites are reachable; everything else is refused and recorded.",
		func() bool { return a.internet == model.InternetOpen },
		multi("Git hosts you push to", true, gitItems, &a.gitHosts, nil),
		huh.NewInput().Title("Your own Git server (optional)").Description("For example git.example.com").
			Value(&a.customGit).Validate(func(s string) error {
			s = strings.ToLower(strings.TrimSpace(s))
			if s != "" && !model.ValidSite(s) {
				return errors.New("use a host name like git.example.com")
			}
			return nil
		}),
		huh.NewInput().Title("Extra sites (optional)").
			Description("Comma separated. A leading dot also allows subdomains, e.g. .example.com").
			Value(&a.extraSites).Validate(func(s string) error {
			for _, x := range splitList(s) {
				if !model.ValidSite(strings.ToLower(x)) {
					return fmt.Errorf("%q is not a host name like example.com", x)
				}
			}
			return nil
		}),
		huh.NewNote().Title("Allowed sites so far").DescriptionFunc(func() string {
			c := a.toConfig(start)
			var lines []string
			lw := 0
			for _, g := range c.Allowlist() {
				lw = max(lw, len(g.Label))
			}
			for _, g := range c.Allowlist() {
				lines = append(lines, fmt.Sprintf("%-*s  %s", lw, g.Label, strings.Join(g.Sites, "  ")))
			}
			return strings.Join(lines, "\n")
		}, &a))
	screen(8, "Desktop", fmt.Sprintf("A desktop inside the box, opened in your browser at http://localhost:%d.\nFor apps that need a window. Adds about 1.5 GB of disk and 0.5 GB of memory.", start.DesktopHostPort()), nil,
		huh.NewSelect[string]().Title("Desktop in the box").Options(deskOpts...).Value(&a.desktop))
	if len(appItems) > 0 {
		screen(8, "Desktop apps", "Which apps should be installed for the desktop? Each adds the sites it needs.\nAll seven together add about 10 GB of disk.",
			func() bool { return a.desktop == "" },
			multi("Desktop apps", false, appItems, &a.desktopApps, nil))
	}
	screen(9, "Size", "How much of this computer may the box use?", nil,
		huh.NewSelect[string]().Title("Resources").Options(sizeOpts...).Value(&a.size))

	return groups, hides, a, theme, stepOf
}

// Run asks every question, starting from start.
func Run(start model.Config, folders FolderStatus, accessible bool) (Result, error) {
	groups, hides, a, theme, stepOf := build(start, folders, accessible)
	if err := runGroups(groups, hides, theme, stepOf, accessible); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return Result{}, ErrAborted
		}
		return Result{}, err
	}
	return Result{Config: a.toConfig(start), CreateFolders: a.create && !folders.all()}, nil
}

// runGroups shows the groups as one form under the progress header; in plain mode
// it asks group by group and applies the hide rules itself (plain forms would ask
// hidden fields too).
func runGroups(groups []*huh.Group, hides map[*huh.Group]func() bool, theme *huh.Theme, stepOf map[huh.Field]int, accessible bool) error {
	if !accessible {
		return runShell(groups, stepOf, theme)
	}
	for _, g := range groups {
		if hide := hides[g]; hide != nil && hide() {
			continue
		}
		if err := prep(huh.NewForm(g).WithTheme(theme), true).Run(); err != nil {
			return err
		}
	}
	return nil
}

func needsProviders(agents []string) bool {
	c := model.Config{Agents: agents}
	return c.NeedsProviders()
}

func fromConfig(c model.Config) *answers {
	a := &answers{
		system: c.System, name: c.Name,
		agents: slices.Clone(c.Agents), providers: slices.Clone(c.Providers),
		langs: slices.Clone(c.Langs), gitHosts: slices.Clone(c.GitHosts),
		customGit: c.CustomGit, extraSites: strings.Join(c.Extra, ", "),
		internet: model.InternetAllowlist, desktop: c.Desktop, desktopApps: slices.Clone(c.DesktopApps),
		size:       c.Size,
		svcVersion: map[string]*string{}, svcPublish: map[string]*bool{},
	}
	for _, s := range catalog.Services {
		v, pub := s.Versions[0], false
		for _, cs := range c.Services {
			if cs.ID == s.ID {
				v, pub = cs.Version, cs.Publish
				a.services = append(a.services, s.ID)
			}
		}
		a.svcVersion[s.ID], a.svcPublish[s.ID] = &v, &pub
	}
	presets := map[int]bool{}
	for _, p := range catalog.Ports {
		presets[p.Port] = true
	}
	var extra []string
	for _, p := range c.Ports {
		if presets[p.Box] {
			a.ports = append(a.ports, strconv.Itoa(p.Box))
		} else {
			extra = append(extra, strconv.Itoa(p.Box))
		}
	}
	a.extraPorts = strings.Join(extra, ", ")
	if c.OpenInternet() {
		a.internet = model.InternetOpen
	}
	return a
}

func (a *answers) toConfig(start model.Config) model.Config {
	c := start
	c.System = a.system
	if n := strings.TrimSpace(a.name); n != "" {
		c.Name = n
	}
	c.Agents = slices.Clone(a.agents)
	c.Providers = nil
	if needsProviders(c.Agents) {
		c.Providers = slices.Clone(a.providers)
	}
	c.Langs = slices.Clone(a.langs)
	c.Services = nil
	for _, s := range catalog.Services {
		if !slices.Contains(a.services, s.ID) {
			continue
		}
		svc := model.Service{ID: s.ID, Version: *a.svcVersion[s.ID], Publish: *a.svcPublish[s.ID] && !s.NoPublish}
		for _, old := range start.Services {
			if old.ID == s.ID && svc.Publish {
				svc.HostPorts = old.HostPorts
			}
		}
		c.Services = append(c.Services, svc)
	}
	oldHost := map[int]int{}
	for _, p := range start.Ports {
		oldHost[p.Box] = p.Host
	}
	extra, _ := parsePorts(a.extraPorts)
	c.Ports = nil
	seen := map[int]bool{}
	for _, s := range append(slices.Clone(a.ports), extra...) {
		n, _ := strconv.Atoi(s)
		if n == 0 || seen[n] {
			continue
		}
		seen[n] = true
		h := n
		if old, ok := oldHost[n]; ok {
			h = old
		}
		c.Ports = append(c.Ports, model.Port{Box: n, Host: h})
	}
	c.GitHosts = slices.Clone(a.gitHosts)
	c.CustomGit = strings.ToLower(strings.TrimSpace(a.customGit))
	c.Extra = nil
	for _, s := range splitList(a.extraSites) {
		c.Extra = append(c.Extra, strings.ToLower(s))
	}
	c.Internet = a.internet
	c.Desktop = a.desktop
	c.DesktopApps = nil
	if c.Desktop != "" {
		c.DesktopApps = slices.Clone(a.desktopApps)
	}
	c.Size = a.size
	c.Normalize()
	return c
}

// ResolvePortClashes makes every published port unique and free. Two choices that
// want the same port on this computer (for example MySQL and MariaDB, or Adminer and
// an app on 8080) are always moved apart. Ports already in use by other programs
// are moved only if the user agrees (or when ask is false).
func ResolvePortClashes(c model.Config, ask bool, accessible bool) (model.Config, []string, error) {
	type slot struct {
		what  string
		host  int
		apply func(int)
	}
	var slots []slot
	for i := range c.Ports {
		p := &c.Ports[i]
		slots = append(slots, slot{fmt.Sprintf("app port %d", p.Box), p.Host, func(v int) { p.Host = v }})
	}
	if c.Desktop != "" {
		slots = append(slots, slot{"the desktop", c.DesktopHostPort(), func(v int) { c.DesktopPort = v }})
	}
	for i := range c.Services {
		s := &c.Services[i]
		if !s.Publish {
			continue
		}
		k, _ := catalog.ServiceByID(s.ID)
		for _, sp := range k.Ports {
			sp := sp
			what := k.Name
			if sp.Label != k.Name {
				what += " " + sp.Label
			}
			slots = append(slots, slot{what, s.HostPort(sp.Port), func(v int) {
				if s.HostPorts == nil {
					s.HostPorts = map[int]int{}
				}
				s.HostPorts[sp.Port] = v
			}})
		}
	}
	taken := map[int]bool{}
	for _, sl := range slots {
		taken[sl.host] = true
	}
	claimed := map[int]bool{}
	var notes []string
	type change struct {
		slot
		to int
	}
	var busy []change
	for _, sl := range slots {
		switch {
		case claimed[sl.host] || sl.host == 3128:
			to := detect.NextFree(sl.host+1, taken)
			taken[to], claimed[to] = true, true
			sl.apply(to)
			notes = append(notes, fmt.Sprintf("%s: %d is already used by another choice; using %d on this computer", sl.what, sl.host, to))
		case !detect.PortFree(sl.host):
			to := detect.NextFree(sl.host+1, taken)
			taken[to], claimed[to] = true, true
			busy = append(busy, change{sl, to})
		default:
			claimed[sl.host] = true
		}
	}
	if len(busy) == 0 {
		return c, notes, nil
	}
	var lines []string
	for _, ch := range busy {
		lines = append(lines, fmt.Sprintf("%s: %d is in use on this computer; %d is free", ch.what, ch.host, ch.to))
	}
	use := true
	if ask {
		err := prep(huh.NewForm(huh.NewGroup(
			huh.NewNote().Title("Some ports are already in use").Description(strings.Join(lines, "\n")+"\n\nOnly the port on this computer changes; inside the box it stays the same."),
			huh.NewConfirm().Title("Use the free ports instead?").Affirmative("Yes").Negative("No, keep mine").Value(&use),
		)).WithTheme(ui.FormTheme()), accessible).Run()
		if errors.Is(err, huh.ErrUserAborted) {
			return c, nil, ErrAborted
		}
		if err != nil {
			return c, nil, err
		}
	}
	for _, ch := range busy {
		if use {
			ch.apply(ch.to)
			notes = append(notes, fmt.Sprintf("%s: using %d on this computer (%d is in use)", ch.what, ch.to, ch.host))
		} else {
			notes = append(notes, fmt.Sprintf("%s: %d is in use now; free it before starting the box", ch.what, ch.host))
		}
	}
	return c, notes, nil
}

// Confirm asks a yes/no question.
func Confirm(title, desc string, def, accessible bool) (bool, error) {
	v := def
	err := prep(huh.NewForm(huh.NewGroup(
		huh.NewConfirm().Title(title).Description(desc).Affirmative("Yes").Negative("No").Value(&v),
	)).WithTheme(ui.FormTheme()), accessible).Run()
	if errors.Is(err, huh.ErrUserAborted) {
		return false, ErrAborted
	}
	return v, err
}

func validName(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return errors.New("enter a name")
	}
	c := model.Config{Name: s}
	if err := c.Validate(); err != nil && strings.Contains(err.Error(), "project name") {
		return errors.New("use lowercase letters, numbers, - or _, starting with a letter or number")
	}
	return nil
}

func parsePorts(s string) ([]string, error) {
	var out []string
	for _, p := range splitList(s) {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return nil, fmt.Errorf("%q is not a port number (1-65535)", p)
		}
		if n == 3128 {
			return nil, errors.New("3128 is used by the gateway's proxy")
		}
		out = append(out, strconv.Itoa(n))
	}
	return out, nil
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
