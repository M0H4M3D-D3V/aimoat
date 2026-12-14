// Package catalog lists everything the generator can put in a box: agents, model
// providers, languages, services, app ports and Git hosts, with the internet sites
// each one needs.
package catalog

import (
	"slices"
	"strings"
)

// Install methods for agents.
const (
	NPM    = "npm"
	Script = "script"
	PyPI   = "pypi"
)

// Agent is an AI coding CLI.
type Agent struct {
	ID      string
	Name    string
	Vendor  string
	Method  string // NPM, Script or PyPI
	Package string // npm or PyPI package; empty for Script
	Command string
	Install []string // Dockerfile RUN lines for Script installs (run as root)
	Sites   []string // the agent's own API and sign-in sites
	Env     map[string]string
	Note    string // shown in the README
	Skills  string // the agent's own folder for skills, relative to its home ("" = none)
	Herdr   string // name of Herdr's built-in integration for this agent ("" = none)
}

// Agents, in the order the generator shows them. The sites are what each
// agent needs from inside the box to sign in and work, without telemetry. They were
// reviewed against the agents' documentation or source in December 2026; Cursor and
// the closed-source agents could only be checked against their documentation.
var Agents = []Agent{
	{ID: "claude", Name: "Claude Code", Vendor: "Anthropic", Method: NPM, Package: "@anthropic-ai/claude-code", Command: "claude",
		Sites: []string{".anthropic.com", ".claude.ai", ".claude.com"}, Env: map[string]string{"DISABLE_AUTOUPDATER": "1"}, Skills: ".claude/skills", Herdr: "claude"},
	{ID: "codex", Name: "Codex CLI", Vendor: "OpenAI", Method: NPM, Package: "@openai/codex", Command: "codex",
		Sites: []string{"api.openai.com", "auth.openai.com", "chatgpt.com"}, Skills: ".agents/skills", Herdr: "codex"},
	{ID: "gemini", Name: "Gemini CLI", Vendor: "Google", Method: NPM, Package: "@google/gemini-cli", Command: "gemini",
		Sites: []string{"generativelanguage.googleapis.com", "cloudcode-pa.googleapis.com", "oauth2.googleapis.com", "www.googleapis.com", "accounts.google.com"}, Skills: ".gemini/skills"},
	{ID: "copilot", Name: "GitHub Copilot CLI", Vendor: "GitHub", Method: NPM, Package: "@github/copilot", Command: "copilot",
		Sites: []string{".githubcopilot.com", "api.github.com", "github.com"}, Skills: ".copilot/skills", Herdr: "copilot"},
	{ID: "cursor", Name: "Cursor CLI", Vendor: "Cursor", Method: Script, Command: "cursor-agent",
		Install: []string{
			"curl -fsSL https://cursor.com/install | HOME=/opt/cursor bash",
			"ln -sf /opt/cursor/.local/bin/cursor-agent /usr/local/bin/cursor-agent",
			"chmod -R a+rX /opt/cursor",
		},
		Sites: []string{".cursor.com", ".cursor.sh"},
		Note:  "Installed with Cursor's script at build time (newest version, not pinned).", Skills: ".cursor/skills", Herdr: "cursor"},
	{ID: "opencode", Name: "OpenCode", Vendor: "SST", Method: NPM, Package: "opencode-ai", Command: "opencode",
		Sites: []string{".opencode.ai", "models.dev"}, Note: "Works with any model provider; the allowed providers are listed under Internet access.", Skills: ".config/opencode/skills", Herdr: "opencode"},
	{ID: "qwen", Name: "Qwen Code", Vendor: "Alibaba", Method: NPM, Package: "@qwen-code/qwen-code", Command: "qwen",
		Sites: []string{".qwen.ai", "dashscope.aliyuncs.com", "dashscope-intl.aliyuncs.com", "dashscope-us.aliyuncs.com"}, Skills: ".qwen/skills", Herdr: "qwen"},
	{ID: "amp", Name: "Amp", Vendor: "Sourcegraph", Method: NPM, Package: "@sourcegraph/amp", Command: "amp",
		Sites: []string{".ampcode.com"}, Skills: ".config/agents/skills"},
	{ID: "crush", Name: "Crush", Vendor: "Charm", Method: NPM, Package: "@charmland/crush", Command: "crush",
		Sites: []string{"catwalk.charm.land"}, // provider list, fetched at startup
		Note:  "Works with any model provider; the allowed providers are listed under Internet access.", Skills: ".config/crush/skills"},
	{ID: "auggie", Name: "Auggie", Vendor: "Augment Code", Method: NPM, Package: "@augmentcode/auggie", Command: "auggie",
		Sites: []string{".augmentcode.com"}, Skills: ".augment/skills"},
	{ID: "kilo", Name: "Kilo Code CLI", Vendor: "Kilo Code", Method: NPM, Package: "@kilocode/cli", Command: "kilo",
		Sites: []string{".kilo.ai", ".kiloapps.io", ".kilocode.ai", "models.dev"}, Note: "Works with Kilo's gateway or any model provider listed under Internet access.", Skills: ".kilo/skills", Herdr: "kilo"},
	{ID: "cline", Name: "Cline CLI", Vendor: "Cline", Method: NPM, Package: "cline", Command: "cline",
		Sites: []string{".cline.bot", "api.workos.com"}, Note: "Works with Cline's account or any model provider listed under Internet access.", Skills: ".cline/skills"},
	{ID: "grok", Name: "Grok CLI", Vendor: "community (Vibe Kit)", Method: NPM, Package: "@vibe-kit/grok-cli", Command: "grok",
		Sites: []string{"api.x.ai"}},
	{ID: "goose", Name: "Goose", Vendor: "Block", Method: Script, Command: "goose",
		Install: []string{
			"curl -fsSL https://github.com/block/goose/releases/download/stable/download_cli.sh | CONFIGURE=false GOOSE_BIN_DIR=/usr/local/bin bash",
		},
		Sites: []string{"models.dev"}, // model list
		Note:  "Installed with Goose's script at build time (newest version, not pinned). Works with any model provider listed under Internet access.", Skills: ".config/goose/skills"},
	{ID: "aider", Name: "Aider", Vendor: "open source", Method: PyPI, Package: "aider-chat", Command: "aider",
		Note: "Works with any model provider; the allowed providers are listed under Internet access."},
}

