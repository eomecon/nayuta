package agents

import (
	"os"
	"testing"
)

func TestPresetsWellFormed(t *testing.T) {
	ps := Presets()
	if len(ps) != 3 {
		t.Fatalf("want 3 presets, got %d", len(ps))
	}
	seen := map[string]bool{}
	for _, p := range ps {
		if p.Name == "" || len(p.Probe) == 0 || p.Install == "" {
			t.Fatalf("preset %q incomplete: %+v", p.Name, p)
		}
		if seen[p.Name] {
			t.Fatalf("duplicate preset %q", p.Name)
		}
		seen[p.Name] = true
		if _, ok := ByName(p.Name); !ok {
			t.Fatalf("ByName(%q) not found", p.Name)
		}
	}
}

// TestProbeSmoke probes the real machine; opt in with NAYUTA_PROBE_SMOKE=1.
func TestProbeSmoke(t *testing.T) {
	if os.Getenv("NAYUTA_PROBE_SMOKE") == "" {
		t.Skip("set NAYUTA_PROBE_SMOKE=1 to probe this machine")
	}
	ProbeAll(Presets(), func(r Result) {
		t.Logf("%-8s status=%-9s version=%-12s path=%s raw=%q",
			r.Name, r.Status, r.Version, r.Path, truncate(r.Raw, 60))
	})
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
