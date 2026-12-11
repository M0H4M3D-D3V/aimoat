<div align="center">

# 🏰 AIMoat

### One command. A ready-to-run, isolated Docker setup for your AI coding agents.

Pick your agents, languages, services and ports in a short setup screen.
Get a complete Docker Compose setup, ready to run, with your computer kept safely out of reach.

[![Release](https://img.shields.io/github/v/release/M0H4M3D-D3V/aimoat?label=release)](https://github.com/M0H4M3D-D3V/aimoat/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
![Windows](https://img.shields.io/badge/Windows-0078D6?logo=windows&logoColor=white)
![macOS](https://img.shields.io/badge/macOS-000000?logo=apple&logoColor=white)
![Linux](https://img.shields.io/badge/Linux-FCC624?logo=linux&logoColor=black)
![Docker](https://img.shields.io/badge/Docker-2496ED?logo=docker&logoColor=white)

</div>

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/M0H4M3D-D3V/aimoat/main/run.ps1 | iex
```

**Linux, macOS, WSL**

```sh
curl -fsSL https://raw.githubusercontent.com/M0H4M3D-D3V/aimoat/main/run.sh | sh
```

### You get the configuration, then you run it

AIMoat doesn't run anything for you. It only **creates the setup files**. After that, you run them with Docker yourself, as with any normal Docker project: no AIMoat needed.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/steps-dark.svg">
    <img src="docs/steps-light.svg" width="924" alt="Four steps: run one command, answer a few questions, get compose.yaml and a README for your setup, then you run docker compose up">
  </picture>
</p>

| AIMoat does | You do |
|---|---|
| Asks what you need: agents, languages, services, ports, internet, desktop | Read the generated setup (it's plain Docker Compose) |
| Writes `compose.yaml` and a `README.md` for your setup | Start it with `docker compose up -d --build` |
| Creates the `projects/`, `agent-home/` and `logs/` folders, if you agree | Work inside the box, and change or rerun the setup anytime |

---

## Contents

1. [Quick start](#quick-start)
2. [Why use it](#why-use-it)
3. [How it works](#how-it-works)
4. [What you can choose](#what-you-can-choose)
5. [What it creates](#what-it-creates)
6. [Everyday commands](#everyday-commands)
7. [Git inside the box](#git-inside-the-box)
8. [Options](#options)
9. [Limits](#limits)
10. [Project structure](#project-structure)
11. [Building a release](#building-a-release)
12. [License](#license)

---

## Quick start

**You need:** [Docker](https://docs.docker.com/get-docker/), meaning Docker Desktop on Windows and macOS, or Docker Engine on Linux.

**1. Open a terminal in an empty folder and run the command for your system:**

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/M0H4M3D-D3V/aimoat/main/run.ps1 | iex
```

Linux, macOS, WSL:

```sh
curl -fsSL https://raw.githubusercontent.com/M0H4M3D-D3V/aimoat/main/run.sh | sh
```

**2. Answer the questions.** Use the arrow keys to move, Space to select, and Enter to continue.

**3. Build and start the box** (the first time takes a few minutes):

```sh
docker compose up -d --build
```

**4. Go inside the box:**

```sh
docker compose exec devbox bash
```

That's it. You're inside the box: run `claude`, `codex`, or any agent you chose.

> **Nothing is installed on your computer.** The command downloads the program to a temporary folder, checks it, runs it, and deletes it. The only things left are the files it creates in your current folder.

---

## Why use it

AI agents run commands, install packages, and read web pages. Any of these can contain instructions that trick an agent, or code that runs on install. On your own computer, that code runs **as you**, so it can read your SSH keys and files.

In the box, it can't:

| Risk | Protection |
|---|---|
| Reading your SSH keys or personal files | The box only sees two folders: `projects/` and `agent-home/` |
| Running code on your computer | Everything runs inside the box, as a normal user without admin rights |
| Reaching your computer or home network | The gateway refuses `host.docker.internal` and private network addresses, in both internet modes |
| Sending your data anywhere | Internet access goes through an allowlist (unless you choose to allow any website) |
| Not knowing what happened | Every connection in or out is recorded, live and in `logs/`, where the box can't touch it |
| Others opening your dev servers | Ports open on `localhost` only, never on your network |

---

## How it works

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/how-it-works-dark.svg">
    <img src="docs/how-it-works-light.svg" width="940" alt="The devbox sees only projects/ and agent-home/, reaches services directly, and reaches the internet only through the gateway, which allows listed sites and blocks everything else. Your browser opens dev servers through the gateway on localhost.">
  </picture>
</p>

| Part | What it is |
|---|---|
| **devbox** | Your working box: Node.js, Python, Playwright with browsers, your languages and agents. It runs as a normal user, with no direct route to the internet. |
| **gateway** | The box's only door. It lets the box reach only allowed sites (or any website, if you choose that), makes your dev servers available at `localhost`, and records every connection. |
| **services** | Databases and other tools you choose. Each runs in its own container, reachable from the box by name, with no internet. |

---

## What you can choose

The setup has 9 short screens, then a review. Nothing is written until you confirm.

```text
 1 Where     →  2 Folders  →  3 Agents    →  4 Languages  →  5 Services
 6 Ports     →  7 Internet →  8 Desktop   →  9 Resources  →  Review
```

### Agents

| Agent | Command | | Agent | Command |
|---|---|---|---|---|
| Claude Code | `claude` | | Amp | `amp` |
| Codex CLI | `codex` | | Crush | `crush` |
| Gemini CLI | `gemini` | | Auggie | `auggie` |
| GitHub Copilot CLI | `copilot` | | Kilo Code CLI | `kilo` |
| Cursor CLI | `cursor-agent` | | Cline CLI | `cline` |
| OpenCode | `opencode` | | Grok CLI | `grok` |
| Qwen Code | `qwen` | | Goose | `goose` |
| | | | Aider | `aider` |

Agents that work with any AI provider also let you pick providers: Anthropic, OpenAI, Google, OpenRouter, Mistral, Groq, DeepSeek, xAI and Together AI.

### Languages and tools

Node.js, Python and Playwright are **always included**. You can add:
Bun · Deno · Go · Rust · Java + Maven · PHP + Composer · Ruby · .NET · uv · Herdr

**Herdr** runs your agents in panes, tabs and workspaces. With it, AIMoat also adds Herdr's agent skill and Herdr's integrations for the agents you chose, so an agent in one pane can read, start and talk to agents in other panes.

### Services

| Type | Services |
|---|---|
| Databases | PostgreSQL · MySQL · MariaDB · MongoDB · ClickHouse · Neo4j |
| Cache & queues | Redis · Valkey · Memcached · RabbitMQ · Kafka |
| Search | OpenSearch · Elasticsearch · Meilisearch |
| Storage | SeaweedFS (S3-compatible) |
| Dev tools | Mailpit (test email) · Adminer · phpMyAdmin · pgAdmin |

MySQL and MariaDB get a root password that is **easy to remember and different for every setup** (for example `brave-otter-42`). It is shown in the setup's README and stays the same when you run AIMoat again. With **phpMyAdmin** you manage those databases from your browser: choose "open it on this computer" and go to `http://localhost:8089`.

### Ports

Ready-made choices for common tools (Next.js, Vite, Angular, Django, FastAPI, Storybook, Jupyter and more), plus any port you type. Ports already in use are detected, and a free one is suggested.

### Internet

| Choice | What the box can reach |
|---|---|
| **Only allowed sites** (recommended) | The sites your agents, languages and Git hosts need, plus any you add. Everything else is refused. |
| **Any website** | Every site, on the web and SSH ports. Nothing stops data from being sent out; it is only recorded. |

Either way, the box has no direct route out: everything goes through the gateway and is recorded.

### Desktop (optional)

By default the box is terminal-only. If an app needs a window, choose a light desktop and open it **in your browser**:

| Desktop | |
|---|---|
| None (recommended) | Terminal only, as before |
| XFCE | Light and complete: about 1.5 GB of disk and 0.5 GB of memory |

The desktop runs inside the box, so the apps you start there are as isolated as the agents. It opens on `localhost` only, with a password made for your setup; the setup's README shows both.

With a desktop you can also pick apps to install in it:

| App | Vendor | | App | Vendor |
|---|---|---|---|---|
| Claude | Anthropic | | Visual Studio Code | Microsoft |
| ChatGPT with Codex | OpenAI | | Kiro | AWS |
| OpenCode Desktop | SST | | Goose Desktop | Block |
| Cursor | Cursor | | | |

Each app comes from its vendor's own Linux download, and adds the sites it needs to the allowlist. A web browser is included in the desktop, so the apps can sign in.

---

## What it creates

```text
your-folder/
├── compose.yaml    ← the whole setup
├── README.md       ← a guide to YOUR setup, with every command
├── projects/       ← your code
├── agent-home/     ← agents' settings, sign-ins and history (keep private)
└── logs/           ← traffic records, one file per day (the box can't see it)
```

- **The setup's `README.md`** lists exactly what you chose, how to connect to each service, and the commands for your system.
- **Run the tool again** in the same folder to change anything: it starts from your previous answers.

---

## Everyday commands

Run these in the folder that holds `compose.yaml`.

Start the box:

```sh
docker compose up -d
```

Go inside the box:

```sh
docker compose exec devbox bash
```

Stop the box:

```sh
docker compose stop
```

Watch the traffic live, in and out:

```sh
docker compose logs -f gateway
```

The same records are stored in `logs/`, one file per day, kept for 30 days:

```text
2026-12-11 09:14:02 OUT TCP_TUNNEL/200 CONNECT registry.npmjs.org:443 48211
2026-12-11 09:14:09 OUT TCP_DENIED/403 CONNECT example.com:443 3871
2026-12-11 09:15:40 IN  localhost:3000 -> devbox:3000
```

`OUT` is a request from the box to the internet; `IN` is this computer opening one of the box's ports. For HTTPS sites the record shows the site, not the content.

Apply changes after editing `compose.yaml`:

```sh
docker compose up -d --build
```

Your code, settings and sign-ins live in the two folders, so they are kept when you stop, restart or rebuild.

---

## Git inside the box

Do all Git work inside the box, using a **deploy key** created there. Your own SSH keys never enter the box.

**1. Inside the box, create a key:**

```sh
ssh-keygen -t ed25519 -f ~/.ssh/my-app -N ""
```

**2. Show the public key**, then add it to your repository as a deploy key with write access:

```sh
cat ~/.ssh/my-app.pub
```

**3. Protect your `main` branch** on GitHub or GitLab, so the box can push branches but not change `main`.

The setup's own `README.md` has the full step-by-step guide.

> ⚠️ Don't run Git on your computer inside `projects/`. Those folders are writable by the box.

---

## Options

| Option | What it does |
|---|---|
| `--dry-run` | Show what would be written, without writing anything |
| `--yes` | No questions: use the previous answers, or the defaults |
| `--offline` | Don't look up the newest versions online |
| `--update` | Look up the newest versions again |
| `--plain` | Simple numbered questions (for screen readers) |
| `--out DIR` | Create the setup in another folder |

To pass an option with the one-line command (here `--dry-run`):

Windows (PowerShell):

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/M0H4M3D-D3V/aimoat/main/run.ps1))) --dry-run
```

Linux, macOS, WSL:

```sh
curl -fsSL https://raw.githubusercontent.com/M0H4M3D-D3V/aimoat/main/run.sh | sh -s -- --dry-run
```

---

## Limits

- **Allowed sites can still receive data.** Keep the allowlist short. With "any website", every site can.
- **Only web and SSH connections leave the box.** Other kinds, such as a database on a remote server, are refused in both internet modes.
- **Private network addresses are refused.** A Git server on your company network or VPN can't be reached from the box.
- **The traffic records show sites, not content.** HTTPS hides what was sent.
- **Everything in the box can read everything else in the box,** including the agents' sign-ins. Don't put production secrets there.
- **Review the agents' work before merging.** You are the last check.
- **A container is not a virtual machine.** For untrusted code, run Docker inside a VM.
- **The AI provider sees the code your agents work on.** That is how the agents work.

---

## Project structure

```text
aimoat/
├── run.sh / run.ps1      one-line launchers: download, verify and run
├── main.go               the program's main flow
└── internal/
    ├── wizard/           the setup screens
    ├── catalog/          all agents, languages, services and ports
    ├── model/            your answers and the checks on them
    ├── render/           writes compose.yaml
    ├── readme/           writes the setup's README.md
    ├── resolve/          looks up the newest versions
    ├── writer/           writes files safely (keeps .bak copies)
    ├── detect/           reads your system and free ports
    └── ui/               the review and summary screens
```

---

## Building a release

The one-line commands download the program from the **latest GitHub release**.

**1. Build all six versions** (Windows, macOS and Linux, each for x86 and ARM). In PowerShell, from this folder:

```powershell
$env:CGO_ENABLED = '0'
foreach ($t in 'linux/amd64','linux/arm64','darwin/amd64','darwin/arm64','windows/amd64','windows/arm64') {
    $os, $arch = $t.Split('/')
    $out = "dist/aimoat_${os}_${arch}"; if ($os -eq 'windows') { $out += '.exe' }
    $env:GOOS = $os; $env:GOARCH = $arch
    go build -trimpath -ldflags "-s -w -X main.version=v0.5.1" -o $out .
}
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
Get-ChildItem dist -Filter 'aimoat_*' | ForEach-Object {
    "{0}  {1}" -f (Get-FileHash $_.FullName -Algorithm SHA256).Hash.ToLower(), $_.Name
} | Set-Content -Encoding ascii dist/SHA256SUMS
```

**2. Publish it:** on GitHub, go to **Releases** and choose **Draft a new release**. Create a tag (for example `v0.5.1`), then upload the 6 files and `SHA256SUMS` from `dist/`.

The one-line commands now work for everyone. For a new version, change the version in step 1, then repeat both steps.

---

## License

[MIT](LICENSE)
