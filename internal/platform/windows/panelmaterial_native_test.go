//go:build windows

package windows

import (
	"os"
	"strconv"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// clickToFront clicks the window's left edge with the system's mouse, since the foreground lock of a desktop no one is using refuses SetForegroundWindow from an app without input.
func clickToFront(t *testing.T, app, hwnd uintptr) {
	t.Helper()
	const leftDown, leftUp = 0x2, 0x4
	var before point
	getCursorPos.Call(uintptr(unsafe.Pointer(&before)))
	at := point{20, 300}
	onMain(t, app, func(*window) { clientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&at))) })
	setCursorPos.Call(uintptr(at.X), uintptr(at.Y))
	mouseEvent.Call(leftDown, 0, 0, 0, 0)
	mouseEvent.Call(leftUp, 0, 0, 0, 0)
	time.Sleep(200 * time.Millisecond)
	setCursorPos.Call(uintptr(before.X), uintptr(before.Y))
	if !takeForeground(hwnd) {
		t.Skip("the window cannot take the foreground here")
	}
}

// TestFramedPanelsShowTheirMaterial opens panels over a magenta window and reads them from the screen: one at an exact frame, set when it opens, before it shows or between two shows, has the live backdrop a panel at the default spot has, on each show, and keeps its frame. DWM left them at Acrylic's opaque fallback gray (#6504).
func TestFramedPanelsShowTheirMaterial(t *testing.T) {
	if testing.Short() {
		t.Skip("opens windows")
	}
	if !systemBackdrops() || !compositionAvailable() {
		t.Skip("no system backdrops on this Windows")
	}
	if !sessionActive() {
		t.Skip("reading the screen needs an interactive Windows desktop")
	}
	scopes := make(chan *core.Scope, 1)
	title := "nsgo-native-panel-material-" + strconv.Itoa(os.Getpid())
	app := startAppWith(t, core.AppRoot(func(cx *core.Scope) {
		cx.SetShutdownMode(core.ShutdownOnExplicit)
		cx.OpenWindow(core.WindowOptions{Title: title, Width: 900, Height: 600}, func(*core.Scope) core.Node {
			return core.View{Style: core.Style{FlexGrow: 1, Background: driver.RGB(0xff00ff)}}
		})
		scopes <- cx
	}), Options{Title: title + "-app", Width: 120, Height: 80, Hidden: true})
	root := waitForWindow(t, title, nil)
	cx := <-scopes
	if got, ok := waitForPixel(t, root, 20, 300, 0xff00ff, 5*time.Second); !ok {
		t.Skipf("the screen shows #%06x where the magenta window is", got)
	}
	clickToFront(t, app, root)
	// Panels are placed over the window, whose monitor may have any scale.
	var over driver.WindowFrame
	onMain(t, app, func(w *window) { over = w.windowFrame() })
	frame := core.WindowFrame{X: over.X + 200, Y: over.Y + 150, Width: 420, Height: 300, Move: true}

	type color struct{ r, g, b int }
	near := func(a, b color) bool {
		return max(a.r-b.r, b.r-a.r, a.g-b.g, b.g-a.g, a.b-b.b, b.b-a.b) <= 24
	}
	magenta := func(c color) bool { return min(c.r, c.b)-c.g > 60 }

	// shows opens a panel, shows it twice and returns the color of its middle once settled on each show.
	shows := func(t *testing.T, material core.WindowMaterial, atOpen, beforeShow, betweenShows bool) (colors [2]color) {
		t.Helper()
		opts := core.PanelOptions{Width: 420, Height: 300, Material: material}
		if atOpen {
			opts.Frame = frame
		}
		opened := make(chan *core.Window, 1)
		cx.Post(func() {
			opened <- cx.OpenPanel(opts, func(*core.Scope) core.Node { return core.View{Style: core.Style{FlexGrow: 1}} })
		})
		p := <-opened
		defer func() {
			cx.Post(p.Close)
			for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
				open := false
				onMain(t, app, func(*window) {
					for _, w := range windows {
						open = open || w.kind == driver.SurfacePanel
					}
				})
				if !open {
					return
				}
				if time.Now().After(deadline) {
					t.Error("the panel did not close")
					return
				}
			}
		}()
		if beforeShow {
			cx.Post(func() { p.SetFrame(frame) })
		}
		for i := range colors {
			cx.Post(func() {
				p.Show()
				p.Focus()
			})
			var hwnd uintptr
			waitPanel := func(visible bool) {
				t.Helper()
				for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
					done := false
					onMain(t, app, func(*window) {
						for h, w := range windows {
							if w.kind == driver.SurfacePanel && !w.destroying && w.root != 0 {
								shown, _, _ := isWindowVisible.Call(h)
								hwnd, done = h, (shown != 0) == visible
							}
						}
					})
					if done {
						return
					}
					if time.Now().After(deadline) {
						t.Fatalf("the panel's visibility did not become %t", visible)
					}
				}
			}
			waitPanel(true)
			// DWM draws an inactive window's Acrylic opaque.
			if !takeForeground(hwnd) {
				t.Skip("the panel cannot take the foreground here")
			}
			// Past DWM's fade from the fallback color to the live backdrop.
			time.Sleep(1500 * time.Millisecond)
			pix, w, h, ok := screenPixels(hwnd)
			if !ok {
				t.Skip("the screen cannot be read")
			}
			at := (int(h/2)*int(w) + int(w/2)) * 4
			colors[i] = color{int(pix[at+2]), int(pix[at+1]), int(pix[at])}
			if atOpen || beforeShow || betweenShows && i == 1 {
				onMain(t, app, func(*window) {
					placement, ok := placementForFrame(frame)
					if !ok {
						t.Error("the frame is on no monitor")
						return
					}
					x, y := placement.pixel(frame.X, frame.Y)
					want := rect{x, y, x + placement.px(frame.Width), y + placement.px(frame.Height)}
					var got rect
					getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&got)))
					if got != want {
						t.Errorf("show %d: the panel is at %+v, want %+v", i+1, got, want)
					}
				})
			}
			if i == 0 {
				if betweenShows {
					cx.Post(func() { p.SetFrame(frame) })
				}
				cx.Post(p.Hide)
				waitPanel(false)
			}
		}
		return colors
	}

	for _, m := range []struct {
		name     string
		material core.WindowMaterial
	}{
		{"Popover", core.WindowMaterialPopover},
		{"Mica", core.WindowMaterialMica},
		{"Tabbed", core.WindowMaterialTabbed},
	} {
		t.Run(m.name, func(t *testing.T) {
			bare := shows(t, m.material, false, false, false)
			t.Logf("default spot: %v", bare)
			if m.material == core.WindowMaterialPopover && !(magenta(bare[0]) && magenta(bare[1])) {
				t.Skip("DWM draws no live Acrylic here, as with transparency effects off or on a virtual machine's basic display adapter")
			}
			for _, c := range []struct {
				name                             string
				atOpen, beforeShow, betweenShows bool
			}{
				{"PanelOptions.Frame", true, false, false},
				{"SetFrame before Show", false, true, false},
				{"SetFrame between shows", false, false, true},
			} {
				got := shows(t, m.material, c.atOpen, c.beforeShow, c.betweenShows)
				t.Logf("%s: %v", c.name, got)
				for i := range got {
					if !near(got[i], bare[i]) {
						t.Errorf("%s, show %d: the panel's middle is %v, want the live backdrop %v", c.name, i+1, got[i], bare[i])
					}
				}
			}
		})
	}
}

