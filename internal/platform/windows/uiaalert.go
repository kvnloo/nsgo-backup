//go:build windows

package windows

import (
	"slices"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// The alert showing in the UI Automation tree. No view draws it, so its providers stand for the alert and a part of it: part 0 is the dialog, the root's only child while it shows, and its message, text field and buttons are inside. They go with the alert: a client that holds one hears that it is gone, not what the next alert says.

const (
	alertMessagePart = 1
	alertFieldPart   = 2
	alertButtonPart  = 3 // the first button's, the others' after it
)

// alertElement returns the provider of the alert showing's part, made once.
func (w *window) alertElement(part int) *uiaElement {
	s := w.alert
	if s.uia == nil {
		s.uia = make([]*uiaElement, alertButtonPart+len(s.labels))
	}
	if s.uia[part] == nil {
		e := &uiaElement{w: w, alert: s, part: part}
		e.setVtbls()
		s.uia[part] = e
	}
	return s.uia[part]
}

// alertButton returns the index of the button e stands for, -1 for none.
func (e *uiaElement) alertButton() int { return max(e.part-alertButtonPart, -1) }

// alertSpec returns what element e of an alert exposes.
func (e *uiaElement) alertSpec() uiaSpec {
	s := e.alert
	spec := uiaSpec{enabled: true, toggle: -1}
	switch i := e.alertButton(); {
	case i >= 0:
		spec.control, spec.name = ctButton, s.labels[i]
		spec.enabled = !s.disabled(i)
		spec.invoke, spec.focusable, spec.focused = true, spec.enabled, i == s.focus
	case e.part == alertFieldPart:
		spec.control, spec.name = ctEdit, s.alertFieldName()
		spec.focusable, spec.focused, spec.password = true, s.focus < 0, s.config.Input.Secure
	case e.part == alertMessagePart:
		spec.control, spec.name = ctText, s.config.Message
	default:
		// A dialog without a title is named by what it says.
		spec.control, spec.name, spec.dialog = ctWindow, s.config.Title, true
		if spec.name == "" {
			spec.name = s.config.Message
		}
	}
	return spec
}

// alertChildren returns the elements inside element e of an alert, as they are read: the dialog's message, its field, then its buttons.
func (e *uiaElement) alertChildren() []*uiaElement {
	if e.part != 0 {
		return nil
	}
	var out []*uiaElement
	if e.alert.config.Message != "" {
		out = append(out, e.w.alertElement(alertMessagePart))
	}
	if e.alert.field != nil {
		out = append(out, e.w.alertElement(alertFieldPart))
	}
	for i := range e.alert.labels {
		out = append(out, e.w.alertElement(alertButtonPart+i))
	}
	return out
}

// alertBounds returns the box of element e of an alert in the surface, laid out for its size now, which no frame may have drawn yet.
func (e *uiaElement) alertBounds() driver.Bounds {
	s, w := e.alert, e.w
	s.layout(w.clientSize(), w.rtl)
	r := s.card
	if i := e.alertButton(); i >= 0 {
		r = s.buttons[i]
	} else if e.part == alertFieldPart {
		r = s.fieldBox
	} else if e.part == alertMessagePart {
		top := s.messageTop()
		r = rectF{s.card.left + alertPad, top, s.card.right - alertPad, top + s.messageShown}
	}
	return driver.Bounds{Origin: driver.Point{X: driver.Points(r.left), Y: driver.Points(r.top)},
		Size: driver.Size{Width: driver.Points(r.right - r.left), Height: driver.Points(r.bottom - r.top)}}
}

// alertFromPoint returns the innermost element of the alert showing at p, in the surface, or nil on the scrim around it.
func (w *window) alertFromPoint(p driver.Point) *uiaElement {
	dialog := w.alertElement(0)
	for _, e := range append(dialog.alertChildren(), dialog) {
		if e.alertBounds().Contains(p) {
			return e
		}
	}
	return nil
}

// pressAlertButton answers the alert with the button e stands for, as a click on it does. The answer waits for a message of its own: Invoke must return at once, and answering disconnects the provider it was called on.
func (e *uiaElement) pressAlertButton() {
	w, s, i := e.w, e.alert, e.alertButton()
	w.post(func() {
		if w.alert == s {
			w.chooseAlert(i)
		}
	})
}

// alertButtonEnabled tells clients the alert's button at index i went on or off with its field's text.
func (w *window) alertButtonEnabled(i int, on bool) {
	if w.alert.uia != nil && uiaListening() {
		if e := w.alert.uia[alertButtonPart+i]; e != nil {
			var was, now variant
			was.setBool(!on)
			now.setBool(on)
			e.raise(propIsEnabled, &was, &now)
		}
	}
}

// alertFocusChanged tells clients the focus is on the alert's focused button, or its field.
func (w *window) alertFocusChanged() {
	if uiaListening() {
		e := w.alertElement(w.alert.focusPart())
		uiaRaiseAutomationEvent.Call(uintptr(unsafe.Pointer(&e.simple)), eventFocusChanged)
	}
}

// focusPart is the part with the keys: a button, or the field.
func (s *shownAlert) focusPart() int {
	if s.focus < 0 {
		return alertFieldPart
	}
	return alertButtonPart + s.focus
}

// alertAccessShown puts the alert that shows in the tree instead of the views, with the focus on its field or button.
func (w *window) alertAccessShown() {
	w.uiaChildren = nil
	w.structureChanged()
	w.alertFocusChanged()
}

// alertAccessClosed takes alert s, which was answered, out of the tree, which has the views again.
func (w *window) alertAccessClosed(s *shownAlert) {
	w.uiaChildren = nil
	s.forgetElements()
	w.structureChanged()
}

// alertFocusReturned tells clients which element has the focus once an alert closed: the canvas part or view that kept it under the alert.
func (w *window) alertFocusReturned() {
	if v := w.view(w.axFocusView); v != nil && w.axFocusPart > 0 {
		w.focusCanvasNode(v, w.axFocusNodeID)
		return
	}
	w.uiaFocusChanged(w.focusedView())
}

// forgetElements disconnects the alert's providers, the dialog's last, as forgetParts does a view's.
func (s *shownAlert) forgetElements() {
	for _, e := range slices.Backward(s.uia) {
		if e != nil {
			e.disconnected.Store(true)
			disconnectUIAProvider(e)
		}
	}
	s.uia = nil
}
