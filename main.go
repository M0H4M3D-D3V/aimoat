// AIMoat generates a Docker Compose setup for an isolated AI coding box:
// compose.yaml, a README.md describing it, and (if you agree) the three working
// folders. It never runs Docker and never writes outside the chosen folder.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"golang.org/x/term"

	"aimoat/internal/detect"
	"aimoat/internal/model"
	"aimoat/internal/readme"
	"aimoat/internal/render"
	"aimoat/internal/resolve"
	"aimoat/internal/ui"
	"aimoat/internal/wizard"
	"aimoat/internal/writer"
)

var version = "dev"

type options struct {
	out                         string
	yes, plain, offline, update bool
	dryRun, showVersion, force  bool
}

func main() {
	var o options
	flag.StringVar(&o.out, "out", ".", "folder for the setup (default: current folder)")
	flag.BoolVar(&o.yes, "yes", false, "no questions: use earlier answers in the folder, or the defaults")
	flag.BoolVar(&o.plain, "plain", false, "plain numbered questions (screen readers, simple terminals)")
	flag.BoolVar(&o.offline, "offline", false, "don't look up versions online; use built-in ones")
	flag.BoolVar(&o.update, "update", false, "look up the newest versions even for agents already pinned")
	flag.BoolVar(&o.dryRun, "dry-run", false, "show what would be written, but write nothing")
	flag.BoolVar(&o.force, "force", false, "with --yes: replace a compose.yaml that wasn't made by AIMoat")
	flag.BoolVar(&o.showVersion, "version", false, "print the version")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "AIMoat %s: generates an isolated Docker box for AI coding agents.\n\nUsage: AIMoat [flags]\n\n", version)
		flag.PrintDefaults()
	}
	flag.Parse()
	if o.showVersion {
		fmt.Println("aimoat", version)
		return
	}
	if err := run(o, os.Stdout); err != nil {
		if errors.Is(err, wizard.ErrAborted) {
			fmt.Fprintln(os.Stderr, "\n"+err.Error())
			os.Exit(130)
		}
		fmt.Fprintln(os.Stderr, "\nerror:", err)
		os.Exit(1)
	}
}

var answersRE = regexp.MustCompile(`(?m)^  answers: '(.*)'\s*$`)

