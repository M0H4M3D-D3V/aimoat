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
)

// ErrAborted is returned when the user quits.
var ErrAborted = errors.New("cancelled: nothing was written")

// FolderStatus tells the wizard which working folders already exist.
type FolderStatus struct {
	Projects, AgentHome bool
}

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
	customGit, extraSites string
	size                  string
}

func step(n int, title string) string { return fmt.Sprintf("AIMoat · %d/8 · %s", n, title) }

// build creates every screen of the form; Run shows them.
func build(start model.Config, folders FolderStatus, accessible bool) ([]*huh.Group, map[*huh.Group]func() bool, *answers, *huh.Theme) {
	a := fromConfig(start)
	a.create = !(folders.Projects && folders.AgentHome)
	theme := huh.ThemeCharm()
	hides := map[*huh.Group]func() bool{}
	when := func(g *huh.Group, hide func() bool) *huh.Group {
		hides[g] = hide
		return g.WithHideFunc(hide)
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
	var agentOpts []huh.Option[string]
	for _, ag := range catalog.Agents {
		agentOpts = append(agentOpts, huh.NewOption(fmt.Sprintf("%-20s %s", ag.Name, ag.Vendor), ag.ID).Selected(slices.Contains(a.agents, ag.ID)))
	}
	var provOpts []huh.Option[string]
	for _, p := range catalog.Providers {
		provOpts = append(provOpts, huh.NewOption(p.Name, p.ID).Selected(slices.Contains(a.providers, p.ID)))
	}
	var langOpts []huh.Option[string]
	for _, l := range catalog.Langs {
		langOpts = append(langOpts, huh.NewOption(l.Name, l.ID).Selected(slices.Contains(a.langs, l.ID)))
	}
	var svcOpts []huh.Option[string]
	for _, s := range catalog.Services {
		svcOpts = append(svcOpts, huh.NewOption(fmt.Sprintf("%-17s %s", s.Group, s.Name), s.ID).Selected(slices.Contains(a.services, s.ID)))
	}
	var portOpts []huh.Option[string]
	for _, p := range catalog.Ports {
		v := strconv.Itoa(p.Port)
		portOpts = append(portOpts, huh.NewOption(fmt.Sprintf("%-5d %s", p.Port, p.Label), v).Selected(slices.Contains(a.ports, v)))
	}
	var gitOpts []huh.Option[string]
	for _, g := range catalog.GitHosts {
		gitOpts = append(gitOpts, huh.NewOption(g.Name, g.ID).Selected(slices.Contains(a.gitHosts, g.ID)))
	}
	var sizeOpts []huh.Option[string]
	for _, s := range catalog.Sizes {
		l := s.Name
		if s.ID == "medium" {
			l += "  (recommended)"
		}
		sizeOpts = append(sizeOpts, huh.NewOption(l, s.ID))
	}

	groups := []*huh.Group{
		huh.NewGroup(
			huh.NewNote().Title(step(1, "Where")).
				Description("Writes compose.yaml and README.md in this folder. Nothing is written until you confirm at the end."),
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
			}),
		),
		when(huh.NewGroup(
			huh.NewNote().Title(step(2, "Folders")).
				Description(fmt.Sprintf("projects/     %s\nagent-home/   %s\n\nprojects/ holds your code. agent-home/ is the box's home: agent settings, sign-ins and history. Both are ordinary folders next to compose.yaml.",
					status(folders.Projects), status(folders.AgentHome))),
			huh.NewConfirm().Title("Create the missing folders now?").
				Description("They'll belong to you. Existing folders are never touched.").
				Affirmative("Yes").Negative("No, I'll create them").Value(&a.create),
		), func() bool { return folders.Projects && folders.AgentHome }),
		huh.NewGroup(
			huh.NewMultiSelect[string]().Title(step(3, "Agents")).
				Description("Which agents? Each installs at a pinned version and adds the sites it needs.\nspace to select · / to filter · enter to continue").
				Options(agentOpts...).Height(19).Value(&a.agents).Validate(func(v []string) error {
				if len(v) == 0 {
					return errors.New("choose at least one agent")
				}
				return nil
			}),
		),
		when(huh.NewGroup(
			huh.NewMultiSelect[string]().Title(step(3, "Model providers")).
				Description("Some of your agents can use any model provider. Pick the ones you use; their API sites are added to the allowlist.").
				Options(provOpts...).Height(12).Value(&a.providers),
		), func() bool { return !needsProviders(a.agents) }),
		huh.NewGroup(
			huh.NewMultiSelect[string]().Title(step(4, "Languages")).
				Description("Node.js, Python 3 and Playwright with its browsers are always included. Add more;\neach adds its package registry to the allowlist. space to select · enter to continue").
				Options(langOpts...).Height(12).Value(&a.langs),
		),
		huh.NewGroup(
			huh.NewMultiSelect[string]().Title(step(5, "Services")).
				Description("Each runs in its own container on the internal network: no internet, reachable from\nthe box by name, data kept across rebuilds. space to select · / to filter · enter to continue").
				Options(svcOpts...).Height(23).Value(&a.services),
		),
	}
	for _, s := range catalog.Services {
		s := s
		var fields []huh.Field
		fields = append(fields, huh.NewNote().Title(s.Name).Description(start.Expand(s.Connect)))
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
		if len(fields) > 1 {
			groups = append(groups, when(huh.NewGroup(fields...), func() bool { return !slices.Contains(a.services, s.ID) }))
		}
	}
	groups = append(groups,
		huh.NewGroup(
			huh.NewMultiSelect[string]().Title(step(6, "App ports")).
				Description("Your dev servers inside the box, opened at http://localhost:<port> on this computer only.\nspace to select · enter to continue").
				Options(portOpts...).Height(14).Value(&a.ports),
			huh.NewInput().Title("More ports (optional)").Description("Comma separated, for example 3002, 9000").
				Value(&a.extraPorts).Validate(func(s string) error { _, err := parsePorts(s); return err }),
		),
		huh.NewGroup(
			huh.NewMultiSelect[string]().Title(step(7, "Internet")).
				Description("Only allowlisted sites are reachable; everything else is refused and logged.\nGit hosts you push to:").
				Options(gitOpts...).Value(&a.gitHosts),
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
			huh.NewNote().Title("Allowlist preview").DescriptionFunc(func() string {
				c := a.toConfig(start)
				var lines []string
				for _, g := range c.Allowlist() {
					lines = append(lines, g.Label+": "+strings.Join(g.Sites, " "))
				}
				return strings.Join(lines, "\n")
			}, &a),
		),
		huh.NewGroup(
			huh.NewNote().Title(step(8, "Resources")),
			huh.NewSelect[string]().Title("How much of this computer may the box use?").Options(sizeOpts...).Value(&a.size),
		),
	)

	return groups, hides, a, theme
}

