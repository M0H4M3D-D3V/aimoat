package render

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/compose-spec/compose-go/v2/cli"
	"github.com/compose-spec/compose-go/v2/types"

	"aimoat/internal/catalog"
	"aimoat/internal/model"
	"aimoat/internal/readme"
	"aimoat/internal/resolve"
)

func everything(system string) model.Config {
	c := model.Defaults(system)
	c.Name = "full-box"
	c.Agents = nil
	for _, a := range catalog.Agents {
		c.Agents = append(c.Agents, a.ID)
	}
	for _, p := range catalog.Providers {
		c.Providers = append(c.Providers, p.ID)
	}
	for _, l := range catalog.Langs {
		c.Langs = append(c.Langs, l.ID)
	}
	next := 20000
	for _, s := range catalog.Services {
		svc := model.Service{ID: s.ID, Version: s.Versions[len(s.Versions)-1], Publish: !s.NoPublish}
		if svc.Publish {
			svc.HostPorts = map[int]int{}
			for _, p := range s.Ports {
				svc.HostPorts[p.Port] = next
				next++
			}
		}
		c.Services = append(c.Services, svc)
	}
	c.Ports = nil
	for _, p := range catalog.Ports {
		c.Ports = append(c.Ports, model.Port{Box: p.Port, Host: p.Port})
	}
	for _, g := range catalog.GitHosts {
		c.GitHosts = append(c.GitHosts, g.ID)
	}
	c.CustomGit = "git.example.com"
	c.Extra = []string{".example.com", "docs.example.org", "api.anthropic.com"}
	c.Size = "large"
	if system == model.Linux {
		c.UID, c.GID = 1001, 1001
	}
	resolve.Pin(&c, true, false)
	return c
}

func minimal(system string) model.Config {
	c := model.Defaults(system)
	resolve.Pin(&c, true, false)
	return c
}

func load(t *testing.T, data []byte) *types.Project {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "compose.yaml"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	opts, err := cli.NewProjectOptions([]string{filepath.Join(dir, "compose.yaml")}, cli.WithWorkingDirectory(dir), cli.WithConsistency(true))
	if err != nil {
		t.Fatal(err)
	}
	p, err := cli.ProjectFromOptions(context.Background(), opts)
	if err != nil {
		t.Fatalf("compose.yaml does not load: %v", err)
	}
	return p
}

func TestGeneratedSetupsLoadAndKeepIsolation(t *testing.T) {
	for _, sys := range model.Systems {
		for name, c := range map[string]model.Config{"minimal": minimal(sys.ID), "everything": everything(sys.ID)} {
			t.Run(sys.ID+"/"+name, func(t *testing.T) {
				files, err := Files(c, "README.md")
				if err != nil {
					t.Fatal(err)
				}
				again, _ := Files(c, "README.md")
				for i := range files {
					if !bytes.Equal(files[i].Data, again[i].Data) {
						t.Fatalf("%s differs between two renders", files[i].Path)
					}
					if bytes.Contains(files[i].Data, []byte("\r")) {
						t.Errorf("%s contains a carriage return", files[i].Path)
					}
				}
				p := load(t, files[0].Data)
				check(t, c, p)
				checkAllowlist(t, p.Configs["allowlist"].Content)
				checkDockerfile(t, c, p.Services["devbox"].Build.DockerfileInline)
				checkReadme(t, c, string(files[1].Data))
				checkShell(t, p.Services["gateway"].Command)
			})
		}
	}
}

