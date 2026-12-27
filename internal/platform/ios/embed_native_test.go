//go:build ios && nsgotest

package ios

import (
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

var embedClasses = sync.OnceFunc(registerEmbedClasses)

// NSGoView's onStopped runs once when the app could not start, the host replacing the view in it, and neither for a failure the app outlives nor for a view the host stops or releases (https://github.com/nsgo-dev/nsgo/issues/6657).
func TestEmbeddedViewHearsTheAppStop(t *testing.T) {
	shown := func(cx *core.Scope) core.Node {
		cx.OnHostEvent("break", func(any) { panic("broken handler") })
		return core.Text{Content: "shown"}
	}
	for _, c := range []struct {
		name string
		app  engine.App
		// then is what the host does once the app has started, on the main thread.
		then func(view objc.ID)
		want []string
	}{
		{"the app cannot start", func(*core.Scope) core.Node { panic("broken start") }, nil, []string{"error broken start", "stopped broken start"}},
		{"a handler panics", shown, func(view objc.ID) {
			view.Send(sel("send:data:"), apple.NSString("break"), objc.ID(0))
		}, []string{"error broken handler"}},
		{"the host stops the view", shown, func(view objc.ID) { view.Send(sel("stop")) }, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			var heard []string // the main thread's
			var view, window objc.ID
			released := false
			release := func() {
				if !released {
					released = true
					view.Send(sel("removeFromSuperview"))
					view.Send(selRelease)
				}
			}
			hear := func(kind string, then func()) objc.ID {
				block := objcblock.New(func(_ objc.Block, message objc.ID) {
					line, _, _ := strings.Cut(strings.TrimPrefix(apple.GoString(message), "panic: "), "\n")
					heard = append(heard, kind+" "+line)
					if then != nil {
						then()
					}
				})
				t.Cleanup(func() { onMainSync(block.Release) })
				return objc.ID(block)
			}
			app, opts := embedApp, embedOpts
			t.Cleanup(func() {
				onMainSync(func() {
					release()
					window.Send(selRelease)
					embedApp, embedOpts = app, opts
				})
			})
			onMainSync(func() {
				if classView == 0 {
					loadUIKit()
				}
				embedClasses()
				embedApp, embedOpts = c.app, Options{ID: "dev.nsgo.embedtest"}
				window = objc.ID(apple.Class("UIWindow")).Send(selAlloc).Send(selInitWithFrame, apple.Rect(0, 0, 390, 844))
				view = objc.ID(apple.Class("NSGoView")).Send(selAlloc).Send(selInitWithFrame, apple.Rect(0, 0, 390, 844))
				view.Send(sel("setOnError:"), hear("error", nil))
				view.Send(sel("setOnStopped:"), hear("stopped", release))
				window.Send(selAddSubview, view)
			})
			settle := func() {
				// The engine's reports reach the main thread after it.
				for range 20 {
					time.Sleep(20 * time.Millisecond)
					onMainSync(func() {})
				}
			}
			settle()
			if c.then != nil {
				onMainSync(func() { c.then(view) })
				settle()
			}
			onMainSync(release)
			settle()
			var got []string
			onMainSync(func() { got = slices.Clone(heard) })
			if !slices.Equal(got, c.want) {
				t.Errorf("the host heard %q, want %q", got, c.want)
			}
		})
	}
}
