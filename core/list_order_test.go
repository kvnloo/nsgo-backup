package core_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// orderList is a list of 50 point rows that take the focus, each named by the id it shows.
type orderList struct {
	app  *nsgotest.App
	cx   *core.Scope
	list *core.Ref
	rows *core.Signal[[]int]
	refs map[int]*core.Ref
}

func startOrderList(t *testing.T, sticky []int, scope bool) *orderList {
	f := &orderList{list: new(core.Ref), refs: map[int]*core.Ref{}}
	ids := make([]int, 100)
	for i := range ids {
		ids[i] = i
	}
	f.app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		f.cx, f.rows = cx, core.NewSignalFunc(cx, ids, nil)
		return core.View{FocusScope: scope, Children: []core.Node{core.List{
			Ref: f.list, Style: core.Style{Height: core.Pt(200)}, EstimatedSize: 50, StickyHeaderIndices: sticky,
			Count: func() int { return len(f.rows.Get()) },
			Key:   func(i int) any { return f.rows.Get()[i] },
			Row: func(_ *core.Scope, row core.ListRow) core.Node {
				ref := new(core.Ref)
				return core.View{Ref: ref, Style: core.Style{Height: core.Pt(50)}, OnPress: func(core.PressEvent) {}, TestIDFunc: func() string {
					id := f.rows.Get()[row.Index()]
					f.refs[id] = ref
					return fmt.Sprint("row-", id)
				}}
			}}}}
	}, nsgotest.Size(200, 400), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	return f
}

func (f *orderList) set(rows []int) {
	f.rows.Set(rows)
	f.app.Settle()
}

func (f *orderList) scrollTo(y core.Points) {
	f.list.ScrollTo(core.Point{Y: y}, false)
	f.app.Settle()
}

// walk moves the focus count rows on from the one at row, and back, by Tab and by MoveFocus, and expects the rows in their order.
func (f *orderList) walk(t *testing.T, row, count int) {
	t.Helper()
	rows := f.rows.GetUntracked()
	for _, by := range []string{"Tab", "MoveFocus"} {
		f.refs[rows[row]].Focus()
		f.app.Settle()
		at := row
		for step := range 2 * count {
			key, dir, by1 := "tab", core.FocusDirNext, 1
			if step >= count {
				key, dir, by1 = "shift+tab", core.FocusDirPrev, -1
			}
			if by == "Tab" {
				f.app.Key(key)
			} else {
				core.MoveFocus(f.cx, dir, false)
				f.app.Settle()
			}
			if at += by1; !f.refs[rows[at]].HoldsFocus() {
				got := "nothing"
				for id, r := range f.refs {
					if r.HoldsFocus() {
						got = fmt.Sprint("row ", id)
					}
				}
				t.Fatalf("%s, direction %d: the focus is on %s, want row %d", by, by1, got, rows[at])
			}
		}
	}
}

// Tab and MoveFocus visit a list's rows in their order, whichever cells show them.
func TestTabVisitsListRowsInOrder(t *testing.T) {
	for _, scope := range []bool{false, true} {
		for _, c := range []struct {
			name   string
			sticky []int
			change func(f *orderList)
			row    int
		}{
			{"at rest", nil, func(*orderList) {}, 0},
			{"row removed", nil, func(f *orderList) { f.set(slices.Delete(slices.Clone(f.rows.GetUntracked()), 3, 4)) }, 1},
			{"rows inserted", nil, func(f *orderList) { f.set(slices.Insert(slices.Clone(f.rows.GetUntracked()), 2, 200, 201)) }, 0},
			{"row moved", nil, func(f *orderList) {
				f.set(slices.Insert(slices.Delete(slices.Clone(f.rows.GetUntracked()), 1, 2), 4, 1))
			}, 0},
			{"scrolled down", nil, func(f *orderList) { f.scrollTo(300); f.scrollTo(730) }, 15},
			{"scrolled down and up", nil, func(f *orderList) { f.scrollTo(2000); f.scrollTo(1700); f.scrollTo(230) }, 5},
			{"sticky rows", []int{0, 6, 12}, func(*orderList) {}, 0},
			{"sticky rows scrolled", []int{0, 14, 17, 21}, func(f *orderList) { f.scrollTo(300); f.scrollTo(700) }, 15},
			{"sticky rows left behind", []int{2, 4, 6}, func(f *orderList) { f.scrollTo(280); f.scrollTo(0) }, 0},
		} {
			t.Run(fmt.Sprintf("%s, scope %v", c.name, scope), func(t *testing.T) {
				f := startOrderList(t, c.sticky, scope)
				c.change(f)
				f.walk(t, c.row, 8)
			})
		}
	}
}