func check(t *testing.T, c model.Config, p *types.Project) {
	t.Helper()
	want := []string{"devbox", "gateway"}
	for _, s := range c.Services {
		want = append(want, s.ID)
	}
	var got []string
	for n := range p.Services {
		got = append(got, n)
	}
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("services %v, want %v", got, want)
	}
	if !p.Networks["internal"].Internal {
		t.Errorf("network internal must be internal")
	}
	for n, s := range p.Services {
		if s.Privileged || s.Pid == "host" || s.Ipc == "host" || s.NetworkMode == "host" {
			t.Errorf("%s: privileged or host namespace", n)
		}
		if !slices.Contains(s.SecurityOpt, "no-new-privileges:true") {
			t.Errorf("%s: no-new-privileges missing", n)
		}
		for _, v := range s.Volumes {
			if strings.Contains(v.Source, "docker.sock") {
				t.Errorf("%s mounts the Docker socket", n)
			}
		}
		if len(s.CapAdd) != 0 {
			t.Errorf("%s adds capabilities %v", n, s.CapAdd)
		}
		var nets []string
		for k := range s.Networks {
			nets = append(nets, k)
		}
		slices.Sort(nets)
		if n == "gateway" {
			if !slices.Equal(nets, []string{"internal", "outside"}) {
				t.Errorf("gateway networks %v", nets)
			}
			for _, port := range s.Ports {
				if port.HostIP != "127.0.0.1" {
					t.Errorf("gateway publishes %d on %q", port.Target, port.HostIP)
				}
			}
			continue
		}
		if !slices.Equal(nets, []string{"internal"}) {
			t.Errorf("%s networks %v: everything except the gateway must be internal only", n, nets)
		}
		if len(s.Ports) != 0 {
			t.Errorf("%s publishes ports itself; only the gateway may", n)
		}
	}
	box := p.Services["devbox"]
	if !slices.Equal(box.CapDrop, []string{"ALL"}) {
		t.Errorf("devbox cap_drop %v", box.CapDrop)
	}
	var binds []string
	for _, v := range box.Volumes {
		binds = append(binds, v.Type+":"+v.Target)
	}
	if !slices.Equal(binds, []string{"bind:/workspace/projects", "bind:/home/pwuser"}) {
		t.Errorf("devbox mounts %v", binds)
	}
	for _, s := range c.Services {
		if !strings.Contains(*box.Environment["NO_PROXY"], s.ID) {
			t.Errorf("NO_PROXY misses %s, so the box would reach it through the proxy", s.ID)
		}
	}
	if len(p.Services["gateway"].Ports) != len(c.Forwards()) {
		t.Errorf("gateway publishes %d ports, want %d", len(p.Services["gateway"].Ports), len(c.Forwards()))
	}
	fw := strings.Fields(*p.Services["gateway"].Environment["FORWARDS"])
	if len(fw) != len(c.Forwards()) {
		t.Errorf("FORWARDS has %d entries, want %d", len(fw), len(c.Forwards()))
	}
	if c.Size != "none" && box.PidsLimit == 0 {
		t.Errorf("devbox has no process limit")
	}
}

func checkAllowlist(t *testing.T, content string) {
	t.Helper()
	var sites []string
	for _, l := range strings.Split(content, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if !model.ValidSite(l) {
			t.Errorf("allowlist line %q is not a site", l)
		}
		sites = append(sites, l)
	}
	for _, s := range sites {
		for _, w := range sites {
			if w != s && strings.HasPrefix(w, ".") && (s == w[1:] || strings.HasSuffix(s, w)) {
				t.Errorf("allowlist has %q, already covered by %q (Squid may refuse to start)", s, w)
			}
		}
	}
	for _, base := range catalog.BaseSites {
		if !slices.Contains(sites, base) {
			t.Errorf("allowlist misses %s", base)
		}
	}
}