// Run asks every question, starting from start.
func Run(start model.Config, folders FolderStatus, accessible bool) (Result, error) {
	groups, hides, a, theme := build(start, folders, accessible)
	if err := runGroups(groups, hides, theme, accessible); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return Result{}, ErrAborted
		}
		return Result{}, err
	}
	return Result{Config: a.toConfig(start), CreateFolders: a.create && !(folders.Projects && folders.AgentHome)}, nil
}

// runGroups shows the groups as one form; in plain mode it asks group by group
// and applies the hide rules itself (plain forms would ask hidden fields too).
func runGroups(groups []*huh.Group, hides map[*huh.Group]func() bool, theme *huh.Theme, accessible bool) error {
	if !accessible {
		return prep(huh.NewForm(groups...).WithTheme(theme), false).Run()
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
	for i := range c.Services {
		s := &c.Services[i]
		if !s.Publish {
			continue
		}
		k, _ := catalog.ServiceByID(s.ID)
		for _, sp := range k.Ports {
			sp := sp
			slots = append(slots, slot{k.Name + " " + sp.Label, s.HostPort(sp.Port), func(v int) {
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
		)).WithTheme(huh.ThemeCharm()), accessible).Run()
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
	)).WithTheme(huh.ThemeCharm()), accessible).Run()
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