// Provider is a model API that provider-agnostic agents can use.
type Provider struct {
	ID, Name string
	Sites    []string
}

// Providers, in the order the generator shows them.
var Providers = []Provider{
	{"anthropic", "Anthropic (Claude)", []string{"api.anthropic.com"}},
	{"openai", "OpenAI", []string{"api.openai.com"}},
	{"google", "Google Gemini", []string{"generativelanguage.googleapis.com"}},
	{"openrouter", "OpenRouter", []string{"openrouter.ai"}},
	{"mistral", "Mistral", []string{"api.mistral.ai"}},
	{"groq", "Groq", []string{"api.groq.com"}},
	{"deepseek", "DeepSeek", []string{"api.deepseek.com"}},
	{"xai", "xAI (Grok)", []string{"api.x.ai"}},
	{"together", "Together AI", []string{"api.together.xyz"}},
}

// Lang is an extra language or toolchain installed in the box.
type Lang struct {
	ID, Name string
	Apt      []string // Ubuntu packages
	NPM      string   // npm package, if installed with npm
	Run      []string // Dockerfile RUN lines (root); {{V}} is replaced by the version
	Env      []string // Dockerfile ENV assignments
	Path     []string // extra PATH entries
	Sites    []string // sites it needs (package registries, update checks)
	Version  string   // source of the version: "go", or "" for none
	Note     string   // shown in the README
}

