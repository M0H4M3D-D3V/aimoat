package render

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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
	c.EnsureDBPassword()
	resolve.Pin(&c, true, false)
	return c
}

func minimal(system string) model.Config {
	c := model.Defaults(system)
	resolve.Pin(&c, true, false)
	return c
}

// openDesktop is a box that may reach any website and has every desktop app.
func openDesktop(system, desktop string) model.Config {
	c := minimal(system)
	c.Internet = model.InternetOpen
	c.Desktop = desktop
	for _, a := range catalog.DesktopApps {
		c.DesktopApps = append(c.DesktopApps, a.ID)
	}
	c.EnsureDesktopPassword()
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
		cases := map[string]model.Config{"minimal": minimal(sys.ID), "everything": everything(sys.ID)}
		for _, d := range catalog.Desktops {
			cases["open-"+d.ID] = openDesktop(sys.ID, d.ID)
			withList := openDesktop(sys.ID, d.ID)
			withList.Internet = ""
			cases["allowlist-"+d.ID] = withList
			withHerdr := openDesktop(sys.ID, d.ID)
			withHerdr.Langs = append(withHerdr.Langs, "herdr")
			cases["herdr-"+d.ID] = withHerdr
		}
		for name, c := range cases {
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
				squid := p.Configs["squid_conf"].Content
				checkPrivateRefused(t, squid)
				if c.OpenInternet() {
					if _, ok := p.Configs["allowlist"]; ok || strings.Contains(squid, "allowlist") {
						t.Errorf("an open box must not carry an allowlist")
					}
					if !strings.Contains(squid, "http_access allow all ") || !strings.Contains(squid, "http_access deny !web") {
						t.Errorf("an open box must allow every site but keep the port rules:\n%s", squid)
					}
				} else {
					checkAllowlist(t, p.Configs["allowlist"].Content)
					if !strings.Contains(squid, "http_access allow allowlist\nhttp_access deny all") || strings.Contains(squid, "http_access allow all ") {
						t.Errorf("an allowlist box must refuse everything else:\n%s", squid)
					}
				}
				checkDockerfile(t, c, p.Services["devbox"].Build.DockerfileInline)
				checkReadme(t, c, string(files[1].Data))
				checkShell(t, p.Services["gateway"].Command)
				checkLogs(t, c, p)
				checkDesktop(t, c, p, string(files[1].Data))
				checkHerdr(t, c, p, string(files[1].Data))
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

// checkPrivateRefused makes sure the proxy refuses this computer and private
// networks before any rule that allows sites, in both internet modes.
func checkPrivateRefused(t *testing.T, squid string) {
	t.Helper()
	for _, want := range []string{
		"acl this_computer dstdomain host.docker.internal gateway.docker.internal",
		"127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "169.254.0.0/16", "::1", "fc00::/7", "fe80::/10",
		"http_access deny this_computer\n", "http_access deny private_net\n",
	} {
		if !strings.Contains(squid, want) {
			t.Errorf("squid.conf lacks %q:\n%s", want, squid)
		}
	}
	allow := strings.Index(squid, "http_access allow")
	for _, deny := range []string{"http_access deny this_computer", "http_access deny private_net"} {
		if i := strings.Index(squid, deny); i < 0 || allow < 0 || i > allow {
			t.Errorf("%q must come before the first allow rule:\n%s", deny, squid)
		}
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
	// Compose and its builder read $NAME, ${NAME} and %{...} as their own; only $(command) is safe.
	if m := regexp.MustCompile(`\$[^(]|%\{`).FindString(df); m != "" {
		t.Errorf("the Dockerfile uses %q, which Compose would replace; use $(command) instead", m)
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
		if !strings.Contains(r, c.Expand(k.Connect)) {
			t.Errorf("README doesn't show how to reach %s", k.Name)
		}
	}
	for _, f := range c.Forwards() {
		if !strings.Contains(r, "localhost:"+strconv.Itoa(f.Host)) {
			t.Errorf("README doesn't show localhost:%d", f.Host)
		}
	}
	if !strings.Contains(r, "http://host.docker.internal/\n") {
		t.Errorf("README should check that this computer is refused through the proxy")
	}
	if c.System == model.Windows && !strings.Contains(r, "mkdir projects, agent-home") {
		t.Errorf("Windows README should use the PowerShell mkdir")
	}
	if c.System != model.Windows && !strings.Contains(r, "mkdir -p projects agent-home") {
		t.Errorf("README should use mkdir -p")
	}
}

// checkLogs: the gateway stores the traffic records where the box can't reach them.
func checkLogs(t *testing.T, c model.Config, p *types.Project) {
	t.Helper()
	gw := p.Services["gateway"]
	if len(gw.Volumes) != 1 || gw.Volumes[0].Type != "bind" || gw.Volumes[0].Target != "/logs" || !strings.HasSuffix(filepath.ToSlash(gw.Volumes[0].Source), "/logs") {
		t.Errorf("gateway mounts %v, want only ./logs", gw.Volumes)
	}
	for _, v := range p.Services["devbox"].Volumes {
		if strings.Contains(v.Source, "logs") || v.Target == "/logs" {
			t.Errorf("the box must not see the traffic records")
		}
	}
	script := gw.Command[2]
	for _, want := range []string{"/logs/traffic-", "-mtime +" + strconv.Itoa(model.LogDays), "accepting connection", "squid -N"} {
		if !strings.Contains(script, want) {
			t.Errorf("gateway script lacks %q", want)
		}
	}
	if !strings.Contains(p.Configs["squid_conf"].Content, "access_log stdio:/dev/stdout aimoat") {
		t.Errorf("squid doesn't use the record format")
	}
	linux := c.System == model.Linux || c.System == model.WindowsWSL
	if numeric := regexp.MustCompile(`^[0-9]+:[0-9]+$`).MatchString(gw.User); numeric != linux {
		t.Errorf("gateway user %q on %s: it must be your user ID on Linux, so it can write to logs/", gw.User, c.System)
	}
}

// checkDesktop: the desktop is opened through the gateway on this computer only.
func checkDesktop(t *testing.T, c model.Config, p *types.Project, r string) {
	t.Helper()
	box := p.Services["devbox"]
	fw := *p.Services["gateway"].Environment["FORWARDS"]
	target := ":devbox:" + strconv.Itoa(catalog.DesktopBoxPort)
	if c.Desktop == "" {
		cmd := strings.Join(box.Command, " ")
		if strings.Contains(cmd, "Xtigervnc") || strings.Contains(cmd, "websockify") || strings.Contains(fw, target) || strings.Contains(r, "### Desktop") {
			t.Errorf("a box without a desktop must not start or publish one")
		}
		return
	}
	d, _ := catalog.DesktopByID(c.Desktop)
	if !strings.Contains(fw, strconv.Itoa(c.DesktopHostPort())+target) {
		t.Errorf("the desktop isn't forwarded: %q", fw)
	}
	if len(box.Command) != 3 || !strings.Contains(box.Command[2], d.Session) || !strings.Contains(box.Command[2], "$DESKTOP_PASSWORD") {
		t.Fatalf("the box doesn't start the %s desktop: %v", d.Name, box.Command)
	}
	if !strings.Contains(box.Command[2], "-localhost") {
		t.Errorf("the screen server must listen inside the box only")
	}
	checkShell2(t, box.Command[2])
	if box.Environment["DESKTOP_PASSWORD"] == nil || *box.Environment["DESKTOP_PASSWORD"] != c.DesktopPassword || len(c.DesktopPassword) != 8 {
		t.Errorf("desktop password %q isn't set or isn't 8 characters", c.DesktopPassword)
	}
	df := box.Build.DockerfileInline
	for _, pkg := range append(slices.Clone(catalog.DesktopBase), d.Apt...) {
		if !strings.Contains(df, pkg) {
			t.Errorf("Dockerfile doesn't install %s", pkg)
		}
	}
	for _, a := range catalog.DesktopApps {
		if c.HasDesktopApp(a.ID) && (!strings.Contains(df, a.Install[0]) || !strings.Contains(r, "`"+a.Command+"`")) {
			t.Errorf("%s isn't installed or isn't in the README", a.Name)
		}
	}
	if a, _ := catalog.DesktopAppByID("chatgpt"); c.HasDesktopApp(a.ID) {
		// Without the flag the app exits at once, so its menu entry must get it after the install.
		fix := strings.Index(df, "RUN sed -i 's|^\\(Exec=[^ ]*\\)|\\1 --no-sandbox|' /usr/share/applications/chatgpt.desktop")
		if fix < 0 || fix < strings.Index(df, a.Install[0]) {
			t.Errorf("ChatGPT's menu entry isn't fixed after the install")
		}
	}
	if !strings.Contains(r, "`"+c.DesktopPassword+"`") || !strings.Contains(r, d.Name) {
		t.Errorf("README doesn't tell how to open the desktop")
	}
}

func checkShell2(t *testing.T, script string) {
	t.Helper()
	sh, err := exec.LookPath("sh")
	if err != nil {
		return
	}
	if out, err := exec.Command(sh, "-n", "-c", script).CombinedOutput(); err != nil {
		t.Errorf("script has a syntax error: %v\n%s", err, out)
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

func TestSetupsFromBeforeTheNewChoicesKeepTheAllowlist(t *testing.T) {
	old := `{"version":1,"name":"devbox","system":"linux","agents":["claude"],"size":"medium","playwright":"1.65.2","versions":{"claude":"2.1.0"}}`
	c, err := model.FromJSON(old)
	if err != nil {
		t.Fatal(err)
	}
	if c.OpenInternet() || c.Desktop != "" {
		t.Fatalf("an earlier setup must stay on the allowlist without a desktop")
	}
	data, err := Compose(c, "README.md")
	if err != nil {
		t.Fatal(err)
	}
	p := load(t, data)
	if _, ok := p.Configs["allowlist"]; !ok {
		t.Errorf("an earlier setup lost its allowlist")
	}
	// Unknown modes and a desktop without a password are refused.
	c.Internet = "everything"
	if _, err := Compose(c, "README.md"); err == nil {
		t.Errorf("an unknown internet mode should not render")
	}
	c.Internet, c.Desktop = "", "xfce"
	if _, err := Compose(c, "README.md"); err == nil {
		t.Errorf("a desktop without a password should not render")
	}
	c.EnsureDesktopPassword()
	c.Ports = []model.Port{{Box: catalog.DesktopBoxPort, Host: 7000}}
	if _, err := Compose(c, "README.md"); err == nil {
		t.Errorf("an app on the desktop's port inside the box should not render")
	}
}

func TestAnswersRoundTripThroughCompose(t *testing.T) {
	c := everything(model.Linux)
	c.Internet, c.Desktop, c.DesktopPort = model.InternetOpen, "xfce", 6090
	c.EnsureDesktopPassword()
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

func TestDatabasePasswordAndWebClient(t *testing.T) {
	c := everything(model.Linux)
	if !regexp.MustCompile(`^[a-z]+-[a-z]+-[0-9]{2}$`).MatchString(c.DBPassword) {
		t.Fatalf("password %q is not word-word-number", c.DBPassword)
	}
	seen := map[string]bool{}
	for range 20 {
		seen[model.NewPassword()] = true
	}
	if len(seen) < 15 {
		t.Errorf("passwords repeat too often: %d different ones in 20", len(seen))
	}
	files, err := Files(c, "README.md")
	if err != nil {
		t.Fatal(err)
	}
	p := load(t, files[0].Data)
	env := func(svc, key string) string {
		if v := p.Services[svc].Environment[key]; v != nil {
			return *v
		}
		return ""
	}
	if env("mysql", "MYSQL_ROOT_PASSWORD") != c.DBPassword || env("mariadb", "MARIADB_ROOT_PASSWORD") != c.DBPassword {
		t.Errorf("the databases don't get the setup's password")
	}
	if bytes.Contains(files[0].Data, []byte("EMPTY")) || bytes.Contains(files[0].Data, []byte(model.PasswordPlaceholder)) {
		t.Errorf("compose.yaml still allows an empty password or has a placeholder left")
	}
	if env("phpmyadmin", "PMA_HOSTS") != "mysql,mariadb" {
		t.Errorf("phpMyAdmin should offer both databases, got %q", env("phpmyadmin", "PMA_HOSTS"))
	}
	if !strings.Contains(string(files[1].Data), "password `"+c.DBPassword+"`") {
		t.Errorf("README doesn't tell the database password")
	}

	// Only MySQL: phpMyAdmin opens straight on it. No database: it asks for a server.
	c.Services = []model.Service{{ID: "mysql", Version: "8.4"}, {ID: "phpmyadmin", Version: "5", Publish: true}}
	data, err := Compose(c, "README.md")
	if err != nil {
		t.Fatal(err)
	}
	p = load(t, data)
	if env("phpmyadmin", "PMA_HOST") != "mysql" {
		t.Errorf("phpMyAdmin should point at mysql")
	}
	if !strings.Contains(*p.Services["gateway"].Environment["FORWARDS"], "8089:phpmyadmin:80") {
		t.Errorf("phpMyAdmin isn't forwarded to localhost:8089")
	}
	c.Services = c.Services[1:]
	c.DBPassword = ""
	if data, err = Compose(c, "README.md"); err != nil {
		t.Fatal(err)
	}
	p = load(t, data)
	if env("phpmyadmin", "PMA_ARBITRARY") != "1" {
		t.Errorf("phpMyAdmin without a database should ask for the server")
	}

	// A setup with a database but no password must be refused, not started open.
	c.Services = []model.Service{{ID: "mysql", Version: "8.4"}}
	if _, err := Compose(c, "README.md"); err == nil {
		t.Errorf("a database without a password should not render")
	}
	c.DBPassword = `x" y`
	if _, err := Compose(c, "README.md"); err == nil {
		t.Errorf("an unsafe password should not render")
	}
}

func checkHerdr(t *testing.T, c model.Config, p *types.Project, r string) {
	t.Helper()
	box := p.Services["devbox"]
	cmd := strings.Join(box.Command, " ")
	df := box.Build.DockerfileInline
	if !c.HasLang("herdr") {
		if strings.Contains(cmd, "herdr") || strings.Contains(df, "herdr") || box.Environment["HERDR_SOCKET_PATH"] != nil {
			t.Errorf("herdr wasn't chosen but is installed or set up")
		}
		if c.Desktop == "" && cmd != "sleep infinity" {
			t.Errorf("a box without a desktop or herdr must only wait: %v", box.Command)
		}
		return
	}
	if e := box.Environment["HERDR_SOCKET_PATH"]; e == nil || *e != catalog.HerdrSocket {
		t.Errorf("herdr's socket must be outside the shared home")
	}
	if !strings.Contains(df, "https://herdr.dev/install.sh | HERDR_INSTALL_DIR=/usr/local/bin sh") {
		t.Errorf("herdr isn't installed system-wide")
	}
	if !strings.Contains(r, "Herdr") {
		t.Errorf("README doesn't mention herdr")
	}
	if !strings.HasSuffix(strings.TrimSpace(cmd), "exec sleep infinity") {
		t.Errorf("the box must still wait after the herdr setup: %v", box.Command)
	}
	for _, a := range catalog.Agents {
		if !c.HasAgent(a.ID) {
			continue
		}
		if a.Skills != "" && !strings.Contains(cmd, "herdr --skill > ~/"+a.Skills+"/herdr/SKILL.md.new && mv ~/"+a.Skills+"/herdr/SKILL.md.new ~/"+a.Skills+"/herdr/SKILL.md") {
			t.Errorf("herdr skill isn't written for %s", a.Name)
		}
		if a.Herdr != "" && !strings.Contains(cmd, "herdr integration install "+a.Herdr) {
			t.Errorf("herdr integration isn't installed for %s", a.Name)
		}
	}
}
