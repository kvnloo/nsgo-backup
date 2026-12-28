package textview_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestTextViewFadeRestsWhileHidden counts the display frames a growing text asks for: one on a covered page or in a hidden view asks for none, and shows whole once it is back.
func TestTextViewFadeRestsWhileHidden(t *testing.T) {
	const words = 40
	for name, build := range map[string]func(cx *core.Scope, text core.Node, hide func() bool) core.Node{
		"covered page": func(cx *core.Scope, text core.Node, hide func() bool) core.Node {
			return core.Stack{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
				core.Screen{Children: []core.Node{text}},
				core.Show{When: hide, Then: func(*core.Scope) core.Node {
					return core.Screen{Children: []core.Node{core.Text{Content: "Files"}}}
				}},
			}}
		},
		"hidden view": func(cx *core.Scope, text core.Node, hide func() bool) core.Node {
			return core.View{Children: []core.Node{text}, StyleFunc: func() core.Style {
				if hide() {
					return core.Style{Display: core.DisplayNone}
				}
				return core.Style{}
			}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			clock := core.NewManualClock(time.Unix(0, 0))
			var posted []func()
			wanted := false
			root := core.NewRoot(core.RootOptions{Clock: clock, Post: func(fn func()) { posted = append(posted, fn) }, RequestFrame: func() { wanted = true }})
			defer root.Dispose()
			tree := core.NewTree(root, core.ApproxTextEngine{})
			// Without motion a page covers the one below at once; no platform ends its slide here.
			tree.SetEnvironment(core.Environment{ReduceMotion: true})
			tree.Resize(driver.Size{Width: 400, Height: 600}, driver.Geometry{})
			var md *core.Signal[string]
			var hide *core.Signal[bool]
			tree.Mount(func(cx *core.Scope) core.Node {
				md, hide = core.NewSignal(cx, "Hello"), core.NewSignal(cx, false)
				return build(cx, textview.TextView{MarkdownFunc: md.Get, FadeIn: 140 * time.Millisecond, Options: textview.Options{Streaming: true}}, hide.Get)
			})
			settle := func() {
				for {
					tree.Commit()
					if len(posted) == 0 {
						return
					}
					run := posted
					posted = nil
					for _, fn := range run {
						fn()
					}
				}
			}
			// frames runs the display for d and returns how many frames it was asked for.
			frames := func(d time.Duration) (n int) {
				for range d / driver.FrameInterval {
					clock.Advance(driver.FrameInterval)
					settle()
					if wanted {
						wanted = false
						n++
						root.RunFrame()
						settle()
					}
				}
				return n
			}
			write := func() (n int) {
				for range words {
					md.Update(func(s string) string { return s + " word" })
					settle()
					n += frames(50 * time.Millisecond)
				}
				return n
			}
			settle()
			frames(time.Second)
			if n := write(); n < words {
				t.Fatalf("a shown text asked for %d frames while %d words came in", n, words)
			}
			hide.Set(true)
			settle()
			frames(time.Second)
			if n := write(); n != 0 {
				t.Errorf("a hidden text asked for %d frames while %d words came in", n, words)
			}
			hide.Set(false)
			settle()
			frames(time.Second)
			if n := write(); n < words {
				t.Errorf("the text that shows again asked for %d frames while %d words came in", n, words)
			}
			// Hidden in the middle of a fade, the text rests at once.
			md.Update(func(s string) string { return s + " a few more words that fade in" })
			settle()
			hide.Set(true)
			settle()
			if n := frames(time.Second); n > 2 {
				t.Errorf("a text hidden while it faded asked for %d more frames", n)
			}
		})
	}
}
