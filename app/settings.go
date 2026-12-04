package main

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	"github.com/eomecon/nayuta/internal/agents"
)

func (s *shell) ensureAgents() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.agents == nil {
		s.agents = map[string]agents.Result{}
	}
}

func (s *shell) probeInto(r agents.Result) {
	s.mu.Lock()
	s.agents[r.Name] = r
	s.mu.Unlock()
	s.refresh()
}

func (s *shell) reprobe(names ...string) {
	for _, n := range names {
		p, ok := agents.ByName(n)
		if !ok {
			continue
		}
		go func(p agents.Preset) {
			s.probeInto(agents.Probe(p))
		}(p)
	}
}

func (s *shell) agentStatus(name string) (agents.Result, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.agents[name]
	return r, ok
}

func (s *shell) settingsPage(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Grow(1).FillWidth().Padding(24).Gap(14).Children(func() {
		ui.Row(c).Gap(12).Children(func() {
			ui.Text(c, "设置 · Agent").FontSize(18).Grow(1)
			if ui.PrimaryButton(c, "一键安装全部（缺失项）").Clicked() {
				s.installAll()
			}
		})
		ui.Text(c, "安装走各官方安装命令，过程在内置终端可见；装完自动重新检测。").
			TextColor(t.TextMuted)
		ui.Column(c).Grow(1).FillWidth().Gap(8).Children(func() {
			for _, p := range agents.Presets() {
				s.agentCard(c, p)
			}
		})
		if s.lastEr != "" {
			ui.Textf(c, "最近错误：%s", s.lastEr).TextColor(t.Danger)
		}
	})
}

func (s *shell) agentCard(c *ui.Context, p agents.Preset) {
	t := c.Theme()
	ui.Column(c.Key(p.Name)).Padding(14, 16).Gap(8).Radius(10).Background(t.Surface).Label(p.Name).
		Children(func() {
			ui.Row(c).Gap(12).Children(func() {
				ui.Text(c, p.Name).FontSize(15).Grow(1)
				s.agentBadge(c, p)
			})
			ui.Row(c).Gap(12).Children(func() {
				r, ok := s.agentStatus(p.Name)
				switch {
				case !ok:
					ui.Text(c, "检测中…").TextColor(t.TextMuted)
				case r.Status == agents.StatusInstalled:
					ui.Textf(c, "%s · %s", r.Version, r.Path).TextColor(t.TextMuted)
				case r.Status == agents.StatusMissing:
					ui.Textf(c, "未安装 · 安装命令：%s", p.Install).TextColor(t.TextMuted)
				default:
					ui.Textf(c, "已找到但版本未知 · %s", r.Raw).TextColor(t.Warning)
				}
			})
			if p.Note != "" {
				ui.Text(c, p.Note).TextColor(t.TextMuted)
			}
			ui.Row(c).Gap(8).Children(func() {
				if r, ok := s.agentStatus(p.Name); ok && r.Status == agents.StatusMissing {
					if ui.PrimaryButton(c, "安装").Clicked() {
						s.installOne(p.Name)
					}
				}
				if ui.Button(c, "重新检测").Clicked() {
					s.reprobe(p.Name)
				}
			})
		})
}

func (s *shell) agentBadge(c *ui.Context, p agents.Preset) {
	t := c.Theme()
	r, ok := s.agentStatus(p.Name)
	if !ok {
		ui.Text(c, "…").TextColor(t.TextMuted)
		return
	}
	switch r.Status {
	case agents.StatusInstalled:
		ui.Textf(c, "● 已安装 %s", r.Version).TextColor(t.Success)
	case agents.StatusMissing:
		ui.Text(c, "○ 未安装").TextColor(t.TextMuted)
	default:
		ui.Text(c, "● 版本未知").TextColor(t.Warning)
	}
}

func (s *shell) installOne(name string) {
	p, ok := agents.ByName(name)
	if !ok {
		return
	}
	s.openInstallTab(p.Name+" 安装", p.Install, []string{name})
}

func (s *shell) installAll() {
	var cmds []string
	var names []string
	for _, p := range agents.Presets() {
		if r, ok := s.agentStatus(p.Name); ok && r.Status == agents.StatusInstalled {
			continue
		}
		names = append(names, p.Name)
		cmds = append(cmds, fmt.Sprintf("echo '=== 安装 %s ==='; %s; echo \"[%s 安装退出码 $?]\"", p.Name, p.Install, p.Name))
	}
	if len(cmds) == 0 {
		return
	}
	s.openInstallTab("一键安装全部", strings.Join(cmds, "\n"), names)
}

// openInstallTab runs an install script in a new terminal tab and re-probes
// the touched agents when it exits.
func (s *shell) openInstallTab(title, script string, names []string) {
	term, err := terminal.New(terminal.Options{
		Command: []string{"/bin/bash", "-l", "-c", script},
		OnExit: func(int) {
			s.reprobe(names...)
		},
	})
	if err != nil {
		s.lastEr = "terminal: " + err.Error()
		slog.Warn("terminal create failed", "err", err.Error())
		s.refresh()
		return
	}
	s.seq++
	id := fmt.Sprintf("install#%d", s.seq)
	s.mu.Lock()
	s.terms[id] = term
	s.tabs = append(s.tabs, tab{id: id, title: title, view: "terminal"})
	s.sel = len(s.tabs) - 1
	s.mu.Unlock()
	s.refresh()
}
