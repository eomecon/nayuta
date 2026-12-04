package main

import (
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	"github.com/eomecon/nayuta/internal/agents"
)

type tab struct {
	id    string
	title string
	view  string
}

type shell struct {
	win    *mygo.Window
	tabs   []tab
	sel    int
	seq    int
	terms  map[string]*terminal.Terminal
	files  map[string]*fileDoc
	lastEr string
	agents map[string]agents.Result
	mu     sync.Mutex
}

func newShell() *shell {
	return &shell{terms: map[string]*terminal.Terminal{}, files: map[string]*fileDoc{}}
}

func (s *shell) refresh() {
	if s.win != nil && !s.win.IsDestroyed() {
		s.win.Update(func() {})
	}
}

// root is the frame: nav list + tabbed main area over a status bar.
func (s *shell) root(c *ui.Context) {
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).Grow(1).Fill().AlignItems(ui.Stretch).Children(func() {
			s.navList(c)
			s.mainArea(c)
		})
		s.statusBar(c)
	})
}

func (s *shell) navList(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Width(200).Shrink(0).Padding(8).Gap(2).Background(t.Surface).Children(func() {
		group := ""
		for _, v := range viewDefs {
			if v.group != group {
				group = v.group
				if group != "" {
					ui.Row(c.Key("group:" + group)).Padding(8, 8).Children(func() {
						ui.Text(c, group).TextColor(t.TextMuted).FontSize(12)
					})
				}
			}
			s.navRow(c, v)
		}
	})
}

func (s *shell) navRow(c *ui.Context, v viewDef) {
	t := c.Theme()
	focus := false
	for i, tb := range s.tabs {
		if tb.view == v.id && i == s.sel {
			focus = true
		}
	}
	bg := t.Surface
	if focus {
		bg = t.SurfacePressed
	}
	row := ui.Row(c.Key(v.id)).Padding(8, 10).Radius(8).Background(bg).Label(v.label)
	row.Children(func() {
		txt := ui.Text(c, v.label).Grow(1)
		if !v.ready {
			txt.TextColor(t.TextMuted)
		}
	})
	if row.Clicked() {
		s.openTab(v.id)
	}
}

func (s *shell) mainArea(c *ui.Context) {
	ui.Column(c).Grow(1).FillHeight().Children(func() {
		s.tabBar(c)
		s.tabContent(c)
	})
}

func (s *shell) tabBar(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).Padding(4, 8).Gap(4).Background(t.Background).Children(func() {
		for i, tb := range s.tabs {
			s.tabButton(c, i, tb)
		}
	})
}

func (s *shell) tabButton(c *ui.Context, i int, tb tab) {
	t := c.Theme()
	bg := t.Background
	if i == s.sel {
		bg = t.SurfacePressed
	}
	ui.Row(c.Key(tb.id)).Padding(2, 4).Radius(8).Background(bg).Label(tb.title).Children(func() {
		inner := ui.Row(c.Key(tb.id + ":label")).Padding(6, 12).Label(tb.title)
		inner.Children(func() {
			ui.Text(c, tb.title)
		})
		if inner.Clicked() {
			s.sel = i
			s.refresh()
		}
		close := ui.Row(c.Key(tb.id + ":close")).Padding(6, 8).Label("close")
		close.Children(func() {
			ui.Text(c, "×").TextColor(t.TextMuted)
		})
		if close.Clicked() {
			s.closeTab(i)
		}
	})
}

func (s *shell) tabContent(c *ui.Context) {
	if s.sel < 0 || s.sel >= len(s.tabs) {
		s.homePage(c)
		return
	}
	tb := s.tabs[s.sel]
	switch tb.view {
	case "home":
		s.homePage(c)
	case "terminal":
		if term := s.terms[tb.id]; term != nil {
			terminal.View(c, term).Grow(1).FillWidth()
		} else {
			s.missing(c, tb)
		}
	case "settings":
		s.settingsPage(c)
	case "artifacts":
		s.artifactsPage(c)
	case "file":
		s.filePage(c, tb)
	default:
		s.notReadyPage(c, tb)
	}
}

func (s *shell) statusBar(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).Padding(4, 12).Gap(16).Background(t.Surface).Children(func() {
		ui.Text(c, "nayuta v0.0.0-dev").TextColor(t.TextMuted).FontSize(12).Grow(1)
		ui.Textf(c, "tabs %d · batch 2 shell", len(s.tabs)).TextColor(t.TextMuted).FontSize(12)
	})
}

func (s *shell) missing(c *ui.Context, tb tab) {
	t := c.Theme()
	ui.Column(c).Grow(1).FillWidth().Padding(24).Children(func() {
		ui.Textf(c, "terminal for %q is gone", tb.id).TextColor(t.Danger)
	})
}
