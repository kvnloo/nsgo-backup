package driver

import (
	"math"
	"math/bits"
	"slices"
)

// VertexQuads appends the sprites that draw op as DrawAtlas draws its own, for backends that play images natively and meshes only by rasterizing them. It reports false, with dst as it was, unless op is all quads: each two triangles over a parallelogram, mirrored or not, that show an upright rectangle of the image in one color.
func (d *Drawing) VertexQuads(op *DrawOp, dst []AtlasSprite) ([]AtlasSprite, bool) {
	vertices := d.MeshVertices(op)
	if len(vertices) == 0 || len(vertices)%6 != 0 {
		return dst, false
	}
	start := len(dst)
	for quad := range slices.Chunk(vertices, 6) {
		sprite, ok := quadSprite(quad)
		if !ok {
			return dst[:start], false
		}
		dst = append(dst, sprite)
	}
	return dst, true
}

// quadSlack is how far, in points, a quad's fourth corner may lie from the parallelogram of the others, for corners that were turned and scaled in float32.
const quadSlack = 1. / 128

// quadSprite returns the sprite that draws two triangles, if one does.
func quadSprite(v []CanvasVertex) (AtlasSprite, bool) {
	lo, hi := v[0].TexCoord, v[0].TexCoord
	for _, p := range v {
		if p.Color != v[0].Color && (p.Color != 0 || v[0].Color != 0xffffffff) && (p.Color != 0xffffffff || v[0].Color != 0) {
			return AtlasSprite{}, false
		}
		lo = Point{X: min(lo.X, p.TexCoord.X), Y: min(lo.Y, p.TexCoord.Y)}
		hi = Point{X: max(hi.X, p.TexCoord.X), Y: max(hi.Y, p.TexCoord.Y)}
	}
	if lo.X < 0 || lo.Y < 0 || lo.X == hi.X || lo.Y == hi.Y {
		return AtlasSprite{}, false
	}
	// The canvas points of the image rectangle's corners, whose bits tell right from left and bottom from top.
	var at [4]Point
	var seen uint8
	var triangles [2]uint8
	for i, p := range v {
		var corner uint8
		switch p.TexCoord.X {
		case lo.X:
		case hi.X:
			corner |= 1
		default:
			return AtlasSprite{}, false
		}
		switch p.TexCoord.Y {
		case lo.Y:
		case hi.Y:
			corner |= 2
		default:
			return AtlasSprite{}, false
		}
		bit := uint8(1) << corner
		if seen&bit != 0 && at[corner] != p.Position {
			return AtlasSprite{}, false
		}
		seen |= bit
		triangles[i/3] |= bit
		at[corner] = p.Position
	}
	// Two triangles cover the rectangle when they share a diagonal.
	if common := triangles[0] & triangles[1]; seen != 15 || common != 0b1001 && common != 0b0110 {
		return AtlasSprite{}, false
	}
	x0, y0 := float64(at[0].X), float64(at[0].Y)
	ax, ay := float64(at[1].X)-x0, float64(at[1].Y)-y0
	bx, by := float64(at[2].X)-x0, float64(at[2].Y)-y0
	if math.Abs(float64(at[3].X)-x0-ax-bx) > quadSlack || math.Abs(float64(at[3].Y)-y0-ay-by) > quadSlack || ax*by == ay*bx {
		return AtlasSprite{}, false
	}
	w, h := float64(hi.X)-float64(lo.X), float64(hi.Y)-float64(lo.Y)
	return AtlasSprite{
		Rect:      Bounds{Origin: lo, Size: Size{Width: hi.X - lo.X, Height: hi.Y - lo.Y}},
		Transform: AtlasTransform{A: float32(ax / w), B: float32(ay / w), C: float32(bx / h), D: float32(by / h), TX: float32(x0), TY: float32(y0)},
		Color:     v[0].Color,
	}, true
}

// fewSprites is how many sprites SpritesAbut compares each with each. Particles this few hardly ever lie edge to edge by chance.
const fewSprites = 32

