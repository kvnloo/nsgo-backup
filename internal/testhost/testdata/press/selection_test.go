package press_test

import (
	"maps"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// selectionTarget skips where no pointer drives the platform's own text selection.
func selectionTarget(t *testing.T) {
	t.Helper()
	switch target := nsgotest.Target(); target {
	case "macos", "windows", "linux":
	default:
		t.Skipf("no mouse drives NSGo's own text selection on %q", target)
	}
}

// startSelection shows area in a pressable window, which lets a press on plain text be a step, and returns what it last heard selected.
func startSelection(t *testing.T, area func(core.View) core.Node) (*nsgotest.App, *core.TextSelection) {
	t.Helper()
	last := new(core.TextSelection)
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{FlexGrow: 1}, OnPress: func(core.PressEvent) {}, Children: []core.Node{
			area(core.View{Selectable: true, OnTextSelection: func(s core.TextSelection) { *last = s }}),
		}}
	}, nsgotest.Size(500, 400))
	return app, last
}

// TestSelectionFollowsTheTextDrawn double-clicks and drags over texts drawn elsewhere than their layout puts them.
func TestSelectionFollowsTheTextDrawn(t *testing.T) {
	selectionTarget(t)
	line := func(s string) core.Node {
		return core.Text{Content: s, Style: core.Style{FontSize: 16, LineHeight: 20, AlignSelf: core.AlignStart, FlexShrink: core.NoShrink}}
	}
	at := func(x, y, w, h core.Points, tr core.Transform) core.Style {
		return core.Style{Position: core.Absolute, Left: core.Pt(x), Top: core.Pt(y), Width: core.Pt(w), Height: core.Pt(h), Transform: tr}
	}
	// The marks say where a drag from the first line's start to the second's end goes.
	mark := func(id string, x, y core.Points) core.Node {
		return core.View{TestID: id, PointerEvents: core.PointerEventsNone, Style: at(x, y, 2, 2, core.Transform{})}
	}
	lines := []core.Node{core.View{Style: core.Style{Width: core.Pt(160), Height: core.Pt(60), FlexShrink: core.NoShrink},
		Children: []core.Node{line("alpha beta gamma"), line("delta epsilon zeta"), mark("from", 0, 9), mark("to", 156, 29)}}}
	var scroll core.Ref
	for _, c := range []struct {
		name  string
		area  func(core.View) core.Node
		ready func()
		// notMacOS marks what macOS gets wrong: https://github.com/nsgo-dev/nsgo/issues/6834.
		notMacOS bool
	}{
		{name: "plain", area: func(v core.View) core.Node {
			v.Style, v.Children = at(40, 40, 200, 60, core.Transform{}), lines
			return v
		}},
		{name: "scaled inside", notMacOS: true, area: func(v core.View) core.Node {
			v.Style = at(0, 0, 500, 400, core.Transform{})
			v.Children = []core.Node{core.View{Style: at(150, 100, 160, 60, core.Transform{Scale: 2}), Children: lines}}
			return v
		}},
		{name: "scaled around", notMacOS: true, area: func(v core.View) core.Node {
			v.Children = lines
			return core.View{Style: at(150, 100, 160, 60, core.Transform{Scale: 2}), Children: []core.Node{v}}
		}},
		{name: "turned inside", notMacOS: true, area: func(v core.View) core.Node {
			v.Style = at(0, 0, 500, 400, core.Transform{})
			v.Children = []core.Node{core.View{Style: at(150, 150, 160, 60, core.Transform{Rotate: 30}), Children: lines}}
			return v
		}},
		{name: "turned around", notMacOS: true, area: func(v core.View) core.Node {
			v.Children = lines
			return core.View{Style: at(150, 150, 160, 60, core.Transform{Rotate: 90}), Children: []core.Node{v}}
		}},
		{name: "zoomed", area: func(v core.View) core.Node {
			v.Children = lines
			return core.Scroll{Ref: &scroll, MinZoomScale: 1, MaxZoomScale: 3, Style: at(20, 20, 460, 300, core.Transform{}), Children: []core.Node{v}}
		}, ready: func() { scroll.ZoomTo(2.5, nil, false); scroll.ScrollTo(core.Point{}, false) }},
		{name: "zoomed inside", notMacOS: true, area: func(v core.View) core.Node {
			v.Style = at(0, 0, 500, 400, core.Transform{})
			v.Children = []core.Node{core.Scroll{Ref: &scroll, MinZoomScale: 1, MaxZoomScale: 3, Style: at(20, 20, 460, 300, core.Transform{}), Children: lines}}
			return v
		}, ready: func() { scroll.ZoomTo(2.5, nil, false); scroll.ScrollTo(core.Point{}, false) }},
		{name: "scaled in a scrolled view", area: func(v core.View) core.Node {
			v.Style = at(20, 20, 460, 300, core.Transform{})
			v.Children = []core.Node{core.Scroll{Ref: &scroll, Style: core.Style{FlexGrow: 1}, Children: []core.Node{
				core.View{Style: core.Style{Height: core.Pt(300), FlexShrink: core.NoShrink}},
				core.View{Style: core.Style{Margin: core.Edges{Left: 100}, Width: core.Pt(160), Height: core.Pt(60), FlexShrink: core.NoShrink, Transform: core.Transform{Scale: 1.5}}, Children: lines},
				core.View{Style: core.Style{Height: core.Pt(600), FlexShrink: core.NoShrink}},
			}}}
			return v
		}, ready: func() { scroll.ScrollTo(core.Point{Y: 200}, false) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.notMacOS && nsgotest.Target() == "macos" {
				t.Skip("macOS selects by the layout here")
			}
			app, last := startSelection(t, c.area)
			if c.ready != nil {
				app.Post(c.ready)
				app.Settle()
			}
			for _, w := range []struct {
				line, word string
				at         core.Points
			}{{"alpha beta gamma", "alpha", 0.1}, {"alpha beta gamma", "gamma", 0.9}, {"delta epsilon zeta", "epsilon", 0.5}} {
				p := core.Point{X: app.Find("text:"+w.line).Frame.Size.Width * w.at, Y: 10}
				app.PressAt("text:"+w.line, p)
				app.PressAt("text:"+w.line, p)
				app.Settle()
				if last.Text != w.word {
					t.Errorf("a double click on the drawn %q selected %q", w.word, last.Text)
				}
			}
			app.DragTo("id:from", "id:to")
			app.Settle()
			if want := "alpha beta gamma\ndelta epsilon zeta"; last.Text != want {
				t.Errorf("a drag over both lines selected %q", last.Text)
			}
		})
	}
}

