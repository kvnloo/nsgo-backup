//go:build windows

package windows

import (
	"fmt"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// waitForIME waits until the window lets keys through to its input method, before which Windows ends a composition by itself.
func waitForIME(t *testing.T, hwnd uintptr) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
		var waiting bool
		onMain(t, hwnd, func(w *window) { waiting = imeSwitch.w == w })
		if !waiting {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the keys still wait for the input method")
		}
	}
}

// TestKeysWaitForTheInputMethod checks that keys stay in the queue, and other messages do not, while an input method switches on, until it tells that it is on or the limit passes.
func TestKeysWaitForTheInputMethod(t *testing.T) {
	const other = 0x0400 + 77 // WM_USER
	for _, settled := range []bool{true, false} {
		t.Run(fmt.Sprintf("settled=%v", settled), func(t *testing.T) {
			hwnd := startApp(t, "nsgo-ime-queue", func(*core.Scope) core.Node { return core.View{} }, 200, 80)
			onMain(t, hwnd, func(w *window) {
				var m msg
				own := func(*window) bool { return true }
				// next is the next of the messages posted below.
				next := func() uint32 {
					for nextMessage(&m, own) > 0 {
						if m.Hwnd == hwnd && (m.Message == wmKeyDown || m.Message == other) {
							return m.Message
						}
						dispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
					}
					return 0
				}
				limit := 100 * time.Millisecond
				if settled {
					limit = time.Minute
				}
				start := time.Now()
				imeSwitch.w, imeSwitch.until = w, start.Add(limit)
				defer w.imeSettled()
				postMessageW.Call(hwnd, wmKeyDown, 'N', 0x00310001)
				postMessageW.Call(hwnd, other, 0, 0)
				if got := next(); got != other {
					t.Fatalf("first message = %#x, want the one that is no key", got)
				}
				if settled {
					user32.NewProc("SendMessageW").Call(hwnd, uintptr(wmImeNotify), imnSetOpenStatus, 0)
				}
				if got := next(); got != wmKeyDown {
					t.Fatalf("second message = %#x, want the key", got)
				}
				if waited := time.Since(start); !settled && waited < limit {
					t.Errorf("the key waited %v, want %v", waited, limit)
				}
			})
		})
	}
}

// TestInputMethodComposesFromTheFirstKey types two letters right after a field took the focus from nothing, and with nothing focused into FocusOnTyping's field, with the input method the desktop has on, and checks that it composes both rather than leave the first a letter.
func TestInputMethodComposesFromTheFirstKey(t *testing.T) {
	if testing.Short() {
		t.Skip("types with the keyboard")
	}
	if !hasVisibleDesktop() || !richEditAvailable() {
		t.Skip("needs a visible desktop and RichEdit")
	}
	for _, by := range []string{"focus", "typing"} {
		t.Run(by, func(t *testing.T) {
			title := "nsgo-ime-" + by
			hwnd := startApp(t, title, func(cx *core.Scope) core.Node {
				events := core.NewSignal(cx, "")
				add := func(event string) { events.Update(func(old string) string { return old + "|" + event }) }
				cx.Effect(func() { cx.SetTitle(title + events.Get()) })
				ref := new(core.Ref)
				if by == "typing" {
					cx.FocusOnTyping(ref)
				}
				return core.View{Children: []core.Node{
					core.Input{Ref: ref, TestID: "field", Style: core.Style{Width: driver.Pt(300), Height: driver.Pt(30)},
						OnChange: func(string) { add("change") },
						OnCompositionChange: func(c core.Composition) {
							if c.Composing {
								add("compose")
							} else {
								add("end")
							}
						}},
				}}
			}, 320, 80)
			setForegroundWindow.Call(hwnd)
			time.Sleep(500 * time.Millisecond) // the window's own activation is over
			if front, _, _ := getForegroundWindow.Call(); front != hwnd {
				t.Skip("the window is not in front")
			}
			var ime uintptr
			onMain(t, hwnd, func(*window) {
				layout, _, _ := activeKeyboardLayout.Call(0)
				ime, _, _ = immIsIME.Call(layout)
			})
			if ime == 0 {
				t.Skip("no input method")
			}
			if by == "focus" {
				onMain(t, hwnd, func(w *window) {
					for _, v := range w.views {
						if v != nil && v.field != nil {
							w.setFocus(v.field)
						}
					}
				})
			}
			tapKeys(30*time.Millisecond, 'N', 'I')
			time.Sleep(300 * time.Millisecond)
			got := strings.TrimPrefix(windowText(hwnd), title)
			var native bool
			onMain(t, hwnd, func(w *window) {
				w.withContext(func(himc uintptr) {
					var conversion, sentence uint32
					imm32.NewProc("ImmGetConversionStatus").Call(himc, uintptr(unsafe.Pointer(&conversion)), uintptr(unsafe.Pointer(&sentence)))
					open, _, _ := imm32.NewProc("ImmGetOpenStatus").Call(himc)
					native = open != 0 && conversion&1 != 0 // IME_CMODE_NATIVE
				})
			})
			tapKeys(0, vkEscape) // drops what is composed
			if !native {
				t.Skip("the input method types Latin letters")
			}
			if !strings.HasPrefix(got, "|compose") || strings.Contains(got, "change") {
				t.Fatalf("typing two letters gave %q, want one composition still open", got)
			}
		})
	}
}

// tapKeys presses and lets go each key, gap apart, as the keyboard does.
func tapKeys(gap time.Duration, keys ...uintptr) {
	const keyUp = 0x2 // KEYEVENTF_KEYUP
	for i, vk := range keys {
		if i > 0 {
			time.Sleep(gap)
		}
		scan, _, _ := user32.NewProc("MapVirtualKeyW").Call(vk, 0)
		keybdEvent.Call(vk, scan, 0, 0)
		keybdEvent.Call(vk, scan, keyUp, 0)
	}
}

// TestFocusOnTypingLeavesShortcutsTheirKeys posts two letters with nothing focused and checks that the one a shortcut takes runs it once and leaves the focus, and the other goes into FocusOnTyping's field, once.
func TestFocusOnTypingLeavesShortcutsTheirKeys(t *testing.T) {
	if !richEditAvailable() {
		t.Skip("no RichEdit")
	}
	const title = "nsgo-typing-shortcut"
	hwnd := startApp(t, title, func(cx *core.Scope) core.Node {
		events := core.NewSignal(cx, "")
		add := func(event string) { events.Update(func(old string) string { return old + "|" + event }) }
		cx.Effect(func() { cx.SetTitle(title + events.Get()) })
		cx.OnKey("n", func() { add("n") })
		ref := new(core.Ref)
		cx.FocusOnTyping(ref)
		return core.Input{Ref: ref, Style: core.Style{Width: driver.Pt(300), Height: driver.Pt(30)},
			OnFocus: func() { add("focus") }, OnChange: func(v string) { add(v) }}
	}, 320, 80)
	postMessageW.Call(hwnd, wmKeyDown, 'N', 0x00310001)
	waitForTitle(t, hwnd, title+"|n", 5*time.Second)
	postMessageW.Call(hwnd, wmKeyDown, 'X', 0x002d0001)
	waitForTitle(t, hwnd, title+"|n|focus|x", 5*time.Second)
}