// Langs, in the order the generator shows them. Node.js and Python are always installed.
var Langs = []Lang{
	{ID: "bun", Name: "Bun", NPM: "bun"},
	{ID: "deno", Name: "Deno", NPM: "deno", Sites: []string{"jsr.io", "deno.land", "dl.deno.land"}},
	{ID: "go", Name: "Go", Version: "go",
		Run:   []string{`curl -fsSL "https://go.dev/dl/go{{V}}.linux-$(dpkg --print-architecture).tar.gz" | tar -C /usr/local -xz`},
		Env:   []string{"GOPATH=/home/pwuser/go"},
		Path:  []string{"/usr/local/go/bin", "/home/pwuser/go/bin"},
		Sites: []string{"proxy.golang.org", "sum.golang.org"}},
	{ID: "rust", Name: "Rust",
		Run: []string{
			"curl -fsSL https://sh.rustup.rs | RUSTUP_HOME=/opt/rustup CARGO_HOME=/opt/cargo sh -s -- -y --no-modify-path --profile minimal",
			"chmod -R a+rX /opt/rustup /opt/cargo",
		},
		Env:   []string{"RUSTUP_HOME=/opt/rustup", "CARGO_HOME=/home/pwuser/.cargo"},
		Path:  []string{"/home/pwuser/.cargo/bin", "/opt/cargo/bin"},
		Sites: []string{"crates.io", "index.crates.io", "static.crates.io", "static.rust-lang.org"}},
	{ID: "java", Name: "Java 21 + Maven", Apt: []string{"openjdk-21-jdk-headless", "maven"},
		Sites: []string{"repo.maven.apache.org", "repo1.maven.org", "services.gradle.org", "plugins.gradle.org", "downloads.gradle.org"}},
	{ID: "php", Name: "PHP + Composer", Apt: []string{"php-cli", "php-mbstring", "php-xml", "php-curl", "php-zip", "composer"},
		Sites: []string{"packagist.org", "repo.packagist.org", "api.github.com"}},
	{ID: "ruby", Name: "Ruby + Bundler", Apt: []string{"ruby-full"},
		Sites: []string{"rubygems.org", "index.rubygems.org"}},
	{ID: "dotnet", Name: ".NET 8 SDK", Apt: []string{"dotnet-sdk-8.0"},
		Env:   []string{"DOTNET_CLI_TELEMETRY_OPTOUT=1"},
		Sites: []string{"api.nuget.org", "globalcdn.nuget.org"}},
	{ID: "uv", Name: "uv (Python tools)",
		Run: []string{"curl -LsSf https://astral.sh/uv/install.sh | env UV_INSTALL_DIR=/usr/local/bin UV_NO_MODIFY_PATH=1 sh"}},
	{ID: "herdr", Name: "Herdr (agents in panes)",
		Run:   []string{"curl -fsSL https://herdr.dev/install.sh | HERDR_INSTALL_DIR=/usr/local/bin sh"},
		Sites: []string{"herdr.dev"}, // version and agent-detection checks
		Note: "Installed with Herdr's script at build time (newest version, not pinned). Each time the box starts, Herdr's agent skill " +
			"(the copy that matches the installed release) and Herdr's own integrations for the chosen agents are written into agent-home/. " +
			"Start it with `herdr` inside the box; agents running in its panes can then read, start and talk to agents in other panes, tabs and workspaces. " +
			"`herdr update` can't replace it inside the box: to update, rebuild with `docker compose build --no-cache devbox`, then `docker compose up -d`."},
}

// HerdrSetup returns the commands that put Herdr's agent skill and its built-in
// agent integrations into the box user's home for the chosen agents. They run at
// every start because the home is a folder of this computer, not part of the image.
func HerdrSetup(has func(id string) bool) []string {
	var out []string
	seen := map[string]bool{}
	for _, a := range Agents {
		if !has(a.ID) || a.Skills == "" || seen[a.Skills] {
			continue
		}
		seen[a.Skills] = true
		dir := "~/" + a.Skills + "/herdr"
		out = append(out, "mkdir -p "+dir+" && herdr --skill > "+dir+"/SKILL.md.new && mv "+dir+"/SKILL.md.new "+dir+"/SKILL.md")
	}
	for _, a := range Agents {
		if has(a.ID) && a.Herdr != "" {
			out = append(out, "mkdir -p ~/"+herdrConfigDir[a.Herdr]+" && herdr integration install "+a.Herdr)
		}
	}
	return out
}

// HerdrSocket is where Herdr's server listens. Its default is in the home, which is a
// folder shared from this computer, and Docker Desktop's shared folders can't
// always hold sockets; the container's own /tmp always can.
const HerdrSocket = "/tmp/herdr.sock"

// herdrConfigDir is the folder, relative to the home, that Herdr's integration for
// an agent writes into. Herdr expects it to exist already.
var herdrConfigDir = map[string]string{
	"claude": ".claude", "codex": ".codex", "copilot": ".copilot", "cursor": ".cursor",
	"opencode": ".config/opencode", "qwen": ".qwen", "kilo": ".config/kilo",
}

// ServicePort is one port a service listens on.
type ServicePort struct {
	Port  int
	Label string
	Host  int // default port on this computer when published; 0 means the same as Port
}

// PortName names one of a service's ports, e.g. "RabbitMQ web console". The
// label is left out when the service name already says it ("MySQL", "Adminer (database web UI)").
func (k Service) PortName(sp ServicePort) string {
	if strings.Contains(k.Name, sp.Label) {
		return k.Name
	}
	return k.Name + " " + sp.Label
}

