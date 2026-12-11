// Package model holds the answers as one checked settings object and derives
// everything the templates need from it (allowlist, published ports, versions).
package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"aimoat/internal/catalog"
)

// Version of the answers format stored in compose.yaml.
const Version = 1

// Systems that run Docker.
const (
	Windows    = "windows"
	WindowsWSL = "windows-wsl"
	MacOS      = "macos"
	Linux      = "linux"
)

// Systems in the order the generator offers them.
var Systems = []struct{ ID, Name string }{
	{Windows, "Windows (Docker Desktop, PowerShell)"},
	{WindowsWSL, "Windows with WSL (commands in the WSL terminal)"},
	{MacOS, "macOS"},
	{Linux, "Linux"},
}

// SystemName returns the display name of a system.
func SystemName(id string) string {
	for _, s := range Systems {
		if s.ID == id {
			return s.Name
		}
	}
	return id
}

// Internet modes. The empty value means the allowlist, so setups made before the
// choice existed keep it.
const (
	InternetAllowlist = "allowlist"
	InternetOpen      = "open"
)

// LogDays is how long the gateway keeps traffic records in logs/.
const LogDays = 30

// Service is a chosen service.
type Service struct {
	ID        string      `json:"id"`
	Version   string      `json:"version"`
	Publish   bool        `json:"publish"`
	HostPorts map[int]int `json:"hostPorts,omitempty"` // service port -> port on this computer
}

// Port is a published app port of the box.
type Port struct {
	Box  int `json:"box"`
	Host int `json:"host"`
}

// Config is the complete set of answers.
type Config struct {
	Version         int               `json:"version"`
	Name            string            `json:"name"`
	System          string            `json:"system"`
	UID             int               `json:"uid,omitempty"` // Linux/WSL only; 0 or 1000 means the image default
	GID             int               `json:"gid,omitempty"`
	Agents          []string          `json:"agents"`
	Providers       []string          `json:"providers,omitempty"`
	Langs           []string          `json:"langs,omitempty"`
	Services        []Service         `json:"services,omitempty"`
	DBPassword      string            `json:"dbPassword,omitempty"` // root password of MySQL and MariaDB
	Ports           []Port            `json:"ports,omitempty"`
	GitHosts        []string          `json:"gitHosts,omitempty"`
	CustomGit       string            `json:"customGit,omitempty"`
	Extra           []string          `json:"extraSites,omitempty"`
	Internet        string            `json:"internet,omitempty"`    // "" or "allowlist": listed sites only; "open": any website
	Desktop         string            `json:"desktop,omitempty"`     // desktop shown in the browser; "" means none
	DesktopApps     []string          `json:"desktopApps,omitempty"` // graphical apps installed for the desktop
	DesktopPort     int               `json:"desktopPort,omitempty"` // port on this computer; 0 means the default
	DesktopPassword string            `json:"desktopPassword,omitempty"`
	Size            string            `json:"size"`
	Playwright      string            `json:"playwright"`
	Versions        map[string]string `json:"versions,omitempty"` // agent or language id -> pinned version
}

// Defaults are the recommended answers.
func Defaults(system string) Config {
	c := Config{
		Version: Version, Name: "devbox", System: system,
		Agents: []string{"claude"}, Size: "medium",
		Versions: map[string]string{}, // Playwright and versions are filled in by resolve.Pin
	}
	for _, p := range catalog.Ports {
		if p.Default {
			c.Ports = append(c.Ports, Port{Box: p.Port, Host: p.Port})
		}
	}
	for _, g := range catalog.GitHosts {
		if g.Default {
			c.GitHosts = append(c.GitHosts, g.ID)
		}
	}
	return c
}