// SpritesAbut reports whether two of sprites share part of an edge from its two sides, at most slack points apart, as the tiles of a map do. Drawn one by one with smoothed edges, the background would show between them.
//
// Past fewSprites it takes only sprites that share a corner as well, as some of any tiles do, because upright particles strewn over a canvas soon have two that line up by chance. It also reports true for so many corners in one place that comparing them would take longer than a raster of what little they cover.
func SpritesAbut(sprites []AtlasSprite, slack float64) bool {
	if len(sprites) <= fewSprites {
		var quads [fewSprites]quadSides
		for i := range sprites {
			quads[i] = sidesOf(&sprites[i])
			for j := range i {
				if quads[i].abuts(&quads[j], slack) {
					return true
				}
			}
		}
		return false
	}
	// Corners by the cell of a grid they lie in, chained from a table of hashes.
	cell := 8 * slack
	size := 1 << bits.Len(uint(len(sprites)*4))
	heads := make([]int32, size)
	next := make([]int32, 0, len(sprites)*4)
	quads := make([]quadSides, len(sprites))
	slot := func(x, y float64) int {
		h := uint64(int64(x))*0x9e3779b97f4a7c15 ^ uint64(int64(y))*0xc2b2ae3d27d4eb4f
		return int((h ^ h>>29) & uint64(size-1))
	}
	left := 64 * len(sprites)
	for i := range sprites {
		quads[i] = sidesOf(&sprites[i])
		q := &quads[i]
		var slots [4]int
		for k := range q {
			x, y := q[k].x, q[k].y
			slots[k] = slot(math.Floor(x/cell), math.Floor(y/cell))
			// A corner near its cell's edge may meet one in the next.
			x0, x1 := math.Floor((x-slack)/cell), math.Floor((x+slack)/cell)
			y0, y1 := math.Floor((y-slack)/cell), math.Floor((y+slack)/cell)
			for cy := y0; cy <= y1; cy++ {
				for cx := x0; cx <= x1; cx++ {
					for n := heads[slot(cx, cy)]; n > 0; n = next[n-1] {
						if left--; left < 0 {
							return true
						}
						o := &quads[(n-1)/4]
						c := &o[(n-1)%4]
						if math.Abs(c.x-x) <= slack && math.Abs(c.y-y) <= slack && q.abuts(o, slack) {
							return true
						}
					}
				}
			}
		}
		for _, at := range slots {
			next = append(next, heads[at])
			heads[at] = int32(len(next))
		}
	}
	return false
}

// quadSides are a quad's edges, all running the same way round whether it is mirrored or not, so those two quads share oppose each other.
type quadSides [4]quadSide

// quadSide is an edge: the corner it starts at, its direction and its length.
type quadSide struct{ x, y, dx, dy, long float64 }

func sidesOf(s *AtlasSprite) (q quadSides) {
	t := &s.Transform
	w, h := float64(s.Rect.Size.Width), float64(s.Rect.Size.Height)
	ax, ay, bx, by := float64(t.A)*w, float64(t.B)*w, float64(t.C)*h, float64(t.D)*h
	if ax*by < ay*bx {
		ax, ay, bx, by = bx, by, ax, ay
	}
	x, y := float64(t.TX), float64(t.TY)
	al, bl := math.Sqrt(ax*ax+ay*ay), math.Sqrt(bx*bx+by*by)
	return quadSides{
		{x, y, ax / al, ay / al, al},
		{x + ax, y + ay, bx / bl, by / bl, bl},
		{x + ax + bx, y + ay + by, -ax / al, -ay / al, al},
		{x + bx, y + by, -bx / bl, -by / bl, bl},
	}
}

func (q *quadSides) abuts(o *quadSides, slack float64) bool {
	for i := range q {
		for j := range o {
			if q[i].abuts(&o[j], slack) {
				return true
			}
		}
	}
	return false
}

func (s *quadSide) abuts(o *quadSide, slack float64) bool {
	if s.dx*o.dx+s.dy*o.dy > -.9 {
		return false
	}
	// Along s, o runs back from its start to its end.
	x, y := o.x-s.x, o.y-s.y
	from, apart := s.dx*x+s.dy*y, s.dx*y-s.dy*x
	turn := s.dx*o.dy - s.dy*o.dx
	to := from - o.long
	lo, hi := max(to, 0), min(from, s.long)
	// How far apart they lie at both ends of the part they share.
	return hi-lo > slack && math.Abs(apart+turn*(from-lo)) <= slack && math.Abs(apart+turn*(from-hi)) <= slack
}
