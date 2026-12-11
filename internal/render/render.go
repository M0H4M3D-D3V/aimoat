// Package render turns checked answers into the setup's files. The same answers
// always produce the same bytes.
package render

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"slices"
	"sort"
	"strconv"
	"strings"
	"text/template"

	"aimoat/internal/catalog"
	"aimoat/internal/model"
	"aimoat/internal/readme"
)

//go:embed templates/*.tmpl
var tmplFS embed.FS

// File is one generated file, relative to the setup folder.
type File struct {
	Path string
	Data []byte
	Mode fs.FileMode
}

type kv struct{ K, V string }

type serviceView struct {
	ID, Name, Image, Version, Connect, Data, Command string
	Env                                              []kv
}

type view struct {
	model.Config
	AnswersJSON  string
	Dockerfile   []string
	CPUs, Memory string
	PIDs         int
	NoProxy      string
	BoxEnv       []kv
	Forwards     []model.Forward
	ForwardList  string
	Services     []serviceView
	Volumes      []string
	Allowlist    []model.SiteGroup
	GuideName    string
	LogDays      int
	GatewayUser  string

	DesktopBoxPort int
	DesktopSession string
	HerdrSetup     []string // run at every start, as the box user
}

func sortedKV(m map[string]string) []kv {
	out := make([]kv, 0, len(m))
	for k, v := range m {
		out = append(out, kv{k, v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].K < out[j].K })
	return out
}