var (
	nameRE    = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
	siteRE    = regexp.MustCompile(`^\.?[a-z0-9-]+(\.[a-z0-9-]+)+$`)
	versionRE = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z.+_-]*$`)
)

// ValidSite reports whether s is a host name the allowlist accepts.
func ValidSite(s string) bool { return siteRE.MatchString(s) }

// Validate checks every answer and returns all problems.
func (c Config) Validate() error {
	var errs []error
	add := func(f string, a ...any) { errs = append(errs, fmt.Errorf(f, a...)) }
	if !nameRE.MatchString(c.Name) {
		add("project name %q: use lowercase letters, numbers, - or _, starting with a letter or number", c.Name)
	}
	if SystemName(c.System) == c.System {
		add("unknown system %q", c.System)
	}
	if len(c.Agents) == 0 {
		add("choose at least one agent")
	}
	for _, id := range c.Agents {
		if _, ok := catalog.AgentByID(id); !ok {
			add("unknown agent %q", id)
		}
	}
	for _, id := range c.Providers {
		if _, ok := catalog.ProviderByID(id); !ok {
			add("unknown provider %q", id)
		}
	}
	for _, id := range c.Langs {
		if _, ok := catalog.LangByID(id); !ok {
			add("unknown language %q", id)
		}
	}
	for _, id := range c.GitHosts {
		if _, ok := catalog.GitHostByID(id); !ok {
			add("unknown Git host %q", id)
		}
	}
	if c.CustomGit != "" && !ValidSite(c.CustomGit) {
		add("Git server %q is not a host name like git.example.com", c.CustomGit)
	}
	for _, s := range c.Extra {
		if !ValidSite(s) {
			add("extra site %q is not a host name like example.com or .example.com", s)
		}
	}
	if c.Internet != "" && c.Internet != InternetAllowlist && c.Internet != InternetOpen {
		add("unknown internet mode %q", c.Internet)
	}
	if c.Desktop != "" {
		if _, ok := catalog.DesktopByID(c.Desktop); !ok {
			add("unknown desktop %q", c.Desktop)
		}
		if !desktopPasswordRE.MatchString(c.DesktopPassword) {
			add("desktop password %q: use 6 to 8 lowercase letters and numbers", c.DesktopPassword)
		}
	} else if len(c.DesktopApps) > 0 {
		add("desktop apps need a desktop")
	}
	for _, id := range c.DesktopApps {
		if _, ok := catalog.DesktopAppByID(id); !ok {
			add("unknown desktop app %q", id)
		}
	}
	if _, ok := catalog.SizeByID(c.Size); !ok {
		add("unknown size %q", c.Size)
	}
	if !versionRE.MatchString(c.Playwright) {
		add("Playwright version %q is not valid", c.Playwright)
	}
	for k, v := range c.Versions {
		if !versionRE.MatchString(v) {
			add("version %q for %s is not valid", v, k)
		}
	}
	switch {
	case c.DBPassword == "" && c.NeedsDBPassword():
		add("the database password is missing")
	case c.DBPassword != "" && (len(c.DBPassword) < 6 || len(c.DBPassword) > 40 || !passwordRE.MatchString(c.DBPassword)):
		add("database password %q: use 6 to 40 lowercase letters and numbers, with - between words", c.DBPassword)
	}
	if c.UID < 0 || c.GID < 0 {
		add("user and group IDs can't be negative")
	}

	hostUsed := map[int]string{}
	useHost := func(p int, who string) {
		switch {
		case p < 1 || p > 65535:
			add("%s: port %d is out of range", who, p)
		case p == 3128:
			add("%s: port 3128 is used by the gateway's proxy", who)
		default:
			if prev, ok := hostUsed[p]; ok {
				add("port %d on this computer is used by both %s and %s", p, prev, who)
			}
			hostUsed[p] = who
		}
	}
	boxPorts := map[int]bool{}
	for _, p := range c.Ports {
		if p.Box < 1 || p.Box > 65535 {
			add("app port %d is out of range", p.Box)
		}
		if boxPorts[p.Box] {
			add("app port %d is listed twice", p.Box)
		}
		boxPorts[p.Box] = true
		useHost(p.Host, fmt.Sprintf("app port %d", p.Box))
	}
	if c.Desktop != "" {
		if boxPorts[catalog.DesktopBoxPort] {
			add("app port %d is used by the desktop inside the box", catalog.DesktopBoxPort)
		}
		useHost(c.DesktopHostPort(), "the desktop")
	}
	seen := map[string]bool{}
	for _, s := range c.Services {
		k, ok := catalog.ServiceByID(s.ID)
		if !ok {
			add("unknown service %q", s.ID)
			continue
		}
		if seen[s.ID] {
			add("service %s is listed twice", k.Name)
		}
		seen[s.ID] = true
		if !slices.Contains(k.Versions, s.Version) && !versionRE.MatchString(s.Version) {
			add("%s: version %q is not valid", k.Name, s.Version)
		}
		if s.Publish {
			if k.NoPublish {
				add("%s can only be used from inside the box", k.Name)
			}
			for _, sp := range k.Ports {
				useHost(s.HostPort(sp.Port), fmt.Sprintf("%s %s", k.Name, sp.Label))
			}
		}
	}
	return errors.Join(errs...)
}

// HostPort returns the port on this computer for a service port.
func (s Service) HostPort(p int) int {
	if h, ok := s.HostPorts[p]; ok && h > 0 {
		return h
	}
	if k, ok := catalog.ServiceByID(s.ID); ok {
		for _, sp := range k.Ports {
			if sp.Port == p && sp.Host > 0 {
				return sp.Host
			}
		}
	}
	return p
}

// OpenInternet reports whether the box may reach any website.
func (c Config) OpenInternet() bool { return c.Internet == InternetOpen }

// DesktopHostPort is the port on this computer that opens the desktop.
func (c Config) DesktopHostPort() int {
	if c.DesktopPort > 0 {
		return c.DesktopPort
	}
	return catalog.DesktopBoxPort
}

// HasDesktopApp reports whether a desktop app was chosen.
func (c Config) HasDesktopApp(id string) bool { return slices.Contains(c.DesktopApps, id) }

// HasAgent reports whether an agent was chosen.
func (c Config) HasAgent(id string) bool { return slices.Contains(c.Agents, id) }

// HasLang reports whether a language was chosen.
func (c Config) HasLang(id string) bool { return slices.Contains(c.Langs, id) }

// NeedsProviders reports whether any chosen agent works with any model provider.
func (c Config) NeedsProviders() bool {
	for _, id := range []string{"opencode", "crush", "kilo", "cline", "goose", "aider"} {
		if c.HasAgent(id) {
			return true
		}
	}
	return false
}

// SiteGroup is a labelled part of the allowlist.
type SiteGroup struct {
	Label string
	Sites []string
}

// Allowlist returns the sites the box may reach, grouped and with overlaps removed:
// a leading-dot entry (".example.com") already covers example.com and its subdomains.
func (c Config) Allowlist() []SiteGroup {
	var groups []SiteGroup
	addGroup := func(label string, sites []string) {
		if len(sites) > 0 {
			groups = append(groups, SiteGroup{label, sites})
		}
	}
	for _, a := range catalog.Agents {
		if c.HasAgent(a.ID) && len(a.Sites) > 0 {
			addGroup(a.Name, slices.Clone(a.Sites))
		}
	}
	for _, p := range catalog.Providers {
		if slices.Contains(c.Providers, p.ID) {
			addGroup("Model provider: "+p.Name, slices.Clone(p.Sites))
		}
	}
	addGroup("Package registries", slices.Clone(catalog.BaseSites))
	for _, l := range catalog.Langs {
		if c.HasLang(l.ID) && len(l.Sites) > 0 {
			addGroup(l.Name, slices.Clone(l.Sites))
		}
	}
	for _, g := range catalog.GitHosts {
		if slices.Contains(c.GitHosts, g.ID) {
			addGroup("Git: "+g.Name, slices.Clone(g.Sites))
		}
	}
	if c.CustomGit != "" {
		addGroup("Git: your server", []string{c.CustomGit})
	}
	for _, a := range catalog.DesktopApps {
		if c.Desktop != "" && c.HasDesktopApp(a.ID) && len(a.Sites) > 0 {
			addGroup("Desktop app: "+a.Name, slices.Clone(a.Sites))
		}
	}
	addGroup("Your extra sites", slices.Clone(c.Extra))

	// Remove duplicates and entries covered by a wildcard, keeping first mentions.
	var wild []string
	for _, g := range groups {
		for _, s := range g.Sites {
			if strings.HasPrefix(s, ".") {
				wild = append(wild, s)
			}
		}
	}
	covered := func(s string) bool {
		for _, w := range wild {
			if s != w && (s == w[1:] || strings.HasSuffix(s, w)) {
				return true
			}
		}
		return false
	}
	seen := map[string]bool{}
	var out []SiteGroup
	for _, g := range groups {
		var keep []string
		for _, s := range g.Sites {
			if seen[s] || covered(s) {
				continue
			}
			seen[s] = true
			keep = append(keep, s)
		}
		if len(keep) > 0 {
			out = append(out, SiteGroup{g.Label, keep})
		}
	}
	return out
}

// Forward is one port the gateway publishes on 127.0.0.1 and forwards.
type Forward struct {
	Host   int
	Target string // container name
	Port   int
	Label  string
}

// Forwards lists every published port: the desktop, the box's app ports, then services.
func (c Config) Forwards() []Forward {
	var out []Forward
	if c.Desktop != "" {
		out = append(out, Forward{c.DesktopHostPort(), "devbox", catalog.DesktopBoxPort, "desktop"})
	}
	for _, p := range c.Ports {
		l := catalog.PortLabel(p.Box)
		if l == "" {
			l = "app"
		}
		out = append(out, Forward{p.Host, "devbox", p.Box, l})
	}
	for _, s := range c.Services {
		if !s.Publish {
			continue
		}
		k, _ := catalog.ServiceByID(s.ID)
		for _, sp := range k.Ports {
			out = append(out, Forward{s.HostPort(sp.Port), s.ID, sp.Port, k.Name + " " + sp.Label})
		}
	}
	return out
}

// Sorted returns ids in catalog order, so output never depends on choice order.
func Sorted(ids []string, order []string) []string {
	idx := map[string]int{}
	for i, o := range order {
		idx[o] = i
	}
	out := slices.Clone(ids)
	sort.SliceStable(out, func(i, j int) bool { return idx[out[i]] < idx[out[j]] })
	return slices.Compact(out)
}

// Normalize puts every list in catalog order and removes duplicates.
func (c *Config) Normalize() {
	var order []string
	for _, a := range catalog.Agents {
		order = append(order, a.ID)
	}
	c.Agents = Sorted(c.Agents, order)
	order = nil
	for _, p := range catalog.Providers {
		order = append(order, p.ID)
	}
	c.Providers = Sorted(c.Providers, order)
	order = nil
	for _, l := range catalog.Langs {
		order = append(order, l.ID)
	}
	c.Langs = Sorted(c.Langs, order)
	order = nil
	for _, g := range catalog.GitHosts {
		order = append(order, g.ID)
	}
	c.GitHosts = Sorted(c.GitHosts, order)
	idx := map[string]int{}
	for i, s := range catalog.Services {
		idx[s.ID] = i
	}
	sort.SliceStable(c.Services, func(i, j int) bool { return idx[c.Services[i].ID] < idx[c.Services[j].ID] })
	sort.SliceStable(c.Ports, func(i, j int) bool { return c.Ports[i].Box < c.Ports[j].Box })
	c.Extra = slices.Compact(c.Extra)
	if c.Internet == InternetAllowlist {
		c.Internet = ""
	}
	order = nil
	for _, a := range catalog.DesktopApps {
		order = append(order, a.ID)
	}
	c.DesktopApps = Sorted(c.DesktopApps, order)
	if c.Desktop == "" {
		c.DesktopApps, c.DesktopPort = nil, 0
	}
	if len(c.DesktopApps) == 0 {
		c.DesktopApps = nil
	}
	if c.DesktopPort == catalog.DesktopBoxPort {
		c.DesktopPort = 0
	}
	if c.Versions == nil {
		c.Versions = map[string]string{}
	}
}

// JSON is the compact answers form stored inside compose.yaml.
func (c Config) JSON() string {
	b, _ := json.Marshal(c)
	return string(b)
}

// FromJSON reads answers stored by JSON.
func FromJSON(s string) (Config, error) {
	var c Config
	if err := json.Unmarshal([]byte(s), &c); err != nil {
		return c, err
	}
	if c.Version != Version {
		return c, fmt.Errorf("answers version %d is not supported", c.Version)
	}
	c.Normalize()
	return c, nil
}