// Service is a companion container on the box's internal network.
type Service struct {
	ID, Name, Group string
	Image           string
	Versions        []string // first is the default
	Ports           []ServicePort
	Env             map[string]string
	EnvFor          func(chosen []string) map[string]string // extra settings that depend on the other chosen services
	Command         []string
	Data            string // data path inside the container ("" = nothing to keep)
	DataFor         func(version string) string
	Connect         string // how the box connects, for the README
	Note            string
	NoPublish       bool // can't usefully be opened from this computer
}

// DataPath returns where the service keeps its data for a version.
func (s Service) DataPath(version string) string {
	if s.DataFor != nil {
		return s.DataFor(version)
	}
	return s.Data
}

// Services, grouped as the generator shows them. All images and tags were checked
// to exist on Docker Hub when this list was written.
var Services = []Service{
	{ID: "postgres", Name: "PostgreSQL", Group: "Databases", Image: "postgres", Versions: []string{"18", "17"},
		Ports: []ServicePort{{5432, "PostgreSQL", 0}},
		Env:   map[string]string{"POSTGRES_HOST_AUTH_METHOD": "trust", "POSTGRES_DB": "app"},
		DataFor: func(v string) string {
			if v == "17" {
				return "/var/lib/postgresql/data"
			}
			return "/var/lib/postgresql"
		},
		Connect: "postgres://postgres@postgres:5432/app (no password)"},
	{ID: "mysql", Name: "MySQL", Group: "Databases", Image: "mysql", Versions: []string{"8.4"},
		Ports: []ServicePort{{3306, "MySQL", 0}},
		Env:   map[string]string{"MYSQL_ROOT_PASSWORD": "{{DB_PASSWORD}}", "MYSQL_DATABASE": "app"},
		Data:  "/var/lib/mysql", Connect: "mysql://root:{{DB_PASSWORD}}@mysql:3306/app"},
	{ID: "mariadb", Name: "MariaDB", Group: "Databases", Image: "mariadb", Versions: []string{"11"},
		Ports: []ServicePort{{3306, "MariaDB", 0}},
		Env:   map[string]string{"MARIADB_ROOT_PASSWORD": "{{DB_PASSWORD}}", "MARIADB_DATABASE": "app"},
		Data:  "/var/lib/mysql", Connect: "mysql://root:{{DB_PASSWORD}}@mariadb:3306/app"},
	{ID: "mongodb", Name: "MongoDB", Group: "Databases", Image: "mongo", Versions: []string{"8.0"},
		Ports: []ServicePort{{27017, "MongoDB", 0}}, Data: "/data/db", Connect: "mongodb://mongodb:27017 (no authentication)"},
	{ID: "clickhouse", Name: "ClickHouse", Group: "Databases", Image: "clickhouse/clickhouse-server", Versions: []string{"25.8"},
		Ports: []ServicePort{{8123, "HTTP", 0}, {9000, "native", 0}},
		Env:   map[string]string{"CLICKHOUSE_SKIP_USER_SETUP": "1"},
		Data:  "/var/lib/clickhouse", Connect: "http://clickhouse:8123 (user default, no password)"},
	{ID: "neo4j", Name: "Neo4j", Group: "Databases", Image: "neo4j", Versions: []string{"5"},
		Ports: []ServicePort{{7474, "browser", 0}, {7687, "Bolt", 0}},
		Env:   map[string]string{"NEO4J_AUTH": "none"},
		Data:  "/data", Connect: "bolt://neo4j:7687 (no authentication)"},
	{ID: "redis", Name: "Redis", Group: "Cache and queues", Image: "redis", Versions: []string{"8"},
		Ports: []ServicePort{{6379, "Redis", 0}}, Command: []string{"redis-server", "--appendonly", "yes"},
		Data: "/data", Connect: "redis://redis:6379 (no password)"},
	{ID: "valkey", Name: "Valkey", Group: "Cache and queues", Image: "valkey/valkey", Versions: []string{"8"},
		Ports: []ServicePort{{6379, "Valkey", 0}}, Command: []string{"valkey-server", "--appendonly", "yes"},
		Data: "/data", Connect: "redis://valkey:6379 (no password)"},
	{ID: "memcached", Name: "Memcached", Group: "Cache and queues", Image: "memcached", Versions: []string{"1.6"},
		Ports: []ServicePort{{11211, "Memcached", 0}}, Connect: "memcached:11211"},
	{ID: "rabbitmq", Name: "RabbitMQ", Group: "Cache and queues", Image: "rabbitmq", Versions: []string{"4-management"},
		Ports: []ServicePort{{5672, "AMQP", 0}, {15672, "web console", 0}},
		Data:  "/var/lib/rabbitmq", Connect: "amqp://guest:guest@rabbitmq:5672 (console user guest, password guest)"},
	{ID: "kafka", Name: "Kafka (KRaft)", Group: "Cache and queues", Image: "apache/kafka", Versions: []string{"4.1.0"},
		Ports: []ServicePort{{9092, "Kafka", 0}},
		Env: map[string]string{
			"KAFKA_NODE_ID":                                  "1",
			"KAFKA_PROCESS_ROLES":                            "broker,controller",
			"KAFKA_LISTENERS":                                "PLAINTEXT://:9092,CONTROLLER://:9093",
			"KAFKA_ADVERTISED_LISTENERS":                     "PLAINTEXT://kafka:9092",
			"KAFKA_CONTROLLER_LISTENER_NAMES":                "CONTROLLER",
			"KAFKA_LISTENER_SECURITY_PROTOCOL_MAP":           "CONTROLLER:PLAINTEXT,PLAINTEXT:PLAINTEXT",
			"KAFKA_CONTROLLER_QUORUM_VOTERS":                 "1@kafka:9093",
			"KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR":         "1",
			"KAFKA_TRANSACTION_STATE_LOG_REPLICATION_FACTOR": "1",
			"KAFKA_TRANSACTION_STATE_LOG_MIN_ISR":            "1",
			"KAFKA_LOG_DIRS":                                 "/var/lib/kafka/data",
		},
		Data: "/var/lib/kafka/data", Connect: "kafka:9092", NoPublish: true,
		Note: "Advertises itself as kafka:9092, so clients must run inside the box."},
	{ID: "opensearch", Name: "OpenSearch", Group: "Search", Image: "opensearchproject/opensearch", Versions: []string{"3", "2"},
		Ports: []ServicePort{{9200, "REST API", 0}},
		Env: map[string]string{
			"discovery.type":              "single-node",
			"DISABLE_SECURITY_PLUGIN":     "true",
			"DISABLE_INSTALL_DEMO_CONFIG": "true",
			"OPENSEARCH_JAVA_OPTS":        "-Xms512m -Xmx512m",
		},
		Data: "/usr/share/opensearch/data", Connect: "http://opensearch:9200 (security off)"},
	{ID: "elasticsearch", Name: "Elasticsearch", Group: "Search", Image: "elasticsearch", Versions: []string{"9.1.0", "8.19.0"},
		Ports: []ServicePort{{9200, "REST API", 0}},
		Env: map[string]string{
			"discovery.type":         "single-node",
			"xpack.security.enabled": "false",
			"ES_JAVA_OPTS":           "-Xms512m -Xmx512m",
		},
		Data: "/usr/share/elasticsearch/data", Connect: "http://elasticsearch:9200 (security off)"},
	{ID: "meilisearch", Name: "Meilisearch", Group: "Search", Image: "getmeili/meilisearch", Versions: []string{"v1.20"},
		Ports: []ServicePort{{7700, "Meilisearch", 0}},
		Env:   map[string]string{"MEILI_ENV": "development", "MEILI_NO_ANALYTICS": "true"},
		Data:  "/meili_data", Connect: "http://meilisearch:7700 (no key)"},
	{ID: "seaweedfs", Name: "SeaweedFS (S3)", Group: "Storage", Image: "chrislusf/seaweedfs", Versions: []string{"latest"},
		Ports:   []ServicePort{{8333, "S3 API", 0}},
		Command: []string{"server", "-s3", "-dir=/data"},
		Data:    "/data", Connect: "http://seaweedfs:8333 (S3, no credentials)",
		Note: "S3-compatible storage. The MinIO image is no longer published, so SeaweedFS is used instead."},
	{ID: "mailpit", Name: "Mailpit (email inbox)", Group: "Dev tools", Image: "axllent/mailpit", Versions: []string{"latest"},
		Ports: []ServicePort{{8025, "web inbox", 0}, {1025, "SMTP", 0}}, Connect: "SMTP mailpit:1025, inbox http://mailpit:8025"},
	{ID: "adminer", Name: "Adminer (database web UI)", Group: "Dev tools", Image: "adminer", Versions: []string{"5"},
		Ports: []ServicePort{{8080, "web UI", 8088}}, Connect: "http://adminer:8080",
		Note: "Log in with a service name as the server, for example postgres. For MySQL and MariaDB the user is root, with the password shown for them."},
	{ID: "phpmyadmin", Name: "phpMyAdmin (MySQL web UI)", Group: "Dev tools", Image: "phpmyadmin", Versions: []string{"5"},
		Ports: []ServicePort{{80, "web UI", 8089}},
		Env:   map[string]string{"UPLOAD_LIMIT": "512M"},
		EnvFor: func(chosen []string) map[string]string {
			var hosts []string
			for _, id := range []string{"mysql", "mariadb"} {
				if slices.Contains(chosen, id) {
					hosts = append(hosts, id)
				}
			}
			switch len(hosts) {
			case 0: // no database in this setup: ask for the server on the login page
				return map[string]string{"PMA_ARBITRARY": "1"}
			case 1:
				return map[string]string{"PMA_HOST": hosts[0]}
			}
			return map[string]string{"PMA_HOSTS": strings.Join(hosts, ",")}
		},
		Connect: "http://phpmyadmin (log in as root with the database password)",
		Note:    "Manages the MySQL and MariaDB services of this setup: browse and edit data, run SQL, import and export. Choose \"open it on this computer\" to use it from your browser."},
	{ID: "pgadmin", Name: "pgAdmin", Group: "Dev tools", Image: "dpage/pgadmin4", Versions: []string{"9"},
		Ports: []ServicePort{{80, "web UI", 5050}},
		Env: map[string]string{
			"PGADMIN_DEFAULT_EMAIL":                   "dev@example.com",
			"PGADMIN_DEFAULT_PASSWORD":                "devbox",
			"PGADMIN_CONFIG_SERVER_MODE":              "False",
			"PGADMIN_CONFIG_MASTER_PASSWORD_REQUIRED": "False",
		},
		Data: "/var/lib/pgadmin", Connect: "http://pgadmin (desktop mode, no login)"},
}

