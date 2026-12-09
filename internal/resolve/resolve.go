// Package resolve looks up the newest versions so a setup can be pinned. It only
// reads public version endpoints. Without network access it falls back to the
// versions below, which were current when this release was made.
package resolve

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"aimoat/internal/catalog"
	"aimoat/internal/model"
)

// Fallback versions, used offline or when a lookup fails.
var Fallback = map[string]string{
	"playwright": "1.65.2",
	"claude":     "2.1.337",
	"codex":      "0.175.0",
	"gemini":     "0.73.0",
	"copilot":    "1.0.124",
	"opencode":   "1.19.6",
	"qwen":       "0.29.7",
	"crush":      "0.105.0",
	"auggie":     "1.2.3",
	"kilo":       "7.8.40",
	"cline":      "3.0.76",
	"grok":       "0.0.34",
	"aider":      "0.86.2",
	"go":         "1.27.5",
}

var client = &http.Client{Timeout: 15 * time.Second}

func getJSON(u string, v any) error {
	resp, err := client.Get(u)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", u, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

// NPM returns the latest version of an npm package.
func NPM(pkg string) (string, error) {
	var v struct{ Version string }
	err := getJSON("https://registry.npmjs.org/"+url.PathEscape(pkg)+"/latest", &v)
	return v.Version, err
}

// PyPI returns the latest version of a PyPI package.
func PyPI(pkg string) (string, error) {
	var v struct {
		Info struct{ Version string }
	}
	err := getJSON("https://pypi.org/pypi/"+url.PathEscape(pkg)+"/json", &v)
	return v.Info.Version, err
}

// Go returns the current Go release, e.g. 1.27.5.
func Go() (string, error) {
	resp, err := client.Get("https://go.dev/VERSION?m=text")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	line, _ := bufio.NewReader(resp.Body).ReadString('\n')
	v := strings.TrimPrefix(strings.TrimSpace(line), "go")
	if v == "" {
		return "", fmt.Errorf("go.dev: empty version")
	}
	return v, nil
}

var pwTag = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)-noble$`)

// Playwright returns the newest published Playwright image version, e.g. 1.65.2.
func Playwright() (string, error) {
	var v struct{ Tags []string }
	if err := getJSON("https://mcr.microsoft.com/v2/playwright/tags/list", &v); err != nil {
		return "", err
	}
	best, bestKey := "", [3]int{}
	for _, t := range v.Tags {
		m := pwTag.FindStringSubmatch(t)
		if m == nil {
			continue
		}
		var k [3]int
		for i := range 3 {
			k[i], _ = strconv.Atoi(m[i+1])
		}
		if best == "" || k[0] > bestKey[0] || (k[0] == bestKey[0] && (k[1] > bestKey[1] || (k[1] == bestKey[1] && k[2] > bestKey[2]))) {
			best, bestKey = fmt.Sprintf("%d.%d.%d", k[0], k[1], k[2]), k
		}
	}
	if best == "" {
		return "", fmt.Errorf("no Playwright image tags found")
	}
	return best, nil
}

// Pin fills in versions for everything chosen. Versions already pinned (from an
// earlier run) are kept unless refresh is set. It returns the names of lookups that
// failed and fell back.
func Pin(c *model.Config, offline, refresh bool) []string {
	var failed []string
	if c.Versions == nil {
		c.Versions = map[string]string{}
	}
	pick := func(key, label string, lookup func() (string, error)) string {
		if !refresh {
			if v := c.Versions[key]; v != "" {
				return v
			}
		}
		if !offline {
			if v, err := lookup(); err == nil && v != "" {
				return v
			}
			failed = append(failed, label)
		}
		if v, ok := Fallback[key]; ok {
			return v
		}
		return "latest"
	}
	if refresh || c.Playwright == "" {
		c.Playwright = Fallback["playwright"]
		if !offline {
			if v, err := Playwright(); err == nil {
				c.Playwright = v
			} else {
				failed = append(failed, "Playwright image")
			}
		}
	}
	keep := map[string]bool{}
	for _, a := range catalog.Agents {
		if !c.HasAgent(a.ID) || a.Method == catalog.Script {
			continue
		}
		keep[a.ID] = true
		pkg := a.Package
		lookup := func() (string, error) { return NPM(pkg) }
		if a.Method == catalog.PyPI {
			lookup = func() (string, error) { return PyPI(pkg) }
		}
		c.Versions[a.ID] = pick(a.ID, a.Name, lookup)
	}
	for _, l := range catalog.Langs {
		if !c.HasLang(l.ID) {
			continue
		}
		switch {
		case l.Version == "go":
			keep[l.ID] = true
			c.Versions[l.ID] = pick(l.ID, l.Name, Go)
		case l.NPM != "":
			keep[l.ID] = true
			pkg := l.NPM
			c.Versions[l.ID] = pick(l.ID, l.Name, func() (string, error) { return NPM(pkg) })
		}
	}
	for k := range c.Versions {
		if !keep[k] {
			delete(c.Versions, k)
		}
	}
	return failed
}
