package model

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

// PasswordPlaceholder stands for the database password in catalog texts.
const PasswordPlaceholder = "{{DB_PASSWORD}}"

var passwordRE = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Short, common words: easy to read, say and type.
var (
	passAdjectives = []string{
		"brave", "calm", "clever", "cosmic", "crisp", "eager", "fancy", "gentle", "glad", "golden",
		"happy", "jolly", "kind", "lively", "lucky", "merry", "mighty", "noble", "proud", "quick",
		"quiet", "rapid", "royal", "shiny", "silver", "smart", "snowy", "solid", "sunny", "swift",
		"tidy", "vivid", "warm", "wise", "witty", "young",
	}
	passNouns = []string{
		"apple", "badger", "beach", "bridge", "candle", "castle", "cedar", "cloud", "comet", "coral",
		"dolphin", "eagle", "falcon", "forest", "garden", "harbor", "island", "lemon", "maple", "meadow",
		"mountain", "ocean", "orchid", "otter", "panda", "pebble", "planet", "rabbit", "river", "rocket",
		"salmon", "tiger", "tulip", "valley", "walnut", "willow",
	}
)

func pick(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		panic(err) // the system's random source is broken
	}
	return int(v.Int64())
}

// NewPassword returns a random password that is easy to remember, like
// "brave-otter-42". It is for local development databases only.
func NewPassword() string {
	return fmt.Sprintf("%s-%s-%d", passAdjectives[pick(len(passAdjectives))], passNouns[pick(len(passNouns))], 10+pick(90))
}

// NeedsDBPassword reports whether a chosen service has a root password.
func (c Config) NeedsDBPassword() bool {
	for _, s := range c.Services {
		if s.ID == "mysql" || s.ID == "mariadb" {
			return true
		}
	}
	return false
}

// EnsureDBPassword gives the setup a database password if it needs one and has
// none. An existing password is always kept: the database stores it in its data
// the first time it starts, so a new one would no longer match.
func (c *Config) EnsureDBPassword() {
	if c.DBPassword == "" && c.NeedsDBPassword() {
		c.DBPassword = NewPassword()
	}
}

// Expand fills the setup's own values into a catalog text.
func (c Config) Expand(s string) string {
	pw := c.DBPassword
	if pw == "" {
		pw = "<password>"
	}
	return strings.ReplaceAll(s, PasswordPlaceholder, pw)
}