// Port is a common dev-server port.
type Port struct {
	Port    int
	Label   string
	Default bool
}

// Ports for the box's own apps.
var Ports = []Port{
	{3000, "Next.js, React, Remix, Nuxt, Rails", true},
	{3001, "second app", false},
	{4173, "Vite preview", false},
	{4200, "Angular", false},
	{4321, "Astro", false},
	{5000, "Flask", false},
	{5173, "Vite, SvelteKit", true},
	{6006, "Storybook", false},
	{8000, "Django, FastAPI, Laravel", true},
	{8080, "Spring, Go, Vue CLI", true},
	{8081, "Expo, Metro", false},
	{8888, "Jupyter", false},
}

// GitHost is a Git service the box may push to and pull from.
type GitHost struct {
	ID, Name string
	Sites    []string
	Default  bool
}

// GitHosts offered.
var GitHosts = []GitHost{
	{"github", "GitHub", []string{"github.com", "api.github.com", "codeload.github.com", ".githubusercontent.com"}, true},
	{"gitlab", "GitLab", []string{"gitlab.com"}, true},
	{"bitbucket", "Bitbucket", []string{"bitbucket.org", "api.bitbucket.org"}, false},
}

// BaseSites are always allowed: the npm and Python package registries.
var BaseSites = []string{"registry.npmjs.org", "pypi.org", "files.pythonhosted.org"}