// TestSelectionStartsFromWhatTakesPresses holds a press inside a selection area to what is under it until it drags past 10 points, which selects.
func TestSelectionStartsFromWhatTakesPresses(t *testing.T) {
	selectionTarget(t)
	pressed := map[string]int{}
	press := func(name string) func(core.PressEvent) { return func(core.PressEvent) { pressed[name]++ } }
	button := func(name string, disabled bool, children ...core.Node) core.View {
		v := core.View{TestID: name, Role: core.RoleButton, Style: core.Style{Width: core.Pt(80), Height: core.Pt(40), FlexShrink: core.NoShrink}, OnPress: press(name), Children: children}
		if disabled {
			v.Disabled = func() bool { return true }
		}
		return v
	}
	beside := core.Text{Content: "words beside it", Style: core.Style{FontSize: 16, FlexShrink: core.NoShrink}}
	outer := button("outer", false, button("inner", false))
	outer.Style = core.Style{Padding: core.All(10), FlexShrink: core.NoShrink}
	for _, c := range []struct {
		name, id string
		y        core.Points
		start    core.Node
		// presses is what a press presses, "" for nothing.
		presses string
	}{
		{"button", "id:button", 20, button("button", false), "button"},
		{"disabled button", "id:disabled", 20, button("disabled", true), ""},
		{"nested pressables", "id:inner", 20, outer, "inner"},
		{"link", "text:link", 10, core.Text{Style: core.Style{FontSize: 16, FlexShrink: core.NoShrink}, Spans: []core.Span{{Content: "link", OnPress: press("link")}, {Content: " here"}}}, "link"},
	} {
		t.Run(c.name, func(t *testing.T) {
			app, last := startSelection(t, func(v core.View) core.Node {
				v.Style = core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 20, Padding: core.All(40)}
				v.Children = []core.Node{c.start, beside}
				return v
			})
			for _, d := range []struct {
				by      core.Points
				selects bool
			}{{6, false}, {200, true}} {
				clear(pressed)
				*last = core.TextSelection{}
				app.DragAt(c.id, core.Point{X: 6, Y: c.y}, core.Point{X: d.by})
				app.Settle()
				want := map[string]int{}
				if !d.selects && c.presses != "" {
					want[c.presses] = 1
				}
				if !maps.Equal(pressed, want) {
					t.Errorf("a drag of %v points pressed %v, want %v", d.by, pressed, want)
				}
				if got := last.Text != ""; got != d.selects {
					t.Errorf("a drag of %v points selected %q", d.by, last.Text)
				}
			}
		})
	}
}
