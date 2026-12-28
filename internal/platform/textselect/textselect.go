// Package textselect is what the Windows and Linux backends share of a
// selection across the texts of an area (driver.SelectionModel): the
// texts as the model reads them, hit-tested through their layouts.
package textselect

import (
	"math"
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/icu"
)

// Text is one text of an area: its node, its content as ItemText gave it,
// its content box as drawn in the coordinates the selection is driven in,
// how its content draws into that box, and its layout.
type Text struct {
	ID      driver.NodeID
	Content string
	Spans   []driver.TextSpan
	// Box is the content box as drawn in the surface: the bounds of the
	// text's content through Matrix.
	Box driver.Bounds
	// Matrix maps the text's content coordinates (its layout's, from the
	// content box's top left) into Box, as drawn: its transform, its
	// ancestors' transforms and scroll zoom. The zero value is identity.
	Matrix    driver.Matrix3D
	Layout    driver.TextHitTester
	Continues bool
}

// Place maps a content box of size drawn through m, from content
// coordinates into the surface, to the box it occupies in the surface and
// the matrix mapping its content coordinates into that box, relative to
// its origin.
func Place(size driver.Size, m driver.Matrix3D) (box driver.Bounds, relative driver.Matrix3D) {
	box = mapBounds(m, driver.Bounds{Size: size})
	relative = driver.Translate3D(-float64(box.Origin.X), -float64(box.Origin.Y), 0).Mul(m)
	return box, relative
}

// mapBounds returns the bounds in the surface of a box b mapped through m.
func mapBounds(m driver.Matrix3D, b driver.Bounds) driver.Bounds {
	if m == driver.Identity3D {
		return b
	}
	x0, y0 := b.Origin.X, b.Origin.Y
	x1, y1 := x0+b.Size.Width, y0+b.Size.Height
	corners := [4]driver.Point{{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y1}}
	for i, c := range corners {
		x, y := m.Apply(float64(c.X), float64(c.Y))
		corners[i] = driver.Point{X: driver.Points(x), Y: driver.Points(y)}
	}
	minX, maxX := corners[0].X, corners[0].X
	minY, maxY := corners[0].Y, corners[0].Y
	for _, c := range corners[1:] {
		minX, maxX = min(minX, c.X), max(maxX, c.X)
		minY, maxY = min(minY, c.Y), max(maxY, c.Y)
	}
	return driver.Bounds{Origin: driver.Point{X: minX, Y: minY}, Size: driver.Size{Width: maxX - minX, Height: maxY - minY}}
}

// matrix returns t's mapping of its content coordinates into Box.
func (t Text) matrix() driver.Matrix3D {
	if t.Matrix == (driver.Matrix3D{}) {
		return driver.Identity3D
	}
	return t.Matrix
}

// Local maps a surface point into the text's content coordinates, and false
// when the text's transform cannot be undone there.
func (t Text) Local(p driver.Point) (driver.Point, bool) {
	return t.matrix().Unproject(driver.Point{X: p.X - t.Box.Origin.X, Y: p.Y - t.Box.Origin.Y})
}

// Rect returns the surface bounds of a box b in the text's content
// coordinates, as drawn.
func (t Text) Rect(b driver.Bounds) driver.Bounds {
	box := mapBounds(t.matrix(), b)
	box.Origin.X += t.Box.Origin.X
	box.Origin.Y += t.Box.Origin.Y
	return box
}

// CaretBounds returns the surface bounds of the caret at c, as drawn.
func (t Text) CaretBounds(c driver.Caret) (driver.Bounds, bool) {
	b, ok := t.Layout.CaretRect(c)
	if !ok {
		return driver.Bounds{}, false
	}
	return t.Rect(b), true
}

// Selection is the selection of one area: the model over the area's
// texts, listed again before each use, and whether the pointer that
// started it is still down.
type Selection struct {
	Area     driver.NodeID
	Texts    []Text
	Model    driver.SelectionModel
	Dragging bool
	// OnPress says the press that started the selection is on a press
	// target, a text's link or a pressable view: the press goes on to it
	// until the drag passes PressSlop, as on macOS.
	OnPress   bool
	pressedAt driver.Point
	Told      driver.Bounds
	ToldText  string
	// ToldRanges are the per-text ranges the area last reported: a
	// selection whose text and extent stay, such as the same words on
	// another text, still reports anew.
	ToldRanges []driver.SelectedRange
	toldFocus  driver.SelectedCaret
}

// PressSlop is how far a press on a press target may move, in points,
// and still press it rather than select.
const PressSlop = 10

// Press starts the selection's drag at p, on a press target if onPress.
// When the press itself selects text (a double or triple click, or a
// Shift-click extending a selection), the selection takes the press rather
// than the target.
func (s *Selection) Press(p driver.Point, clicks int, extend, onPress bool) {
	s.Model.Press(s, p, clicks, extend)
	s.Dragging, s.OnPress, s.pressedAt = true, onPress && s.Model.IsEmpty(), p
}

// Drag reports whether a drag to p selects. A drag from a press target
// selects once it passes PressSlop; endsPress reports that moment, when
// the target's press is no press.
func (s *Selection) Drag(p driver.Point) (selects, endsPress bool) {
	if !s.Dragging {
		return false, false
	}
	if s.OnPress {
		if math.Hypot(float64(p.X-s.pressedAt.X), float64(p.Y-s.pressedAt.Y)) <= PressSlop {
			return false, false
		}
		s.OnPress, endsPress = false, true
	}
	s.Model.Drag(s, p)
	return true, endsPress
}

