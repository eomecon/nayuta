package highlight

import (
	"slices"
	"strings"
	"testing"
)

func TestLang(t *testing.T) {
	if Lang(".go") != "go" || Lang(".xgo") != "go" || Lang(".yml") != "yaml" {
		t.Fatal("mapping broken")
	}
	if Lang(".png") != "" {
		t.Fatal("unknown ext should map to empty")
	}
}

func TestLineGo(t *testing.T) {
	spans := Line("go", "func main() { // entry")
	styles := []Style{}
	for _, s := range spans {
		styles = append(styles, s.Style)
	}
	// func=keyword, main=plain, ( ) { =plain-ish merged? flush per non-word
	if !slices.Contains(styles, Keyword) || !slices.Contains(styles, Comment) {
		t.Fatalf("styles=%v spans=%+v", styles, spans)
	}
	if styles[len(styles)-1] != Comment {
		t.Fatalf("comment should be last: %+v", spans)
	}
}

func TestLineString(t *testing.T) {
	spans := Line("go", `msg := "hello, \"x\""`)
	found := false
	for _, s := range spans {
		if s.Style == Str && strings.Contains(s.Text, "hello") {
			found = true
		}
	}
	if !found {
		t.Fatalf("string span missing: %+v", spans)
	}
}

func TestLineEmpty(t *testing.T) {
	if Line("go", "") != nil && len(Line("go", "")) != 0 {
		t.Fatal("empty line should yield nothing")
	}
	if Line("unknownlang", "hello world") != nil {
		t.Fatal("unknown lang yields nil")
	}
}
