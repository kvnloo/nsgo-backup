//go:build android && nsgotest

package android

import (
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// longPressPage is a page of a vertical scroll view whose content is taller than any screen, and how far it scrolled.
type longPressPage struct {
	*nsgotest.App
	t       *testing.T
	scrolls chan core.Points
}

func openLongPressPage(t *testing.T, children ...core.Node) *longPressPage {
	p := &longPressPage{t: t, scrolls: make(chan core.Points, 1024)}
	p.App = nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.Scroll{TestID: "page", Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)},
			OnScroll: func(e core.ScrollEvent) { p.scrolls <- e.Offset.Y },
			Children: append(children, core.View{Style: core.Style{Height: core.Pt(3000)}})}
	})
	return p
}

// scrolled returns whether the page moved since the last call.
func (p *longPressPage) scrolled() bool {
	time.Sleep(100 * time.Millisecond)
	p.Settle()
	moved := false
	for {
		select {
		case y := <-p.scrolls:
			moved = moved || y > 1
		default:
			return moved
		}
	}
}

// jump presses id at at for hold, then moves by each of by, every one far past the touch slop, and lifts.
func (p *longPressPage) jump(id string, at core.Point, hold time.Duration, by ...core.Point) {
	f := p.Touch("id:"+id, at)
	if hold > 0 {
		f.Hold(hold)
	}
	for _, d := range by {
		at.X, at.Y = at.X+d.X, at.Y+d.Y
		f.Move(at)
	}
	f.Lift()
}

const longPressHold = 700 * time.Millisecond

// TestTouchRoutingLongPressKeepsAQuickMove moves a finger at once far past the touch slop after a long press, in a page's scroll view and in a horizontal one inside it: a responder that claims there keeps the finger, while a quick swipe, and a long press of what claims nothing, still scroll.
func TestTouchRoutingLongPressKeepsAQuickMove(t *testing.T) {
	heard := make(chan string, 64)
	held := false
	pad := func(id string, width core.Points) core.Node {
		return core.View{TestID: id, Style: core.Style{Width: core.Pt(width), Height: core.Pt(120)},
			OnPressDown: func(core.PressEvent) { held = false },
			OnLongPress: func(core.PressEvent) { held = true },
			Responder: &core.Responder{Claims: []core.TouchClaim{{OnMove: true, Ask: func(core.ResponderEvent) bool { return held }}},
				OnGrant: func(core.ResponderEvent) { heard <- "grant" }, OnMove: func(core.ResponderEvent) { heard <- "move" },
				OnRelease: func(core.ResponderEvent) { heard <- "release" }, OnTerminate: func(core.ResponderEvent) { heard <- "terminate" }}}
	}
	across := make(chan core.Points, 1024)
	p := openLongPressPage(t, pad("upright", 300),
		core.Scroll{Horizontal: true, Style: core.Style{Height: core.Pt(120)}, OnScroll: func(e core.ScrollEvent) { across <- e.Offset.X },
			Children: []core.Node{pad("nested", 1500)}},
		core.View{TestID: "plain", Style: core.Style{Width: core.Pt(300), Height: core.Pt(120)}, OnLongPress: func(core.PressEvent) {}})
	said := func() string {
		var out []string
		for {
			select {
			case s := <-heard:
				if s != "move" || len(out) == 0 || out[len(out)-1] != "move" {
					out = append(out, s)
				}
			default:
				return strings.Join(out, " ")
			}
		}
	}
	up, left := core.Point{Y: -40}, core.Point{X: -40}
	const kept = "grant move release"
	for _, c := range []struct {
		name, id     string
		hold         time.Duration
		by           core.Point
		want         string
		page, inside bool
	}{
		{"held then up", "upright", longPressHold, up, kept, false, false},
		{"held then up, nested", "nested", longPressHold, up, kept, false, false},
		{"held then left, nested", "nested", longPressHold, left, kept, false, false},
		{"held plain view then up", "plain", longPressHold, up, "", true, false},
		{"swiped up", "upright", 0, up, "", true, false},
		{"swiped up, nested", "nested", 0, up, "", true, false},
		{"swiped left, nested", "nested", 0, left, "", false, true},
	} {
		p.jump(c.id, core.Point{X: 200, Y: 100}, c.hold, c.by, c.by)
		page := p.scrolled()
		inside := false
		for more := true; more; {
			select {
			case x := <-across:
				inside = inside || x > 1
			default:
				more = false
			}
		}
		if got := said(); got != c.want || page != c.page || inside != c.inside {
			t.Errorf("%s: heard %q, page scrolled %v, nested scrolled %v; want %q, %v, %v", c.name, got, page, inside, c.want, c.page, c.inside)
		}
		// Back to the top, a swipe's glide stopped, for the next.
		p.jump("page", core.Point{X: 350, Y: 100}, 0, core.Point{Y: 200}, core.Point{Y: 200})
		time.Sleep(1500 * time.Millisecond)
		p.scrolled()
		for len(across) > 0 {
			<-across
		}
		said()
	}
}

