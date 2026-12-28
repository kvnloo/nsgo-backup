//go:build linux && !android

package linux

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// local uses the same placement GTK draws and picks, including native animation values, the current frame and a parent's perspective.
func (v *view) local(p driver.Point) driver.Point {
	local, ok := v.placement(0, 0).Unproject(p)
	if !ok {
		return driver.Point{X: driver.Points(math.Inf(1)), Y: driver.Points(math.Inf(1))}
	}
	return local
}

// surfacePoint maps a point of the window into v's viewport.
func (v *view) surfacePoint(p driver.Point) driver.Point {
	if parent := v.parent; parent != nil {
		p = parent.contentPoint(parent.surfacePoint(p))
	}
	return v.local(p)
}

// contentMatrix maps a point in v's content box into the surface, as it is
// drawn: its content inset, its own and its ancestors' transforms and
// frames, and the scroll offsets and zoom of the views around it.
func (v *view) contentMatrix() driver.Matrix3D {
	m := driver.Translate3D(float64(v.content.Origin.X), float64(v.content.Origin.Y), 0)
	for cur := v; cur != nil; cur = cur.parent {
		m = cur.placement(0, 0).Mul(m)
		if p := cur.parent; p != nil {
			if z := p.zoomScale(); z != 1 {
				m = driver.Matrix3D{z, 0, 0, 0, 0, z, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}.Mul(m)
			}
			m = driver.Translate3D(-float64(p.offset.X), -float64(p.offset.Y), 0).Mul(m)
		}
	}
	return m
}
