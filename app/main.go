// Spike for M0-03 (window/tray/theme), M0-04/M0-05 (terminal plugin: PTY
// stream + exit code) and the rendering part of M0-06. Three views in one
// window: an intro page, the user's shell, and a scripted process whose
// exit code must show up in the UI.
//
//	go run ./app
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
)

type spike struct {
	win      *mygo.Window
	view     string
	shell    *terminal.Terminal
	exitter  *terminal.Terminal
	exitCode *int
}

func main() {
	s := &spike{view: "home"}

	mygo.App.WhenReady(func() {
		log.Print("spike: creating terminals (first run downloads libghostty-vt)")
		shell, err := terminal.New(terminal.Options{})
		if err != nil {
			log.Fatal("terminal:", err)
		}
		s.shell = shell

		exitter, err := terminal.New(terminal.Options{
			Command: []string{"/bin/bash", "-c", "echo 'simulated installer output 1'; sleep 1; echo 'simulated installer output 2 (done)'; exit 7"},
			OnExit: func(code int) {
				log.Printf("spike: scripted process exited with %d", code)
				s.exitCode = &code
				if s.win != nil && !s.win.IsDestroyed() {
					s.win.Update(func() {})
				}
			},
		})
		if err != nil {
			log.Fatal("terminal:", err)
		}
		s.exitter = exitter

		win := mygo.NewWindow(mygo.WindowOptions{
			Title:  "nayuta spike",
			Width:  980,
			Height: 640,
			Content: ui.View(func(c *ui.Context) {
				s.root(c)
			}),
		})
		s.win = win

		tray, err := mygo.NewTray(mygo.TrayOptions{
			Icon:           trayIcon(),
			IconIsTemplate: true,
			ToolTip:        "nayuta spike",
			Menu: mygo.NewMenu([]*mygo.MenuItem{
				{Label: "Show Window", Click: func(*mygo.MenuItem, *mygo.Window) { s.show() }},
				mygo.Separator(),
				{Role: mygo.RoleQuit},
			}),
		})
		if err != nil {
			log.Print("tray:", err)
		} else {
			_ = tray
		}
		s.show()
	})
	mygo.App.OnWindowAllClosed(func() {})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (s *spike) show() {
	if s.win != nil && !s.win.IsDestroyed() {
		s.win.Show()
	}
}

func (s *spike) root(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).Fill().Children(func() {
		ui.Column(c).Width(200).Fill().Padding(8).Gap(2).Background(t.Surface).Children(func() {
			s.nav(c, "home", "Home")
			s.nav(c, "shell", "Terminal (shell)")
			s.nav(c, "exit", "Exit code test")
		})
		ui.Column(c).Grow(1).Fill().Children(func() {
			switch s.view {
			case "shell":
				terminal.View(c, s.shell).Fill().AutoFocus()
			case "exit":
				ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
					ui.Text(c, "Script: echo x2, sleep 1, exit 7. The embedded terminal shows the stream; the code below proves the callback fired.").
						TextColor(t.TextMuted)
					if s.exitCode == nil {
						ui.Text(c, "waiting for exit...")
					} else {
						ui.Textf(c, "captured exit code: %d", *s.exitCode).TextColor(t.Accent).FontSize(16)
					}
					terminal.View(c, s.exitter).Fill()
				})
			default:
				ui.Column(c).Fill().Padding(24).Gap(12).Children(func() {
					ui.Text(c, "nayuta spike: window, tray, native theme, terminal plugin.").FontSize(18)
					ui.Text(c, "Pick a view on the left. Closing the window keeps the app in the tray; quit from the tray menu.").
						TextColor(t.TextMuted)
					if ui.PrimaryButton(c, "Open terminal view").Clicked() {
						s.setView("shell")
					}
				})
			}
		})
	})
}

func (s *spike) nav(c *ui.Context, key, label string) {
	t := c.Theme()
	bg := t.Surface
	if s.view == key {
		bg = t.Accent
	}
	row := ui.Row(c.Key(key)).Padding(10, 12).Radius(8).Background(bg).Label(label)
	row.Children(func() {
		ui.Text(c, label).Grow(1)
	})
	if row.Clicked() {
		s.setView(key)
	}
}

func (s *spike) setView(v string) {
	s.view = v
	if s.win != nil && !s.win.IsDestroyed() {
		s.win.Update(func() {})
	}
}

// trayIcon draws a 32x32 template image: a filled circle.
func trayIcon() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := range 32 {
		for x := range 32 {
			if dx, dy := x-16, y-16; dx*dx+dy*dy <= 12*12 {
				img.Set(x, y, color.Black)
			}
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}