// sweepLine is a line of the texts the tests below sweep, of the same words so that a point finds them in each.
const sweepLine = "alpha beta gamma delta\n"

var (
	sweepText  = strings.TrimSuffix(strings.Repeat(sweepLine, 4), "\n")
	sweepStyle = core.Style{Height: core.Pt(150), FontSize: 20}
)

// sweepUp holds a finger on a word of id's third line and moves it up at once far past the touch slop: the selection grows over the lines, and neither the text nor the page scrolls.
func (p *longPressPage) sweepUp(id string, selected chan string) {
	p.t.Helper()
	p.scrolled()
	for len(selected) > 0 {
		<-selected
	}
	p.jump(id, core.Point{X: 20, Y: 70}, longPressHold, core.Point{Y: -30}, core.Point{Y: -30})
	moved, last := p.scrolled(), ""
	for len(selected) > 0 {
		last = <-selected
	}
	p.t.Logf("%s: selected %q, page scrolled %v", id, last, moved)
	// The first move alone passes one line's end.
	if strings.Count(last, "\n") < 2 || moved {
		p.t.Errorf("%s: selected %q, page scrolled %v; want what both moves passed and a still page", id, last, moved)
	}
}

// TestTouchRoutingLongPressSweepsTextQuickly sweeps on quickly from a long press in a page's code editor, rich editor and selectable text.
func TestTouchRoutingLongPressSweepsTextQuickly(t *testing.T) {
	session, err := richeditor.NewSession(richeditor.SessionConfig{
		Extensions: richeditor.StarterKit(richeditor.StarterOptions{}), Markdown: strings.ReplaceAll(sweepText, "\n", "  \n")})
	if err != nil {
		t.Fatal(err)
	}
	selected := make(chan string, 256)
	at := func(p editor.Position) int { return min(p.Line*len(sweepLine)+p.Column, len(sweepText)) }
	p := openLongPressPage(t,
		editor.Editor{DefaultValue: sweepText, Style: sweepStyle, OnSelectionChange: func(s []editor.Selection) {
			from, to := at(s[0].Anchor), at(s[0].Head)
			selected <- sweepText[min(from, to):max(from, to)]
		}},
		core.View{Style: sweepStyle, Children: []core.Node{richeditor.View{Editor: session, OnSelectionChange: func(s richeditor.Selection) {
			selected <- session.State().Doc.TextBetween(s.From(), s.To(), "\n", "\n")
		}}}},
		core.View{TestID: "area", Selectable: true, OnTextSelection: func(e core.TextSelection) { selected <- e.Text },
			Children: []core.Node{core.Text{Content: sweepText, Style: sweepStyle}}})
	for _, id := range []string{"editor-text", "rich-editor-content", "area"} {
		p.sweepUp(id, selected)
	}
}

// TestTouchRoutingLongPressSweepsAnInputQuickly does the same in a multiline Input, whose platform view selects itself.
func TestTouchRoutingLongPressSweepsAnInputQuickly(t *testing.T) {
	selected := make(chan string, 256)
	p := openLongPressPage(t, core.Input{TestID: "input", Multiline: true, DefaultValue: sweepText, Style: sweepStyle,
		OnSelectionChange: func(r core.TextRange) { selected <- sweepText[min(r.Start, r.End):max(r.Start, r.End)] }})
	p.sweepUp("input", selected)
}
