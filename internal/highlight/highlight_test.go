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
	if Lang(".ps1") != "ps1" || Lang(".sh") != "sh" || Lang(".json") != "json" {
		t.Fatal("shell and data languages missing")
	}
	if Lang(".png") != "" {
		t.Fatal("unknown ext should map to empty")
	}
}

func TestLinePS1(t *testing.T) {
	spans := Line("ps1", "# comment")
	if len(spans) != 1 || spans[0].Style != Comment {
		t.Fatalf("comment: %+v", spans)
	}
	spans = Line("ps1", "if ($x) { Write-Host 'hi' }")
	foundKeyword, foundStr := false, false
	for _, s := range spans {
		if s.Style == Keyword && s.Text == "if" {
			foundKeyword = true
		}
		if s.Style == Str && s.Text == "'hi'" {
			foundStr = true
		}
	}
	if !foundKeyword || !foundStr {
		t.Fatalf("keyword=%v string=%v spans=%+v", foundKeyword, foundStr, spans)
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

func TestLineRoundTrip(t *testing.T) {
	lines := []string{
		"type Span struct {",
		"var defs = map[string]langDef{",
		"x := 1 + 2",
		"keywords map[string]bool",
	}
	for _, ln := range lines {
		out := ""
		for _, s := range Line("go", ln) {
			out += s.Text
		}
		if out != ln {
			t.Fatalf("lost characters:\n in: %q\nout: %q", ln, out)
		}
	}
}
