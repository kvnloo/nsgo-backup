//go:build windows

package windows

import (
	"time"
	"unsafe"
)

// The keys right after a focus. The first time a window with the input method detached gets it back (updateIME), Windows opens the input method some time after ImmAssociateContextEx, on messages it posts to the thread, and until then loses what is typed: it ends a composition a key has started, keeping its letter, and lets a key that types into a field through as a plain letter. So the message loop (nextMessage) leaves the keys in the queue until the input method is open. FocusOnTyping's key too stays there until its field has the focus, as Windows' own input methods take a key only as it leaves the queue, never one offered later (#6737).

const (
	imnSetOpenStatus = 8 // IMN_SETOPENSTATUS

	pmRemove   = 0x0001
	wmKeyFirst = 0x0100
	wmKeyLast  = 0x0109

	// imeSwitchLimit bounds how long the keys wait, as an input method the user keeps closed never tells. Microsoft Pinyin took 23 to 76 ms.
	imeSwitchLimit = 150 * time.Millisecond

	qsAllButKeys = 0x04ff &^ 0x0001 // QS_ALLINPUT without QS_KEY
)

var (
	immGetOpenStatus            = imm32.NewProc("ImmGetOpenStatus")
	immIsIME                    = imm32.NewProc("ImmIsIME")
	msgWaitForMultipleObjectsEx = user32.NewProc("MsgWaitForMultipleObjectsEx")
	waitMessage                 = user32.NewProc("WaitMessage")
)

// imeSwitch is the window whose input method Windows is opening.
var imeSwitch struct {
	w     *window // nil when none is
	until time.Time
}

// awaitIME makes the keys wait until Windows has opened w's input method, if w has the keyboard and its layout is an input method's, not open yet. One that stayed closed the last time is not waited for again.
func (w *window) awaitIME() {
	layout, _, _ := activeKeyboardLayout.Call(0)
	if is, _, _ := immIsIME.Call(layout); is == 0 || w.imeClosed {
		return
	}
	var open uintptr
	w.withContext(func(himc uintptr) { open, _, _ = immGetOpenStatus.Call(himc) })
	if focus, _, _ := getFocus.Call(); open == 0 && focus == w.hwnd {
		imeSwitch.w, imeSwitch.until = w, time.Now().Add(imeSwitchLimit)
	}
}

// imeSettled lets the keys go on, as w's input method is open, or w has none now.
func (w *window) imeSettled() {
	if imeSwitch.w == w {
		imeSwitch.w = nil
	}
}

// nextMessage is GetMessageW, which leaves the keys in the queue while an input method opens and gives a key that types into FocusOnTyping's field the focus there first.
func nextMessage(m *msg, own func(t *window) bool) int32 {
	for {
		if imeSwitch.w != nil {
			if peekMessage(m, 0, wmKeyFirst-1, pmRemove) || peekMessage(m, wmKeyLast+1, 0xffffffff, pmRemove) {
				if m.Message == wmQuit {
					return 0
				}
				return 1
			}
			// Those peeks may have brought the notice that it is open.
			if imeSwitch.w == nil {
				continue
			}
			if left := time.Until(imeSwitch.until); left > 0 {
				msgWaitForMultipleObjectsEx.Call(0, 0, uintptr(left/time.Millisecond)+1, qsAllButKeys, 0)
				continue
			}
			imeSwitch.w.imeClosed = true
			imeSwitch.w = nil
		}
		if !anyTyping() {
			break
		}
		if !peekMessage(m, 0, 0, pmNoRemove) {
			waitMessage.Call()
			continue
		}
		if t := windows[m.Hwnd]; t == nil || !own(t) || !t.typeInto(m) {
			break
		}
	}
	r, _, _ := getMessageW.Call(uintptr(unsafe.Pointer(m)), 0, 0, 0)
	return int32(r)
}

func peekMessage(m *msg, first, last, flags uintptr) bool {
	r, _, _ := peekMessageW.Call(uintptr(unsafe.Pointer(m)), 0, first, last, flags)
	return r != 0
}

// anyTyping reports whether a window has a field that takes typed text.
func anyTyping() bool {
	for _, w := range windows {
		if w.typing != 0 {
			return true
		}
	}
	return false
}

// typeInto focuses FocusOnTyping's field for a key still in the queue that types into it, so the key leaves the queue as the field's, and reports whether it did. A key a shortcut takes is left to serveMessage.
func (w *window) typeInto(m *msg) bool {
	if m.Message != wmKeyDown || m.WParam == processKey || activePreview != nil || w.ignoreTestInput(m.Message) || w.shortcutTakes(m.WParam, m.LParam) {
		return false
	}
	v := w.typingField(m.WParam, m.LParam)
	if v == nil {
		return false
	}
	// What serveMessage does with the key before FocusOnTyping, while nothing has the focus yet: with no view to hear it, keyDown only reports it to a surface that asked for held keys.
	w.reportModality(m.Message, m.WParam, m.LParam)
	w.keyDown(m.WParam, m.LParam)
	w.typed = *m
	w.setFocus(v.field)
	return true
}

// typedInto reports whether m is the key typeInto focused the field for. An input method may have replaced its virtual key since.
func (w *window) typedInto(m *msg) bool {
	return m.Message == wmKeyDown && w.typed.Message == wmKeyDown && w.typed.Time == m.Time && w.typed.LParam == m.LParam
}