// Size is a resource preset for the box.
type Size struct {
	ID, Name     string
	CPUs, Memory string
	PIDs         int
}

// Sizes offered. "none" sets no limits.
var Sizes = []Size{
	{"small", "Small: 2 CPUs, 4 GB", "2", "4g", 512},
	{"medium", "Medium: 4 CPUs, 8 GB", "4", "8g", 1024},
	{"large", "Large: 8 CPUs, 16 GB", "8", "16g", 2048},
	{"none", "No limits", "", "", 0},
}

// Desktop is a light desktop environment, opened in a browser on this computer.
type Desktop struct {
	ID, Name, Hint string
	Apt            []string // Ubuntu packages
	Session        string   // command that starts the session
}

// Desktops offered. Only desktops that were built and opened in the box are listed:
// XFCE was, in December 2026 (about 1.5 GB of disk and 0.5 GB of memory). LXQt and
// MATE are candidates; add them here once each has been built and opened the same way.
var Desktops = []Desktop{
	{ID: "xfce", Name: "XFCE", Hint: "light and complete", Apt: []string{"xfce4", "xfce4-terminal"}, Session: "startxfce4"},
}

// DesktopBase is installed with every desktop: the screen server, the page that
// shows it in a browser, and what desktop sessions expect to find.
var DesktopBase = []string{"tigervnc-standalone-server", "tigervnc-tools", "novnc", "websockify", "dbus-x11", "xdg-utils"}

