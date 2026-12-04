// Package agents holds the M0 agent presets and the install-state probe.
package agents

import (
	"context"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

type Status int

const (
	StatusUnknown Status = iota
	StatusMissing
	StatusInstalled
)

func (s Status) String() string {
	switch s {
	case StatusMissing:
		return "missing"
	case StatusInstalled:
		return "installed"
	default:
		return "unknown"
	}
}

var verRe = regexp.MustCompile(`\d+\.\d+\.\d+`)

// Preset is a data-driven agent CLI definition: probe and official install.
type Preset struct {
	Name    string
	Probe   []string
	Install string
	Note    string
}

func Presets() []Preset {
	return []Preset{
		{
			Name:    "claude",
			Probe:   []string{"claude", "--version"},
			Install: "curl -fsSL https://claude.ai/install.sh | bash",
		},
		{
			Name:    "codex",
			Probe:   []string{"codex", "--version"},
			Install: "curl -fsSL https://chatgpt.com/codex/install.sh | sh",
			Note:    "官方 standalone installer；备选 npm install -g @openai/codex",
		},
		{
			Name:    "hermes",
			Probe:   []string{"hermes", "--version"},
			Install: "curl -fsSL https://hermes-agent.nousresearch.com/install.sh | bash",
			Note:    "Nous Research Hermes Agent，官方安装脚本",
		},
	}
}

func ByName(name string) (Preset, bool) {
	for _, p := range Presets() {
		if p.Name == name {
			return p, true
		}
	}
	return Preset{}, false
}

// Result is one probe outcome.
type Result struct {
	Name    string
	Status  Status
	Version string
	Path    string
	Raw     string
}

// Probe detects one preset: PATH lookup, then the version command.
func Probe(p Preset) Result {
	r := Result{Name: p.Name}
	path, err := exec.LookPath(p.Probe[0])
	if err != nil {
		r.Status = StatusMissing
		return r
	}
	r.Path = path
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, p.Probe[0], p.Probe[1:]...).CombinedOutput()
	if err != nil && len(out) == 0 {
		r.Raw = err.Error()
		return r
	}
	r.Raw = strings.TrimSpace(string(out))
	if m := verRe.FindString(r.Raw); m != "" {
		r.Version = m
		r.Status = StatusInstalled
	}
	return r
}

// ProbeAll probes every preset concurrently; onResult is called once per result.
func ProbeAll(ps []Preset, onResult func(Result)) {
	done := make(chan struct{}, len(ps))
	for _, p := range ps {
		go func(p Preset) {
			onResult(Probe(p))
			done <- struct{}{}
		}(p)
	}
	for range ps {
		<-done
	}
}
