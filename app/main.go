// nayuta desktop shell (M0): three-pane layout, tabbed main area,
// placeholder views, tray. Batch 2 of the task breakdown.
//
//	env -u GOROOT go run ./app
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/eomecon/nayuta/internal/agents"
)

func main() {
	s := newShell()
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	mygo.App.OnSecondInstance(func(args []string, wd string) {
		s.show()
	})

	mygo.App.WhenReady(func() {
		s.win = mygo.NewWindow(mygo.WindowOptions{
			Title:  "nayuta",
			Width:  1100,
			Height: 720,
			Content: ui.View(func(c *ui.Context) {
				s.root(c)
			}),
		})

		tray, err := mygo.NewTray(mygo.TrayOptions{
			Icon:           trayIcon(),
			IconIsTemplate: true,
			ToolTip:        "nayuta",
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
		s.ensureAgents()
		go agents.ProbeAll(agents.Presets(), s.probeInto)
		s.show()
	})
	mygo.App.OnWindowAllClosed(func() {})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (s *shell) show() {
	if s.win != nil && !s.win.IsDestroyed() {
		s.win.Show()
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
