//go:build android && nsgotest

package android

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/testhost"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

type popupRow struct {
	Label                             string
	Radio, Checkbox, Checked, Divider bool
}

// shownPopup is Android's popup menu as its window draws it, in the surface's points.
type shownPopup struct {
	X, Y, Width, Height core.Points
	Rows                []popupRow
}

// readPopup waits for the popup menu to show and stay where it is.
func readPopup(t *testing.T) shownPopup {
	t.Helper()
	live := testhost.Current().(*host).live
	var last string
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
		data, err := live.ask(map[string]any{"op": "popup-menu"})
		if err != nil {
			t.Fatal(err)
		}
		if data != "" && data == last {
			var p shownPopup
			if err := json.Unmarshal([]byte(data), &p); err != nil {
				t.Fatal(err)
			}
			return p
		}
		last = data
	}
	t.Fatal("no popup menu shows")
	return shownPopup{}
}

// Radio items draw radio buttons and the rest their own marks, with a divider at the separators alone.
func TestTouchRoutingPopupMenuMarks(t *testing.T) {
	none := func() {}
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Padding: core.All(60)}, Children: []core.Node{
			base.MenuButton{TestID: "menu", Style: core.Style{Width: core.Pt(120), Height: core.Pt(40)}, Items: func() []core.MenuItem {
				return []core.MenuItem{
					{Label: "Hidden files", Checkable: true, Checked: true, OnSelect: none},
					{Label: "Name", Radio: true, OnSelect: none},
					{Label: "Date", Radio: true, Checked: true, OnSelect: none},
					{Label: "Size", Radio: true, OnSelect: none},
					{Label: "Previews", Checkable: true, OnSelect: none},
					{Label: "Refresh", OnSelect: none},
					{Separator: true},
					{Label: "Up", Radio: true, Checked: true, OnSelect: none},
					{Label: "Down", Radio: true, OnSelect: none},
				}
			}},
		}}
	})
	app.Press("id:menu")
	want := []popupRow{
		{Label: "Hidden files", Checkbox: true, Checked: true},
		{Label: "Name", Radio: true},
		{Label: "Date", Radio: true, Checked: true},
		{Label: "Size", Radio: true},
		{Label: "Previews", Checkbox: true},
		{Label: "Refresh"},
		{Label: "Up", Radio: true, Checked: true, Divider: true},
		{Label: "Down", Radio: true},
	}
	if got := readPopup(t).Rows; !slices.Equal(got, want) {
		t.Errorf("the menu shows\n%+v, want\n%+v", got, want)
	}
}

// A MenuButton's menu opens below it, or above it near the bottom of the screen, and covers it neither way.
func TestTouchRoutingPopupMenuClearsItsButton(t *testing.T) {
	var low *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		low = core.NewSignal(cx, false)
		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{core.View{
			StyleFunc: func() core.Style {
				s := core.Style{Position: core.Absolute, Left: core.Pt(60), Top: core.Pt(80)}
				if low.Get() {
					s.Top, s.Bottom = core.Length{}, core.Pt(60)
				}
				return s
			},
			Children: []core.Node{base.MenuButton{TestID: "menu", Style: core.Style{Width: core.Pt(120), Height: core.Pt(48)}, Items: func() []core.MenuItem {
				var items []core.MenuItem
				for i := range 4 {
					items = append(items, core.MenuItem{Label: fmt.Sprint("Item ", i), OnSelect: func() {}})
				}
				return items
			}}},
		}}}
	})
	for _, up := range []bool{false, true} {
		app.Post(func() { low.Set(up) })
		app.Settle()
		button := app.Find("id:menu").Bounds()
		app.Press("id:menu")
		menu := readPopup(t)
		top, bottom := button.Origin.Y, button.Origin.Y+button.Size.Height
		t.Logf("button from %v to %v, menu from %v to %v", top, bottom, menu.Y, menu.Y+menu.Height)
		const slack = 1
		if up && menu.Y+menu.Height > top+slack || !up && menu.Y < bottom-slack {
			t.Errorf("opening upward %v: the menu spans %v to %v over the button's %v to %v", up, menu.Y, menu.Y+menu.Height, top, bottom)
		}
		if gap := max(menu.Y-bottom, top-menu.Y-menu.Height); gap > 24 {
			t.Errorf("opening upward %v: the menu is %v points away from its button", up, gap)
		}
		app.Key("escape")
		app.Settle()
	}
}