// DesktopBoxPort is where the box serves the desktop page.
const DesktopBoxPort = 6080

// DesktopApp is a graphical app for the desktop.
type DesktopApp struct {
	ID, Name, Vendor string
	Install          []string // Dockerfile RUN lines (root)
	Command          string   // starts the app from a terminal in the desktop
	Sites            []string // sites the app needs
	Note             string   // shown in the README
}

// DesktopApps offered. Each comes from its vendor's own Linux download and was
// installed in the box in December 2026 (all seven together add about 10 GB).
// Opening each one on the desktop has not been checked yet.
var DesktopApps = []DesktopApp{
	{ID: "claude-desktop", Name: "Claude", Vendor: "Anthropic", Command: "claude-desktop",
		Install: []string{
			"curl -fsSLo /usr/share/keyrings/claude-desktop.asc https://downloads.claude.ai/claude-desktop/key.asc" +
				` && echo "deb [arch=amd64,arm64 signed-by=/usr/share/keyrings/claude-desktop.asc] https://downloads.claude.ai/claude-desktop/apt/stable stable main" > /etc/apt/sources.list.d/claude-desktop.list` +
				aptInstall("claude-desktop"),
		},
		Sites: []string{".anthropic.com", ".claude.ai", ".claude.com", ".claude.app", ".claudeusercontent.com", ".claudemcpcontent.com", "downloads.claude.ai"}},
	// ChatGPT ignores ELECTRON_DISABLE_SANDBOX and exits with "No usable sandbox",
	// so its menu entry gets the flag too.
	{ID: "chatgpt", Name: "ChatGPT with Codex", Vendor: "OpenAI", Command: "chatgpt --no-sandbox",
		Install: []string{
			`curl -fL -o /tmp/app.deb "https://persistent.oaistatic.com/codex-app-prod/linux/deb/latest/chatgpt_$(dpkg --print-architecture).deb"` + debInstall,
			`sed -i 's|^\(Exec=[^ ]*\)|\1 --no-sandbox|' /usr/share/applications/chatgpt.desktop`,
		},
		Sites: []string{".openai.com", ".chatgpt.com", ".oaistatic.com", ".oaiusercontent.com"}},
	{ID: "opencode-desktop", Name: "OpenCode Desktop", Vendor: "SST", Command: "ai.opencode",
		Install: []string{
			`curl -fL -o /tmp/app.deb "https://github.com/anomalyco/opencode/releases/latest/download/opencode-desktop-linux-$(dpkg --print-architecture).deb"` + debInstall,
		},
		Sites: []string{".opencode.ai", "models.dev"},
		Note:  "Works with any model provider; the allowed providers are listed under Internet access."},
	{ID: "cursor-desktop", Name: "Cursor", Vendor: "Cursor", Command: "cursor",
		Install: []string{
			"curl -fsSLo /usr/share/keyrings/cursor.asc https://downloads.cursor.com/keys/anysphere.asc" +
				` && echo "deb [arch=amd64,arm64 signed-by=/usr/share/keyrings/cursor.asc] https://downloads.cursor.com/aptrepo stable main" > /etc/apt/sources.list.d/cursor.list` +
				aptInstall("cursor"),
		},
		Sites: []string{".cursor.com", ".cursor.sh", ".cursor-cdn.com", ".cursorapi.com"}},
	{ID: "vscode", Name: "Visual Studio Code", Vendor: "Microsoft", Command: "code",
		Install: []string{
			`echo "code code/add-microsoft-repo boolean false" | debconf-set-selections` +
				` && curl -fL -o /tmp/app.deb "https://code.visualstudio.com/sha/download?build=stable&os=linux-deb-` + archX64 + `"` + debInstall,
		},
		Sites: []string{"update.code.visualstudio.com", "code.visualstudio.com", "marketplace.visualstudio.com", ".gallery.vsassets.io",
			".gallerycdn.vsassets.io", ".vscode-cdn.net", "vscode.download.prss.microsoft.com", ".vscode-unpkg.net"},
		Note: "Extensions come from the Visual Studio Marketplace. An extension that talks to its own service needs that site added under Internet access."},
	{ID: "kiro", Name: "Kiro", Vendor: "AWS", Command: "kiro",
		Install: []string{
			`curl -fsSL -o /tmp/app.json "https://prod.download.desktop.kiro.dev/stable/metadata-linux-` + archX64 + `-deb-stable.json"` +
				` && curl -fL -o /tmp/app.deb "https://prod.download.desktop.kiro.dev/releases/stable/linux-` + archX64 + `/signed/` + kiroVersion +
				`/deb/kiro-ide-` + kiroVersion + `-stable-linux-` + archX64 + `.deb"` + debInstall,
		},
		Sites: []string{".kiro.dev", "cognito-identity.us-east-1.amazonaws.com", ".awswaf.com", "q.us-east-1.amazonaws.com", "q.eu-central-1.amazonaws.com",
			"open-vsx.org", "openvsx.eclipsecontent.org"}},
	{ID: "goose-desktop", Name: "Goose Desktop", Vendor: "Block", Command: "/usr/bin/goose",
		Install: []string{
			`curl -fsSL -o /tmp/app.json https://api.github.com/repos/aaif-goose/goose/releases/latest` +
				` && curl -fL -o /tmp/app.deb "https://github.com/aaif-goose/goose/releases/download/v` + gooseVersion + `/goose_` + gooseVersion + `_$(dpkg --print-architecture).deb"` + debInstall,
		},
		Sites: []string{"models.dev"},
		Note:  "Works with any model provider listed under Internet access. The full path starts the app even when the Goose agent, which is also called goose, is installed."},
}

