package main

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/eomecon/nayuta/internal/mdview"
)

const fileCap = 2 << 20
const lineCap = 4000

type fileDoc struct {
	path   string
	isMD   bool
	lines  []string
	blocks []mdview.Block
	warn   string
}

func loadFileDoc(path string) (*fileDoc, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	d := &fileDoc{path: path}
	d.isMD = func() bool {
		switch strings.ToLower(filepath.Ext(path)) {
		case ".md", ".markdown":
			return true
		}
		return false
	}()
	if len(data) > fileCap {
		data = data[:fileCap]
		d.warn = "文件超过 2MB，只显示前 2MB"
	}
	if !utf8.Valid(data) {
		d.warn = strings.TrimSpace(d.warn + " · 非 UTF-8 编码，非法字节已替换")
		data = []byte(string(data))
	}
	text := string(data)
	if d.isMD {
		d.blocks = mdview.Parse([]byte(text))
	} else {
		text = strings.ReplaceAll(text, "\r\n", "\n")
		for _, ln := range strings.Split(text, "\n") {
			if len(ln) > lineCap {
				ln = ln[:lineCap] + " …"
			}
			d.lines = append(d.lines, ln)
		}
	}
	return d, nil
}

func (s *shell) openFileTab(path string) {
	doc, err := loadFileDoc(path)
	if err != nil {
		s.lastEr = err.Error()
		slog.Warn("file open failed", "path", path, "err", err.Error())
		s.refresh()
		return
	}
	s.seq++
	id := fmt.Sprintf("file#%d", s.seq)
	s.mu.Lock()
	s.files[id] = doc
	s.tabs = append(s.tabs, tab{id: id, title: filepath.Base(path), view: "file"})
	s.sel = len(s.tabs) - 1
	s.mu.Unlock()
	s.refresh()
}

func (s *shell) filePage(c *ui.Context, tb tab) {
	t := c.Theme()
	doc := s.files[tb.id]
	if doc == nil {
		s.missing(c, tb)
		return
	}
	ui.Column(c).Grow(1).FillWidth().Children(func() {
		ui.Row(c).Padding(10, 16).Gap(12).Background(t.Surface).Children(func() {
			ui.Text(c, doc.path).TextColor(t.TextMuted).FontSize(12).Grow(1)
			if doc.warn != "" {
				ui.Text(c, doc.warn).TextColor(t.Warning).FontSize(12)
			}
		})
		ui.Scroll(c).Grow(1).FillWidth().Children(func() {
			if doc.isMD {
				s.renderMD(c, doc.blocks)
			} else {
				ui.Column(c).FillWidth().Padding(16, 24).Gap(2).Children(func() {
					for i, ln := range doc.lines {
						ui.Row(c.Key(fmt.Sprintf("l%d", i))).Children(func() {
							ui.Textf(c, "%6d  %s", i+1, ln).FontSize(13)
						})
					}
				})
			}
		})
	})
}

func (s *shell) renderMD(c *ui.Context, blocks []mdview.Block) {
	t := c.Theme()
	ui.Column(c).FillWidth().Padding(24, 32).Gap(10).Children(func() {
		for i, b := range blocks {
			key := fmt.Sprintf("b%d", i)
			switch b.Kind {
			case mdview.Heading:
				size := map[int]float32{1: 22, 2: 18, 3: 16}[b.Level]
				if size == 0 {
					size = 14
				}
				ui.Row(c.Key(key)).FillWidth().Children(func() {
					ui.Text(c, b.Text).FontSize(size)
				})
			case mdview.Code:
				ui.Column(c.Key(key)).FillWidth().Padding(12).Radius(8).Background(t.Surface).Gap(2).Children(func() {
					if b.Lang != "" {
						ui.Text(c, b.Lang).TextColor(t.TextMuted).FontSize(12)
					}
					for j, ln := range strings.Split(b.Text, "\n") {
						ui.Row(c.Key(fmt.Sprintf("%s:%d", key, j))).Children(func() {
							ui.Text(c, ln).FontSize(13)
						})
					}
				})
			case mdview.Item:
				ui.Row(c.Key(key)).FillWidth().Padding(2, 24).Children(func() {
					ui.Text(c, strings.Repeat("　", b.Level-1)+"• "+b.Text)
				})
			case mdview.Quote:
				ui.Row(c.Key(key)).FillWidth().Padding(2, 24).Children(func() {
					ui.Text(c, "│ "+strings.ReplaceAll(b.Text, "\n", "\n│ ")).TextColor(t.TextMuted)
				})
			case mdview.Rule:
				ui.Row(c.Key(key)).FillWidth().Padding(4, 0).Children(func() {
					ui.Divider(c)
				})
			default:
				ui.Row(c.Key(key)).FillWidth().Children(func() {
					ui.Text(c, b.Text)
				})
			}
		}
	})
}

func (s *shell) artifactsPage(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Grow(1).FillWidth().Padding(24).Gap(12).Children(func() {
		ui.Text(c, "产物").FontSize(18)
		ui.Text(c, "M0：手动打开本地文件查看（文本 / Markdown）。运行产物归档随后续里程碑接入。").
			TextColor(t.TextMuted)
		if ui.PrimaryButton(c, "打开文件…").Clicked() {
			s.pickFile()
		}
	})
}

func (s *shell) pickFile() {
	res, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: s.win, Title: "打开文件"})
	if err != nil || len(res) == 0 {
		return
	}
	s.openFileTab(res[0])
}
