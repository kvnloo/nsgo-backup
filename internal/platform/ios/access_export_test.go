//go:build ios && !tvos && nsgotest

package ios

import (
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// ViewAccessibilityForTest reads a view's native label and reports whether the
// view is an accessibility element that none of its ancestors flatten or hide,
// and that no view beside them keeps VoiceOver from.
func ViewAccessibilityForTest(testID string) (label string, exposed, ok bool) {
	onMainSync(func() {
		for _, v := range runner.views {
			if v == nil || v.viewProps().TestID != testID {
				continue
			}
			ok = true
			label = apple.GoString(v.native.Send(sel("accessibilityLabel")))
			if !objc.Send[bool](v.native, sel("isAccessibilityElement")) {
				return
			}
			for p := v.native; p != 0; p = p.Send(selSuperview) {
				if objc.Send[bool](p, sel("accessibilityElementsHidden")) ||
					(p != v.native && objc.Send[bool](p, sel("isAccessibilityElement"))) {
					return
				}
				beside := p.Send(selSuperview).Send(sel("subviews"))
				for i := range objc.Send[uint](beside, sel("count")) {
					if b := beside.Send(sel("objectAtIndex:"), i); b != p && objc.Send[bool](b, sel("accessibilityViewIsModal")) {
						return
					}
				}
			}
			exposed = true
			return
		}
	})
	return
}

// DocumentAccessForTest reads a custom editor's field, as VoiceOver does, by its input's testID: its value, its selection, the boxes of the document's units from to to through the field's text input responder, and the frame of the view with textID, all in the field's coordinates.
func DocumentAccessForTest(testID, textID string, from, to int) (value string, selection [2]int, rects [][4]float64, text [4]float64, ok bool) {
	onMainSync(func() {
		var field, shown objc.ID
		for _, v := range runner.views {
			if v == nil {
				continue
			}
			switch v.viewProps().TestID {
			case testID:
				if v.input != nil {
					field = v.input.field
				}
			case textID:
				shown = v.native
			}
		}
		if field == 0 || shown == 0 {
			return
		}
		ok = true
		value = apple.GoString(field.Send(sel("accessibilityValue")))
		r := objc.Send[apple.NSRange](field, sel("_accessibilitySelectedTextRange"))
		selection = [2]int{int(r.Location), int(r.Location + r.Length)}
		m := field.Send(sel("accessibilityTextInputResponder"))
		start := m.Send(sel("beginningOfDocument"))
		a := m.Send(sel("positionFromPosition:offset:"), start, from)
		b := m.Send(sel("positionFromPosition:offset:"), start, to)
		list := m.Send(sel("selectionRectsForRange:"), m.Send(sel("textRangeFromPosition:toPosition:"), a, b))
		for i := range objc.Send[int](list, sel("count")) {
			c := objc.Send[apple.CGRect](list.Send(sel("objectAtIndex:"), i), sel("rect"))
			c = objc.Send[apple.CGRect](field, sel("convertRect:fromView:"), c, m.Send(sel("textInputView")))
			rects = append(rects, [4]float64{c.Origin.X, c.Origin.Y, c.Size.Width, c.Size.Height})
		}
		f := objc.Send[apple.CGRect](field, sel("convertRect:fromView:"), objc.Send[apple.CGRect](shown, selBounds), shown)
		text = [4]float64{f.Origin.X, f.Origin.Y, f.Size.Width, f.Size.Height}
	})
	return
}

// AccessibilityOrderForTest traverses the accessibility hierarchy rooted at the
// view with testID in the order VoiceOver visits it (preferring
// accessibilityElements when non-nil, else subviews) and reports the leaf
// element labels along with whether the root container returned a custom
// accessibilityElements array.
func AccessibilityOrderForTest(testID string) (labels []string, customElements, ok bool) {
	onMainSync(func() {
		var root objc.ID
		for _, v := range runner.views {
			if v != nil && v.viewProps().TestID == testID {
				root = v.native
				break
			}
		}
		if root == 0 {
			return
		}
		ok = true
		uiView := objc.ID(apple.Class("UIView"))
		rootEls := root.Send(sel("accessibilityElements"))
		customElements = rootEls != 0

		var walk func(objc.ID)
		walk = func(obj objc.ID) {
			if obj == 0 {
				return
			}
			isView := objc.Send[bool](obj, sel("isKindOfClass:"), uiView)
			if isView && (objc.Send[bool](obj, sel("isHidden")) || objc.Send[bool](obj, sel("accessibilityElementsHidden"))) {
				return
			}
			if objc.Send[bool](obj, sel("isAccessibilityElement")) {
				if l := apple.GoString(obj.Send(sel("accessibilityLabel"))); l != "" {
					labels = append(labels, l)
				}
				return
			}
			if els := obj.Send(sel("accessibilityElements")); els != 0 {
				for i := range objc.Send[uint](els, sel("count")) {
					walk(els.Send(sel("objectAtIndex:"), i))
				}
				return
			}
			if isView {
				subs := obj.Send(sel("subviews"))
				for i := range objc.Send[uint](subs, sel("count")) {
					walk(subs.Send(sel("objectAtIndex:"), i))
				}
			}
		}
		walk(root)
	})
	return
}

// HeaderAccessibleForTest reports whether the accessibilityElements of the view with testID hold the surface's navigation bar.
func HeaderAccessibleForTest(testID string) (ok bool) {
	onMainSync(func() {
		v := viewForTest(testID)
		if v == nil {
			return
		}
		els := v.native.Send(sel("accessibilityElements"))
		for i := range objc.Send[uint](els, sel("count")) {
			el := els.Send(sel("objectAtIndex:"), i)
			for _, st := range runner.navs {
				ok = ok || objc.Send[bool](st.bar, selIsDescendant, el)
			}
		}
	})
	return
}