const placedSubclassID = 0x4E535056 // NSPV

// placedShowing counts the times SetWindowPos gave a subclassed panel both a position and a size, on the window thread.
var placedShowing int

var placedSubclass = syscall.NewCallback(func(hwnd, message, wParam, lParam, _, _ uintptr) uintptr {
	const wmWindowPosChanging = 0x46
	if message == wmWindowPosChanging {
		// WINDOWPOS: two handles, x, y, cx and cy, then the flags.
		if flags := *(*uint32)(unsafe.Add(*(*unsafe.Pointer)(unsafe.Pointer(&lParam)), 32)); flags&(swpNoMove|swpNoSize) == 0 {
			placedShowing++
		}
	}
	result, _, _ := defSubclassProc.Call(hwnd, message, wParam, lParam)
	return result
})

// TestFramedPanelsArePlacedOnEachShow shows a panel at the default spot, then at an exact frame: each show, and each move to the front, places it with SetWindowPos, which live system backdrops need (#6504), and leaves the frame as it was.
func TestFramedPanelsArePlacedOnEachShow(t *testing.T) {
	root, panel, _ := openNativeFramePanel(t, core.PanelDock{}, func(*core.Scope) core.Node { return core.View{} })
	onMain(t, root, func(*window) {
		if ok, _, err := setWindowSubclass.Call(panel.hwnd, placedSubclass, placedSubclassID, 0); ok == 0 {
			t.Errorf("SetWindowSubclass: %v", err)
			return
		}
		defer removeWindowSubclass.Call(panel.hwnd, placedSubclass, placedSubclassID)
		check := func(what string, action driver.WindowAction) {
			t.Helper()
			before := nativePanelRect(t, panel)
			placedShowing = 0
			panel.windowCommand(&driver.WindowCommand{Action: action})
			if placedShowing == 0 {
				t.Errorf("%s: SetWindowPos did not place the panel", what)
			}
			if got := nativePanelRect(t, panel); panel.panelFramed && got != before {
				t.Errorf("%s: the panel moved from %+v to %+v", what, before, got)
			}
		}
		hide := func() { panel.windowCommand(&driver.WindowCommand{Action: driver.WindowHide}) }
		hide()
		check("shown at the default spot", driver.WindowShow)
		panel.windowCommand(&driver.WindowCommand{Action: driver.WindowSetFrame, Frame: driver.WindowFrame{X: 40, Y: 50, Width: 170, Height: 110, Move: true}})
		for range 2 {
			hide()
			check("shown at a frame", driver.WindowShow)
		}
		hide()
		check("fronted at a frame", driver.WindowOrderFront)
	})
}
