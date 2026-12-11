package catalog

import (
	"strings"
	"testing"
)

func TestPortNameDoesNotRepeat(t *testing.T) {
	for _, k := range Services {
		for _, sp := range k.Ports {
			n := k.PortName(sp)
			if !strings.HasPrefix(n, k.Name) || strings.Count(n, sp.Label) != 1 {
				t.Errorf("%s port %d: %q", k.ID, sp.Port, n)
			}
		}
	}
}
