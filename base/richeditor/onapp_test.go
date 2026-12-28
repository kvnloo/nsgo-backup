package richeditor

import "github.com/nsgo-dev/nsgo/nsgotest"

// OnApp returns what read returns on app's goroutine: a session a view shows
// belongs to the app's graph, which on a target the platform's engine owns.
func OnApp[T any](app *nsgotest.App, read func() T) T {
	var out T
	app.Post(func() { out = read() })
	app.Settle()
	return out
}

type coords struct {
	box Rect2
	ok  bool
}

type position struct {
	pos int
	ok  bool
}

// CoordsIn is s.CoordsAtPos on app's goroutine.
func CoordsIn(app *nsgotest.App, s *Session, pos, side int) (Rect2, bool) {
	c := OnApp(app, func() (c coords) { c.box, c.ok = s.CoordsAtPos(pos, side); return })
	return c.box, c.ok
}

// PageCoordsIn is s.PageCoordsAtPos on app's goroutine.
func PageCoordsIn(app *nsgotest.App, s *Session, pos, side int) (Rect2, bool) {
	c := OnApp(app, func() (c coords) { c.box, c.ok = s.PageCoordsAtPos(pos, side); return })
	return c.box, c.ok
}

// PosIn is s.PosAtCoords on app's goroutine.
func PosIn(app *nsgotest.App, s *Session, x, y float64) (int, bool) {
	p := OnApp(app, func() (p position) { p.pos, p.ok = s.PosAtCoords(x, y); return })
	return p.pos, p.ok
}

// PagePosIn is s.PosAtPageCoords on app's goroutine.
func PagePosIn(app *nsgotest.App, s *Session, x, y float64) (int, bool) {
	p := OnApp(app, func() (p position) { p.pos, p.ok = s.PosAtPageCoords(x, y); return })
	return p.pos, p.ok
}