// previous reads the answers stored in an existing compose.yaml.
func previous(path string) (model.Config, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return model.Config{}, false
	}
	m := answersRE.FindSubmatch(b)
	if m == nil {
		return model.Config{}, false
	}
	c, err := model.FromJSON(strings.ReplaceAll(string(m[1]), "''", "'"))
	return c, err == nil
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func run(o options, out io.Writer) error {
	f := detect.Detect()
	interactive := !o.yes
	if o.plain {
		wizard.Input = wizard.NewLineReader(os.Stdin, func() {
			fmt.Fprintln(os.Stderr, "\ninput ended before all questions were answered: nothing was written")
			os.Exit(130)
		})
	} else if interactive && !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("no terminal to ask questions in: run it in a terminal, or add --yes for the defaults")
	}

	dir, err := filepath.Abs(o.out)
	if err != nil {
		return err
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return fmt.Errorf("folder not found: %s", o.out)
	}
	if w, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil && w > 0 {
		ui.Width = w
	}
	ui.Header(out, version, f.Label())

	start := model.Defaults(f.System)
	keptPassword := ""
	composePath := filepath.Join(dir, "compose.yaml")
	if prev, ok := previous(composePath); ok {
		// The databases here already store this password in their data, so it is
		// kept even when the other answers are not.
		start.DBPassword = prev.DBPassword
		keptPassword = prev.DBPassword
		use := true
		if interactive {
			if use, err = wizard.Confirm("Found an earlier AIMoat setup here", "Start from its answers? You can change any of them.", true, o.plain); err != nil {
				return err
			}
		}
		if use {
			start = prev
		}
	} else if exists(composePath) {
		if !interactive && !o.force {
			return errors.New("compose.yaml here wasn't made by AIMoat; add --force to replace it (a .bak copy is kept)")
		}
		ui.Warn(out, "compose.yaml here wasn't made by AIMoat. It will be replaced only if you confirm, and a .bak copy is kept.")
	}

	folders := wizard.FolderStatus{
		Projects:  exists(filepath.Join(dir, "projects")),
		AgentHome: exists(filepath.Join(dir, "agent-home")),
		Logs:      exists(filepath.Join(dir, "logs")),
	}
	// Made before the questions, so the screens can show it. Different in every
	// new setup; dropped again below if no database is chosen (an earlier one is kept,
	// because the data of a removed database may still be there).
	if start.DBPassword == "" {
		start.DBPassword = model.NewPassword()
	}
	cfg, createFolders := start, true
	if interactive {
		res, err := wizard.Run(start, folders, o.plain)
		if err != nil {
			return err
		}
		cfg, createFolders = res.Config, res.CreateFolders
	}

	if !cfg.NeedsDBPassword() {
		cfg.DBPassword = keptPassword
	}
	cfg.EnsureDesktopPassword()

	// On Linux and WSL the box user must have your user ID to write to your folders.
	cfg.UID, cfg.GID = 0, 0
	if (cfg.System == model.Linux || cfg.System == model.WindowsWSL) && f.UID > 0 && f.UID != 1000 &&
		(f.System == model.Linux || f.System == model.WindowsWSL) {
		cfg.UID, cfg.GID = f.UID, f.GID
	}

	var notes []string
	if cfg, notes, err = wizard.ResolvePortClashes(cfg, interactive, o.plain); err != nil {
		return err
	}
	for _, n := range notes {
		ui.Warn(out, n)
	}

	fmt.Fprintln(out, "\n Looking up the newest versions"+map[bool]string{true: " (skipped: --offline)", false: "..."}[o.offline])
	for _, name := range resolve.Pin(&cfg, o.offline, o.update) {
		ui.Warn(out, name+": lookup failed; using a built-in version")
	}
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("some answers need fixing:\n%w", err)
	}

	readmeName := "README.md"
	if b, err := os.ReadFile(filepath.Join(dir, readmeName)); err == nil && !strings.Contains(string(b), readme.Marker) {
		readmeName = "AIMOAT.md"
		ui.Warn(out, "README.md here is yours, so the setup guide goes in AIMOAT.md.")
	}
	files, err := render.Files(cfg, readmeName)
	if err != nil {
		return err
	}
	plan, err := writer.Plan(dir, files)
	if err != nil {
		return err
	}
	var newFolders []string
	if createFolders {
		if !folders.Projects {
			newFolders = append(newFolders, "projects")
		}
		if !folders.AgentHome {
			newFolders = append(newFolders, "agent-home")
		}
		if !folders.Logs {
			newFolders = append(newFolders, "logs")
		}
	}

	ui.Summary(out, cfg, dir)
	ui.Plan(out, plan, newFolders)
	if o.dryRun {
		fmt.Fprintln(out, "\n Dry run: nothing was written.")
		return nil
	}
	if interactive {
		okWrite, err := wizard.Confirm("Write these?", "Nothing is written until you choose Yes.", true, o.plain)
		if err != nil {
			return err
		}
		if !okWrite {
			return wizard.ErrAborted
		}
	}
	backups, err := writer.Apply(plan, time.Now())
	if err != nil {
		return fmt.Errorf("writing files: %w", err)
	}
	for _, nf := range newFolders {
		mode := os.FileMode(0o755)
		if nf == "agent-home" || nf == "logs" {
			mode = 0o700 // sign-ins and conversations; the sites the box contacted
		}
		if err := os.Mkdir(filepath.Join(dir, nf), mode); err != nil && !os.IsExist(err) {
			return fmt.Errorf("creating %s: %w", nf, err)
		}
	}
	fmt.Fprintln(out)
	ui.OK(out, "Written to "+dir)
	for _, b := range backups {
		ui.OK(out, "Kept the old copy as "+filepath.Base(b))
	}
	ui.Next(out, cfg, readmeName, exists(filepath.Join(dir, "projects")) && exists(filepath.Join(dir, "agent-home")) && exists(filepath.Join(dir, "logs")))
	return nil
}
