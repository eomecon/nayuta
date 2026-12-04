package mdview

import (
	"slices"
	"testing"
)

func TestParseBlocks(t *testing.T) {
	src := []byte("# Title\n\ntext para\n\n- one\n- two\n\n```go\nfmt.Println(1)\nfmt.Println(2)\n```\n\n> quoted\n\n---\n")
	bs := Parse(src)
	var kinds []Kind
	for _, b := range bs {
		kinds = append(kinds, b.Kind)
	}
	want := []Kind{Heading, Para, Item, Item, Code, Quote, Rule}
	if !slices.Equal(kinds, want) {
		t.Fatalf("kinds=%v want=%v blocks=%+v", kinds, want, bs)
	}
	if bs[0].Level != 1 || bs[0].Text != "Title" {
		t.Fatalf("heading: %+v", bs[0])
	}
	if bs[3].Level != 1 || bs[3].Text != "two" {
		t.Fatalf("second item: %+v", bs[3])
	}
	if bs[4].Lang != "go" || bs[4].Text != "fmt.Println(1)\nfmt.Println(2)" {
		t.Fatalf("code: %+v", bs[4])
	}
}

func TestParseEmpty(t *testing.T) {
	if bs := Parse(nil); len(bs) != 0 {
		t.Fatalf("want no blocks, got %+v", bs)
	}
}
