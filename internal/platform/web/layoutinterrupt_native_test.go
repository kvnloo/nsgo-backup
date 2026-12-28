//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// layoutProbe opens a surface in a page and returns a way to mount items in it.
func layoutProbe(t *testing.T) (*surface, func(la *driver.LayoutAnimation, items ...driver.MountItem)) {
	t.Helper()
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-layout")
	setStyle(mount, map[string]string{"width": "600px", "height": "400px"})
	doc.Get("body").Call("appendChild", mount)
	s := open(func(*core.Scope) core.Node { return core.View{Style: core.Style{Height: core.Pt(300)}} }, Options{Mount: "#nsgo-layout"}, nil)
	t.Cleanup(func() { s.engine.Close(); mount.Call("remove") })
	for deadline := time.Now().Add(5 * time.Second); s.root == nil; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("no root")
		}
	}
	return s, func(la *driver.LayoutAnimation, items ...driver.MountItem) {
		s.mount(&driver.MountBatch{LayoutAnimation: la, Items: items})
	}
}

// TestPlainFrameEndsLayoutAnimation checks that a frame without a transition places a view at once, whatever animation moves it.
func TestPlainFrameEndsLayoutAnimation(t *testing.T) {
	s, mount := layoutProbe(t)
	frame := func(id driver.NodeID, x driver.Points) driver.MountItem {
		return driver.MountItem{Kind: driver.ItemFrame, ID: id, Frame: driver.Bounds{Origin: driver.Point{X: x}, Size: driver.Size{Width: 50, Height: 50}}}
	}
	for i, curve := range []driver.LayoutCurve{driver.LayoutLinear, driver.LayoutSpring} {
		id := driver.NodeID(1000 + i)
		mount(nil, driver.MountItem{Kind: driver.ItemCreate, ID: id, View: driver.KindView}, driver.MountItem{Kind: driver.ItemInsert, ID: id, Parent: s.root.id}, frame(id, 0))
		mount(&driver.LayoutAnimation{Update: &driver.LayoutTransition{Duration: 5 * time.Second, Curve: curve}}, frame(id, 200))
		time.Sleep(50 * time.Millisecond)
		mount(nil, frame(id, 400))
		for range 2 {
			if x := s.computedBounds(s.view(id)).Origin.X; x != 400 {
				t.Errorf("curve %v: the view shows at %v after a plain frame to 400", curve, x)
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
}

// TestFrameContinuesLayoutAnimation checks that a frame that continues an animation turns it, so a view below one that grows stays against it when it gets another place on the way.
func TestFrameContinuesLayoutAnimation(t *testing.T) {
	s, mount := layoutProbe(t)
	frame := func(id driver.NodeID, y, height driver.Points, payload any) driver.MountItem {
		return driver.MountItem{Kind: driver.ItemFrame, ID: id, Payload: payload, Frame: driver.Bounds{Origin: driver.Point{Y: y}, Size: driver.Size{Width: 50, Height: height}}}
	}
	for i, tr := range []driver.LayoutTransition{
		{Curve: driver.LayoutLinear, Duration: 600 * time.Millisecond},
		{Curve: driver.LayoutEaseInEaseOut, Duration: 600 * time.Millisecond},
		{Curve: driver.LayoutBezier, Bezier: driver.Curve{X1: 0.3, Y1: 1.6, X2: 0.6, Y2: 1}, Duration: 600 * time.Millisecond},
		{Curve: driver.LayoutSpring, Response: 400 * time.Millisecond, DampingRatio: 1},
	} {
		a, b, c := driver.NodeID(2000+3*i), driver.NodeID(2001+3*i), driver.NodeID(2002+3*i)
		for _, id := range []driver.NodeID{a, b, c} {
			mount(nil, driver.MountItem{Kind: driver.ItemCreate, ID: id, View: driver.KindView}, driver.MountItem{Kind: driver.ItemInsert, ID: id, Parent: s.root.id})
		}
		mount(nil, frame(a, 0, 100, nil), frame(b, 100, 50, nil), frame(c, 150, 50, nil))
		mount(&driver.LayoutAnimation{Update: &tr}, frame(a, 0, 200, nil), frame(b, 200, 50, nil), frame(c, 250, 50, nil))
		// Each spring starts on the clock as its view is mounted, so two run apart by a fraction of a millisecond.
		flush := func(when string) {
			t.Helper()
			at, below, last := s.computedBounds(s.view(a)), s.computedBounds(s.view(b)), s.computedBounds(s.view(c))
			if gap := below.Origin.Y - at.Size.Height; gap > 0.5 || gap < -0.5 {
				t.Errorf("curve %v, %s: a gap of %v below a", tr.Curve, when, gap)
			}
			if gap := last.Origin.Y - below.Origin.Y - below.Size.Height; gap > 0.5 || gap < -0.5 {
				t.Errorf("curve %v, %s: a gap of %v below b", tr.Curve, when, gap)
			}
		}
		time.Sleep(200 * time.Millisecond)
		before := s.computedBounds(s.view(c)).Origin.Y
		mount(nil, frame(b, 200, 80, driver.LayoutContinue{}), frame(c, 280, 50, driver.LayoutContinue{}))
		flush("as the frames come")
		if after := s.computedBounds(s.view(c)).Origin.Y; tr.Curve != driver.LayoutBezier && (after < before-1 || after > before+40) {
			t.Errorf("curve %v: c jumps from %v to %v", tr.Curve, before, after)
		}
		for range 8 {
			time.Sleep(40 * time.Millisecond)
			flush("on the way")
		}
		time.Sleep(700 * time.Millisecond)
		if y := s.computedBounds(s.view(c)).Origin.Y; y != 280 {
			t.Errorf("curve %v: c ends at %v, want 280", tr.Curve, y)
		}
	}
}