// Dockerfile returns the lines of the box's image, in order.
func Dockerfile(c model.Config) []string {
	apt := []string{"git", "openssh-client", "netcat-openbsd", "ca-certificates", "curl", "unzip", "build-essential",
		"python3", "python3-venv", "python3-pip"}
	for _, l := range catalog.Langs {
		if c.HasLang(l.ID) {
			apt = append(apt, l.Apt...)
		}
	}
	lines := []string{
		fmt.Sprintf("FROM mcr.microsoft.com/playwright:v%s-noble", c.Playwright),
		"RUN apt-get update \\",
		" && apt-get install -y --no-install-recommends \\",
	}
	for i := 0; i < len(apt); i += 6 {
		end := min(i+6, len(apt))
		lines = append(lines, "      "+strings.Join(apt[i:end], " ")+" \\")
	}
	lines = append(lines, " && rm -rf /var/lib/apt/lists/*")
	if d, ok := catalog.DesktopByID(c.Desktop); ok {
		// With recommended packages: a desktop without them lacks icons and themes.
		lines = append(lines,
			"RUN apt-get update \\",
			" && DEBIAN_FRONTEND=noninteractive apt-get install -y \\",
			"      "+strings.Join(append(slices.Clone(catalog.DesktopBase), d.Apt...), " ")+" \\",
			" && rm -rf /var/lib/apt/lists/* \\",
			" && ln -sf vnc.html /usr/share/novnc/index.html",
			// A web browser for the desktop (apps open it to sign in): Playwright's Chromium.
			// (\044 is a dollar sign: Compose would read a written one as its own variable.)
			`RUN ln -s "$(ls -d /ms-playwright/chromium-*/chrome-linux*/chrome | head -n 1)" /usr/local/bin/box-chromium \`,
			` && printf '#!/bin/sh\nexec box-chromium --no-sandbox --no-first-run "\044@"\n' > /usr/local/bin/box-browser \`,
			" && chmod +x /usr/local/bin/box-browser \\",
			` && printf '%s\n' '[Desktop Entry]' 'Type=Application' 'Name=Web Browser' 'Exec=box-browser %U' 'Icon=web-browser' 'Categories=Network;WebBrowser;' 'MimeType=text/html;x-scheme-handler/http;x-scheme-handler/https;' > /usr/share/applications/box-browser.desktop \`,
			` && printf '%s\n' '[Default Applications]' 'text/html=box-browser.desktop' 'x-scheme-handler/http=box-browser.desktop' 'x-scheme-handler/https=box-browser.desktop' > /etc/xdg/mimeapps.list \`,
			" && update-alternatives --install /usr/bin/x-www-browser x-www-browser /usr/local/bin/box-browser 100")
		for _, a := range catalog.DesktopApps {
			if !c.HasDesktopApp(a.ID) {
				continue
			}
			for _, r := range a.Install {
				lines = append(lines, "RUN "+r)
			}
		}
	}

	var envs, paths []string
	var npm []string
	for _, l := range catalog.Langs {
		if !c.HasLang(l.ID) {
			continue
		}
		for _, r := range l.Run {
			lines = append(lines, "RUN "+strings.ReplaceAll(r, "{{V}}", c.Versions[l.ID]))
		}
		if l.NPM != "" {
			npm = append(npm, l.NPM+"@"+versionOr(c.Versions[l.ID]))
		}
		envs = append(envs, l.Env...)
		paths = append(paths, l.Path...)
	}
	for _, a := range catalog.Agents {
		if !c.HasAgent(a.ID) {
			continue
		}
		switch a.Method {
		case catalog.NPM:
			npm = append(npm, a.Package+"@"+versionOr(c.Versions[a.ID]))
		case catalog.Script:
			for _, r := range a.Install {
				lines = append(lines, "RUN "+r)
			}
		case catalog.PyPI:
			spec := a.Package
			if v := c.Versions[a.ID]; v != "" && v != "latest" {
				spec += "==" + v
			}
			lines = append(lines,
				fmt.Sprintf("RUN python3 -m venv /opt/%s && /opt/%s/bin/pip install --no-cache-dir %s && ln -sf /opt/%s/bin/%s /usr/local/bin/%s",
					a.ID, a.ID, spec, a.ID, a.Command, a.Command))
		}
	}
	if len(npm) > 0 {
		lines = append(lines, "RUN npm install -g "+strings.Join(npm, " ")+" && npm cache clean --force")
	}
	if c.UID > 0 && c.UID != 1000 {
		lines = append(lines, fmt.Sprintf("RUN groupmod -o -g %d pwuser && usermod -o -u %d -g %d pwuser", c.GID, c.UID, c.GID))
	}
	// npm installs by the box user go into its home, so they survive rebuilds.
	envs = append(envs, "NPM_CONFIG_PREFIX=/home/pwuser/.npm-global")
	paths = append([]string{"/home/pwuser/.npm-global/bin", "/home/pwuser/.local/bin"}, paths...)
	for _, e := range envs {
		lines = append(lines, "ENV "+e)
	}
	lines = append(lines, "ENV PATH="+strings.Join(paths, ":")+":/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin")
	lines = append(lines, "USER pwuser")
	return lines
}

func versionOr(v string) string {
	if v == "" {
		return "latest"
	}
	return v
}

func newView(c model.Config, guide string) view {
	v := view{Config: c, GuideName: guide, AnswersJSON: strings.ReplaceAll(c.JSON(), "'", "''"), Dockerfile: Dockerfile(c)}
	if s, ok := catalog.SizeByID(c.Size); ok && s.CPUs != "" {
		v.CPUs, v.Memory, v.PIDs = s.CPUs, s.Memory, s.PIDs
	}
	noProxy := []string{"localhost", "127.0.0.1"}
	for _, s := range c.Services {
		noProxy = append(noProxy, s.ID)
	}
	v.NoProxy = strings.Join(noProxy, ",")
	env := map[string]string{}
	for _, a := range catalog.Agents {
		if c.HasAgent(a.ID) {
			for k, val := range a.Env {
				env[k] = val
			}
		}
	}
	if c.HasLang("herdr") {
		env["HERDR_SOCKET_PATH"] = catalog.HerdrSocket
	}
	v.BoxEnv = sortedKV(env)
	v.Forwards = c.Forwards()
	var fl []string
	for _, f := range v.Forwards {
		fl = append(fl, strconv.Itoa(f.Host)+":"+f.Target+":"+strconv.Itoa(f.Port))
	}
	v.ForwardList = strings.Join(fl, " ")
	for _, s := range c.Services {
		k, _ := catalog.ServiceByID(s.ID)
		senv := map[string]string{}
		for key, val := range k.Env {
			senv[key] = c.Expand(val)
		}
		if k.EnvFor != nil {
			for key, val := range k.EnvFor(noProxy[2:]) {
				senv[key] = c.Expand(val)
			}
		}
		sv := serviceView{ID: k.ID, Name: k.Name, Image: k.Image, Version: s.Version, Connect: c.Expand(k.Connect),
			Data: k.DataPath(s.Version), Env: sortedKV(senv)}
		if len(k.Command) > 0 {
			q := make([]string, len(k.Command))
			for i, a := range k.Command {
				q[i] = strconv.Quote(a)
			}
			sv.Command = strings.Join(q, ", ")
		}
		if sv.Data != "" {
			v.Volumes = append(v.Volumes, k.ID+"-data")
		}
		v.Services = append(v.Services, sv)
	}
	v.Allowlist = c.Allowlist()
	v.LogDays = model.LogDays
	// The gateway writes to ./logs. On Linux that folder belongs to you, so the
	// gateway runs with your user ID there; Docker Desktop lets any user write.
	v.GatewayUser = "squid"
	if c.System == model.Linux || c.System == model.WindowsWSL {
		uid, gid := 1000, 1000
		if c.UID > 0 {
			uid, gid = c.UID, c.GID
		}
		v.GatewayUser = fmt.Sprintf("%d:%d", uid, gid)
	}
	if c.HasLang("herdr") {
		v.HerdrSetup = catalog.HerdrSetup(c.HasAgent)
	}
	v.DesktopBoxPort = catalog.DesktopBoxPort
	if d, ok := catalog.DesktopByID(c.Desktop); ok {
		v.DesktopSession = d.Session
	}
	return v
}

func run(name string, data any) ([]byte, error) {
	t, err := template.New(name).Option("missingkey=error").ParseFS(tmplFS, "templates/"+name)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	if err := t.ExecuteTemplate(&b, name, data); err != nil {
		return nil, fmt.Errorf("render %s: %w", name, err)
	}
	return b.Bytes(), nil
}

// Compose renders compose.yaml; guide is the file name of the setup README.
func Compose(c model.Config, guide string) ([]byte, error) {
	c.Normalize()
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return run("compose.yaml.tmpl", newView(c, guide))
}

// Files renders compose.yaml and the setup README (written as readmeName).
func Files(c model.Config, readmeName string) ([]File, error) {
	c.Normalize()
	compose, err := Compose(c, readmeName)
	if err != nil {
		return nil, err
	}
	return []File{
		{Path: "compose.yaml", Data: compose, Mode: 0o644},
		{Path: readmeName, Data: []byte(readme.Markdown(c, readmeName)), Mode: 0o644},
	}, nil
}