func checkDockerfile(t *testing.T, c model.Config, df string) {
	t.Helper()
	lines := strings.Split(df, "\n")
	for i := 1; i < len(lines); i++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), "&&") && !strings.HasSuffix(lines[i-1], "\\") {
			t.Errorf("line %q continues a command but the line before doesn't end with a backslash", lines[i])
		}
	}
	if !strings.HasSuffix(strings.TrimSpace(df), "USER pwuser") {
		t.Errorf("the image must end as the normal user")
	}
	if strings.Contains(df, "{{V}}") {
		t.Errorf("a version placeholder was left in the Dockerfile")
	}
	for _, a := range catalog.Agents {
		if !c.HasAgent(a.ID) {
			continue
		}
		switch a.Method {
		case catalog.NPM:
			if !strings.Contains(df, a.Package+"@"+c.Versions[a.ID]) {
				t.Errorf("Dockerfile doesn't install %s@%s", a.Package, c.Versions[a.ID])
			}
		case catalog.PyPI:
			if !strings.Contains(df, a.Package+"=="+c.Versions[a.ID]) {
				t.Errorf("Dockerfile doesn't install %s==%s", a.Package, c.Versions[a.ID])
			}
		case catalog.Script:
			if !strings.Contains(df, a.Install[0]) {
				t.Errorf("Dockerfile doesn't run %s's installer", a.Name)
			}
		}
	}
	if c.HasLang("go") && !strings.Contains(df, "go"+c.Versions["go"]+".linux-") {
		t.Errorf("Go download doesn't use the pinned version")
	}
	if c.UID > 0 && !strings.Contains(df, "usermod -o -u 1001") {
		t.Errorf("box user isn't set to the host user")
	}
	if strings.Index(df, "npm install -g") > strings.Index(df, "NPM_CONFIG_PREFIX") {
		t.Errorf("agents must be installed before npm is pointed at the home folder")
	}
}

func checkReadme(t *testing.T, c model.Config, r string) {
	t.Helper()
	if !strings.HasPrefix(r, readme.Marker) {
		t.Errorf("README lacks the generated marker")
	}
	for _, a := range catalog.Agents {
		if c.HasAgent(a.ID) && !strings.Contains(r, "`"+a.Command+"`") {
			t.Errorf("README doesn't show the %s command", a.Name)
		}
	}
	for _, s := range c.Services {
		k, _ := catalog.ServiceByID(s.ID)
		if !strings.Contains(r, k.Connect) {
			t.Errorf("README doesn't show how to reach %s", k.Name)
		}
	}
	for _, f := range c.Forwards() {
		if !strings.Contains(r, "localhost:"+strconv.Itoa(f.Host)) {
			t.Errorf("README doesn't show localhost:%d", f.Host)
		}
	}
	if c.System == model.Windows && !strings.Contains(r, "mkdir projects, agent-home") {
		t.Errorf("Windows README should use the PowerShell mkdir")
	}
	if c.System != model.Windows && !strings.Contains(r, "mkdir -p projects agent-home") {
		t.Errorf("README should use mkdir -p")
	}
}

// checkShell syntax-checks the gateway script with a POSIX shell, when one exists.
func checkShell(t *testing.T, cmd types.ShellCommand) {
	t.Helper()
	sh, err := exec.LookPath("sh")
	if err != nil || len(cmd) < 3 {
		return
	}
	out, err := exec.Command(sh, "-n", "-c", cmd[2]).CombinedOutput()
	if err != nil {
		t.Errorf("gateway script has a syntax error: %v\n%s", err, out)
	}
	if !strings.Contains(cmd[2], "${f%%:*}") || !strings.Contains(cmd[2], "$FORWARDS") {
		t.Errorf("gateway script lost its shell variables: %q", cmd[2])
	}
}

func TestAnswersRoundTripThroughCompose(t *testing.T) {
	c := everything(model.Linux)
	data, err := Compose(c, "README.md")
	if err != nil {
		t.Fatal(err)
	}
	p := load(t, data)
	ext, ok := p.Extensions["x-aimoat"].(map[string]any)
	if !ok {
		t.Fatalf("x-aimoat extension missing")
	}
	got, err := model.FromJSON(ext["answers"].(string))
	if err != nil {
		t.Fatal(err)
	}
	c.Normalize()
	if got.JSON() != c.JSON() {
		t.Errorf("answers changed in the round trip:\n%s\n%s", got.JSON(), c.JSON())
	}
}

func TestOverlappingSitesAreMerged(t *testing.T) {
	c := minimal(model.MacOS)
	c.Extra = []string{"api.anthropic.com", "claude.ai", ".anthropic.com"}
	for _, g := range c.Allowlist() {
		for _, s := range g.Sites {
			if s == "api.anthropic.com" || s == "claude.ai" {
				t.Errorf("%s should be covered by a wildcard", s)
			}
		}
	}
}
