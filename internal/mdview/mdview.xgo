// Package mdview turns markdown into a flat block list for native rendering.
package mdview

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

type Kind int

const (
	Para Kind = iota
	Heading
	Code
	Item
	Quote
	Rule
)

type Block struct {
	Kind  Kind
	Level int
	Text  string
	Lang  string
}

// Parse walks the goldmark AST into blocks. Tables and images are not
// supported yet: they degrade to plain text.
func Parse(src []byte) []Block {
	doc := goldmark.New().Parser().Parse(text.NewReader(src))
	var out []Block
	items, quotes := 0, 0

	textOf := func(n ast.Node) string {
		var b strings.Builder
		var walk func(ast.Node)
		walk = func(n ast.Node) {
			if t, ok := n.(*ast.Text); ok {
				b.Write(t.Segment.Value(src))
				if t.SoftLineBreak() {
					b.WriteString(" ")
				}
				return
			}
			if st, ok := n.(*ast.String); ok {
				b.Write(st.Value)
				return
			}
			for c := n.FirstChild(); c != nil; c = c.NextSibling() {
				walk(c)
			}
		}
		walk(n)
		return strings.TrimSpace(b.String())
	}

	linesOf := func(n ast.Node) string {
		var buf bytes.Buffer
		if segs := n.Lines(); segs != nil {
			for i := 0; i < segs.Len(); i++ {
				seg := segs.At(i)
				buf.Write(seg.Value(src))
			}
		}
		return strings.TrimRight(buf.String(), "\n")
	}

	var visit func(ast.Node)
	visit = func(n ast.Node) {
		switch v := n.(type) {
		case *ast.Heading:
			out = append(out, Block{Kind: Heading, Level: v.Level, Text: textOf(v)})
			return
		case *ast.ThematicBreak:
			out = append(out, Block{Kind: Rule})
			return
		case *ast.FencedCodeBlock:
			out = append(out, Block{Kind: Code, Lang: string(v.Language(src)), Text: linesOf(v)})
			return
		case *ast.CodeBlock:
			out = append(out, Block{Kind: Code, Text: linesOf(v)})
			return
		case *ast.Blockquote:
			quotes++
			for c := v.FirstChild(); c != nil; c = c.NextSibling() {
				visit(c)
			}
			quotes--
			return
		case *ast.List:
			items++
			for c := v.FirstChild(); c != nil; c = c.NextSibling() {
				visit(c)
			}
			items--
			return
		case *ast.ListItem:
			for c := v.FirstChild(); c != nil; c = c.NextSibling() {
				visit(c)
			}
			return
		case *ast.Paragraph, *ast.TextBlock:
			if items > 0 {
				out = append(out, Block{Kind: Item, Level: items, Text: textOf(v)})
				return
			}
			txt := textOf(v)
			if txt == "" {
				return
			}
			if quotes > 0 {
				out = append(out, Block{Kind: Quote, Text: txt})
				return
			}
			out = append(out, Block{Kind: Para, Text: txt})
			return
		}
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			visit(c)
		}
	}
	visit(doc)
	return out
}
