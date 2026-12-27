package editor

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/base/internal/syntax"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSearchMatcherParity(t *testing.T) {
	doc := strings.Join([]string{
		"func handleItem(name string) bool {",
		"\treturn strings.ToLower(name) == \"needle_13\" // NEEDLE_13",
		"a.b a.c a. d (return) return_val _return",
		"Kelvin kelvin ſimple simple needle_99",
		"aaaa aab aaaa",
	}, "\n")
	r := newRope(doc)
	queries := []Search{
		{Query: "needle_13"},
		{Query: "needle_13", CaseSensitive: true},
		{Query: "strings.ToLower", CaseSensitive: true},
		{Query: "return", WholeWord: true},
		{Query: "return", WholeWord: true, CaseSensitive: true},
		{Query: "a.", WholeWord: true},
		{Query: "kelvin"},
		{Query: "simple"},
		{Query: "aa"},
		{Query: `needle_\d+`, Regex: true},
		{Query: `needle_\d+`, Regex: true, CaseSensitive: true},
		{Query: `a*b`, Regex: true},
		{Query: `foo|return`, Regex: true},
	}
	for _, q := range queries {
		re, err := compile(q)
		if err != nil {
			t.Fatalf("compile(%+v): %v", q, err)
		}
		got := findAll(r, re, nil)
		var want []span
		for line := range r.lines() {
			l := r.line(line)
			for _, m := range re.FindAllStringIndex(l, -1) {
				if m[0] == m[1] {
					continue
				}
				want = append(want, span{pos{line, m[0]}, pos{line, m[1]}})
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("query %+v:\n got=%v\nwant=%v", q, got, want)
		}
	}
}

func TestUTF16ColAndByteColParity(t *testing.T) {
	lines := []string{
		"",
		"hello world",
		"a😀b日本語c🚀",
		"prefix\tmiddle\tend",
	}
	for _, l := range lines {
		for byteOff := 0; byteOff <= len(l); byteOff++ {
			if byteOff < len(l) && !startsRune(l[byteOff]) {
				continue
			}
			want16 := len(utf16.Encode([]rune(l[:byteOff])))
			if got := utf16Col(l, byteOff); got != want16 {
				t.Fatalf("utf16Col(%q, %d) = %d, want %d", l, byteOff, got, want16)
			}
			if gotByte := byteCol(l, want16); gotByte != byteOff {
				t.Fatalf("byteCol(%q, %d) = %d, want %d", l, want16, gotByte, byteOff)
			}
		}
	}
}

func TestSingleLineSpliceSnapshotIsolation(t *testing.T) {
	var sb strings.Builder
	for i := range 1200 {
		if i > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString("line")
	}
	r := newRope(sb.String())
	snap := r.snapshot()
	r.splice(600, 601, []string{"edited"})
	if snap.line(600) != "line" {
		t.Fatalf("snapshot mutated: got %q, want %q", snap.line(600), "line")
	}
	if r.line(600) != "edited" {
		t.Fatalf("rope not updated: got %q, want %q", r.line(600), "edited")
	}
}

func TestRowSpansFastPathWithTabsAndFold(t *testing.T) {
	doc := "func f() {\n\tif true {\n\t\treturn 42\n\t}\n}\n"
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:          ref,
			DefaultValue: doc,
			Language:     "go",
			Style:        core.Style{Width: core.Pt(400), Height: core.Pt(200)},
		}
	})
	app.Settle()
	var fullText string
	app.Post(func() {
		e := ref.e
		r := e.st.r()
		lines := make([]string, r.lines())
		for i := range lines {
			lines[i] = r.line(i)
		}
		e.hl.take(0, syntax.LexLines(e.hl.lexer, lines))
		spans := e.rowSpans(2)
		var full strings.Builder
		for _, sp := range spans {
			full.WriteString(sp.Content)
		}
		fullText = full.String()
	})
	app.Settle()
	if fullText != "        return 42" {
		t.Fatalf("rowSpans(2) = %q, want %q", fullText, "        return 42")
	}
	// Fold line 0 and ensure fold placeholder is emitted.
	ref.Fold(0)
	app.Settle()
	var fspans []core.Span
	app.Post(func() {
		fspans = ref.e.rowSpans(0)
	})
	app.Settle()
	if len(fspans) == 0 || fspans[len(fspans)-1].Content != " ⋯ " {
		t.Fatalf("folded rowSpans(0) = %+v, want trailing fold placeholder", fspans)
	}
}