// Release ends the selection's drag and reports whether it took the
// release: a press on a press target that never dragged goes on to it.
func (s *Selection) Release() bool {
	took := s.Dragging && !s.OnPress
	s.Dragging, s.OnPress = false, false
	return took
}

// LinkText reports whether a text with spans takes presses for its
// links, which still let a press select.
func LinkText(spans []driver.TextSpan) bool {
	for _, sp := range spans {
		if sp.Link && !sp.Hidden {
			return true
		}
	}
	return false
}

// Tell returns the event reporting the selection's text, per-text ranges and extent to its area, the extent at origin in the coordinates of its texts' boxes; false when none changed, as the extent stays while the selection moves within one text. A cleared selection reports none.
func (s *Selection) Tell(origin driver.Point, cleared bool) (driver.Event, bool) {
	var b driver.Bounds
	text := ""
	var ranges []driver.SelectedRange
	var focus driver.SelectedCaret
	if !cleared {
		b = s.Model.Extent(s)
		text = s.Model.Text(s)
		ranges = s.Selected()
		focus = s.Model.Focus(s)
	}
	if b.Size.Height > 0 {
		b.Origin.X -= origin.X
		b.Origin.Y -= origin.Y
	}
	if b == s.Told && text == s.ToldText && focus == s.toldFocus && slices.Equal(ranges, s.ToldRanges) {
		return driver.Event{}, false
	}
	s.Told, s.ToldText, s.ToldRanges, s.toldFocus = b, text, ranges, focus
	return driver.Event{Kind: driver.EventSelectionChange, ID: s.Area, Point: b.Origin, Size: b.Size, Text: text, Ranges: ranges, SelectionFocus: focus}, true
}

// Len implements driver.SelectionTexts.
func (s *Selection) Len() int { return len(s.Texts) }

// Content implements driver.SelectionTexts.
func (s *Selection) Content(i int) string { return s.Texts[i].Content }

// Spans implements driver.SelectionSpans.
func (s *Selection) Spans(i int) []driver.TextSpan { return s.Texts[i].Spans }

// Continues implements driver.SelectionContinuations.
func (s *Selection) Continues(i int) bool { return s.Texts[i].Continues }

// Frame implements driver.SelectionTexts.
func (s *Selection) Frame(i int) driver.Bounds { return s.Texts[i].Box }

// Key implements driver.SelectionTexts.
func (s *Selection) Key(i int) uint64 { return uint64(s.Texts[i].ID) }

// OffsetAt implements driver.SelectionTexts.
func (s *Selection) OffsetAt(i int, p driver.Point) int {
	t := s.Texts[i]
	local, ok := t.Local(p)
	if !ok {
		return 0
	}
	return t.Layout.HitTest(local).Offset
}

// WordRange implements driver.WordBreaker with ICU.
func (*Selection) WordRange(text string, offset int) (int, int) {
	return icu.WordRange(text, offset)
}

// NextWord implements driver.WordBreaker with ICU.
func (*Selection) NextWord(text string, offset int, dir int) int {
	return icu.NextWord(text, offset, dir)
}

// RangeRects implements driver.SelectionCharacters.
func (s *Selection) RangeRects(i, start, end int, out []driver.Bounds) []driver.Bounds {
	t := s.Texts[i]
	n := len(out)
	out = t.Layout.RangeRects(start, end, out)
	for k := n; k < len(out); k++ {
		b := t.Rect(out[k])
		b.Origin.X -= t.Box.Origin.X
		b.Origin.Y -= t.Box.Origin.Y
		out[k] = b
	}
	return out
}

// Ranges returns what each text, by its ID, has selected.
func (s *Selection) Ranges() map[driver.NodeID]driver.SelectionRange {
	out := map[driver.NodeID]driver.SelectionRange{}
	for _, r := range s.Model.Ranges(s) {
		out[s.Texts[r.Text].ID] = r
	}
	return out
}

// Selected returns what each text has selected, by its node, in document order: what EventSelectionChange's Ranges carries.
func (s *Selection) Selected() []driver.SelectedRange {
	model := s.Model.Ranges(s)
	out := make([]driver.SelectedRange, len(model))
	for i, r := range model {
		out[i] = driver.SelectedRange{ID: s.Texts[r.Text].ID, Start: r.Start, End: r.End}
	}
	return out
}

// Taker is what a view under a press is to a selection.
type Taker uint8

const (
	// Passes lets the press go on to the views around.
	Passes Taker = iota
	// Keeps takes the press itself: a field, a page or a view that
	// follows pans. A pressable view passes: a press on it still selects
	// once it drags, as on macOS.
	Keeps
	// Area is a selection area: a view with SelectionArea.
	Area
	// SelectableText is a text with SelectableOn outside any area.
	SelectableText
)

// AreaAt returns the selection area a press goes to among the views under
// it, innermost first, as Taker classifies them: the outermost area
// around the view hit, or the selectable text hit, unless a view inside
// keeps the press. ok is false when none takes it.
func AreaAt[V any](under []V, taker func(V) Taker) (area V, ok bool) {
	var text V
	hasText := false
	taken := false
	for _, v := range under {
		switch taker(v) {
		case Keeps:
			if !ok {
				taken = true
				hasText = false
			}
		case Area:
			if ok || !taken {
				area, ok = v, true
			}
		case SelectableText:
			if !taken && !ok && !hasText {
				text, hasText = v, true
			}
		}
	}
	if ok {
		return area, true
	}
	if hasText {
		return text, true
	}
	return area, false
}