// Install lines may use $(command) but never a shell variable: Compose reads
// $NAME and ${NAME} in its file as its own variables. These pieces stand in for them.
const (
	archX64      = `$(dpkg --print-architecture | sed s/amd64/x64/)`
	kiroVersion  = `$(sed -n 's/.*"currentRelease":"\([^"]*\)".*/\1/p' /tmp/app.json)`
	gooseVersion = `$(sed -n 's/.*"tag_name": *"v\([^"]*\)".*/\1/p' /tmp/app.json)`
)

// debInstall installs the package downloaded to /tmp/app.deb and removes the download.
const debInstall = " && apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends /tmp/app.deb" +
	" && rm -f /tmp/app.deb /tmp/app.json && rm -rf /var/lib/apt/lists/*"

// aptInstall installs a package from a repository added on the same line.
func aptInstall(pkg string) string {
	return " && apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends " + pkg +
		" && rm -rf /var/lib/apt/lists/*"
}

// Lookups.

func DesktopByID(id string) (Desktop, bool) {
	for _, d := range Desktops {
		if d.ID == id {
			return d, true
		}
	}
	return Desktop{}, false
}

func DesktopAppByID(id string) (DesktopApp, bool) {
	for _, a := range DesktopApps {
		if a.ID == id {
			return a, true
		}
	}
	return DesktopApp{}, false
}

func AgentByID(id string) (Agent, bool) {
	for _, a := range Agents {
		if a.ID == id {
			return a, true
		}
	}
	return Agent{}, false
}

func ProviderByID(id string) (Provider, bool) {
	for _, p := range Providers {
		if p.ID == id {
			return p, true
		}
	}
	return Provider{}, false
}

func LangByID(id string) (Lang, bool) {
	for _, l := range Langs {
		if l.ID == id {
			return l, true
		}
	}
	return Lang{}, false
}

func ServiceByID(id string) (Service, bool) {
	for _, s := range Services {
		if s.ID == id {
			return s, true
		}
	}
	return Service{}, false
}

func GitHostByID(id string) (GitHost, bool) {
	for _, g := range GitHosts {
		if g.ID == id {
			return g, true
		}
	}
	return GitHost{}, false
}

func SizeByID(id string) (Size, bool) {
	for _, s := range Sizes {
		if s.ID == id {
			return s, true
		}
	}
	return Size{}, false
}

// PortLabel returns the preset label for a port, if any.
func PortLabel(p int) string {
	for _, x := range Ports {
		if x.Port == p {
			return x.Label
		}
	}
	return ""
}
