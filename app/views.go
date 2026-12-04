package main

import (
	"fmt"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
)

type viewDef struct {
	id    string
	label string
	group string
	ready bool
}

var viewDefs = []viewDef{
	{ id: "home", label: "首页", group: "", ready: true },
	{ id: "inbox", label: "收件箱", group: "工作", ready: false },
	{ id: "rooms", label: "Rooms", group: "工作", ready: false },
	{ id: "workflows", label: "工作流", group: "工作", ready: false },
	{ id: "tasks", label: "Tasks", group: "工作", ready: false },
	{ id: "tickets", label: "Tickets", group: "工作", ready: false },
	{ id: "runs", label: "Runs", group: "工作", ready: false },
	{ id: "agents", label: "Agents", group: "资源", ready: false },
	{ id: "automations", label: "自动化", group: "资源", ready: false },
	{ id: "artifacts", label: "产物", group: "资源", ready: false },
	{ id: "terminal", label: "终端", group: "系统", ready: true },
	{ id: "settings", label: "设置", group: "系统", ready: true },
}

func lookupView(id string) (viewDef, bool) {
	for _, v := range viewDefs {
		if v.id == id {
			return v, true
		}
	}
	return viewDef{}, false
}

func (s *shell) openTab(view string) {
	vd, ok := lookupView(view)
	if !ok {
		return
	}
	if view != "terminal" {
		for i, tb := range s.tabs {
			if tb.view == view {
				s.sel = i
				s.refresh()
				return
			}
		}
	}
	s.seq++
	id := fmt.Sprintf("%s#%d", view, s.seq)
	tb := tab{id: id, title: vd.label, view: view}
	if view == "terminal" {
		term, err := terminal.New(terminal.Options{})
		if err != nil {
			s.lastEr = "terminal: " + err.Error()
			s.refresh()
			return
		}
		s.terms[id] = term
		tb.title = fmt.Sprintf("终端 %d", s.seq)
	}
	s.tabs = append(s.tabs, tb)
	s.sel = len(s.tabs) - 1
	s.refresh()
}

func (s *shell) closeTab(i int) {
	if i < 0 || i >= len(s.tabs) {
		return
	}
	id := s.tabs[i].id
	if t, ok := s.terms[id]; ok {
		t.Close()
		delete(s.terms, id)
	}
	s.tabs = append(s.tabs[:i], s.tabs[i+1:]...)
	if s.sel >= len(s.tabs) {
		s.sel = len(s.tabs) - 1
	}
	s.refresh()
}

func (s *shell) homePage(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Grow(1).FillWidth().Padding(24).Gap(12).Children(func() {
		ui.Text(c, "nayuta").FontSize(22)
		ui.Text(c, "M0 shell：三栏框架、多标签、终端插件已就位。设置页与安装器在 Batch 3 接入。").
			TextColor(t.TextMuted)
		ui.Row(c).Gap(8).Children(func() {
			if ui.PrimaryButton(c, "打开终端").Clicked() {
				s.openTab("terminal")
			}
			if ui.Button(c, "打开设置").Clicked() {
				s.openTab("settings")
			}
		})
	})
}

func (s *shell) settingsPage(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Grow(1).FillWidth().Padding(24).Gap(12).Children(func() {
		ui.Text(c, "设置").FontSize(18)
		ui.Text(c, "Agent 检测与安装在此页接入（Batch 3，M0-11 ~ M0-16）。").
			TextColor(t.TextMuted)
		ui.Column(c).Grow(1).FillWidth().Gap(8).Children(func() {
			for _, name := range []string{"claude", "codex", "hermes"} {
				ui.Row(c.Key(name)).Padding(12, 16).Gap(12).Radius(10).Background(t.Surface).Label(name).
					Children(func() {
						ui.Text(c, name).Grow(1)
						ui.Text(c, "检测未接入").TextColor(t.TextMuted)
					})
			}
		})
	})
}

func (s *shell) notReadyPage(c *ui.Context, tb tab) {
	t := c.Theme()
	ui.Column(c).Grow(1).FillWidth().Padding(24).Gap(8).Children(func() {
		ui.Textf(c, "%s 尚未实现", tb.title).FontSize(16)
		ui.Text(c, "M0 只激活：首页 / 终端 / 设置。其余视图随里程碑点亮。").
			TextColor(t.TextMuted)
	})
}
