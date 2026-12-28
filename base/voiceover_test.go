package base_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// voiceOverLeaf reports whether UIKit reads v as one item, offering nothing inside it, as the iOS backend's updateAccessibility decides. A view with a grouping role is a container instead, which VoiceOver traverses.
func voiceOverLeaf(v *nsgotest.View) bool {
	p := v.Props
	switch p.Role {
	case core.RoleRadioGroup, core.RoleTabList, core.RoleMenu, core.RoleDialog, core.RoleAlertDialog, core.RoleAlert, core.RoleStatus, core.RoleTimer,
		core.RoleTable, core.RoleGrid, core.RoleTreeGrid, core.RoleRowGroup, core.RoleRow, core.RoleListbox, core.RoleGroup,
		core.RoleRegion, core.RoleNavigation, core.RoleTree, core.RoleToolbar, core.RoleTabPanel, core.RoleList:
		return false
	}
	return p.Accessible != core.AccessibleNo &&
		(p.Role != core.RoleNone && p.Role != core.RoleListItem || p.Label != "" || p.Accessible == core.AccessibleYes ||
			v.Kind == nsgotest.KindText || v.Events.Has(driver.EventPress) || v.Events.Has(driver.EventLongPress))
}

// checkVoiceOverReaches fails unless v, found by name, is an item of its own that no view around it hides or reads as one item with it.
func checkVoiceOverReaches(t *testing.T, name string, v *nsgotest.View) {
	t.Helper()
	if !voiceOverLeaf(v) {
		t.Errorf("%s is not an accessibility element", name)
	}
	for p := v.Parent; p != nil; p = p.Parent {
		if p.Style.Hidden || p.Props.ElementsHidden || voiceOverLeaf(p) {
			t.Errorf("%s is hidden from VoiceOver by an ancestor with role %v, label %q and test ID %q", name, p.Props.Role, p.Props.Label, p.Props.TestID)
			return
		}
	}
}

// What a sheet or a dialog holds is within a screen reader's reach: the panel's press, which only keeps a press on its blank space from the backdrop, makes no element of it (#6882).
func TestSheetContentsAreAccessibilityElements(t *testing.T) {
	items := func() []base.SelectItem {
		return []base.SelectItem{{Value: "red", Title: "Red"}, {Value: "green", Title: "Green"}}
	}
	panel := []core.Node{core.Text{Content: "Choose one"}, base.Button{Label: "Save", Children: []core.Node{core.Text{Content: "Save"}}}}
	for _, tt := range []struct {
		name    string
		node    core.Node
		trigger string
		inside  []string
		role    core.Role
		label   string
	}{
		{"select", base.Select{TestID: "trigger", Items: items, Presentation: base.PresentSheet, Trigger: core.Text{Content: "Color"}},
			"id:trigger", []string{"label:Red", "label:Green"}, core.RoleNone, ""},
		{"combobox", base.Combobox{Items: items, Presentation: base.PresentSheet, TriggerButton: core.Text{Content: "Open"}},
			"text:Open", []string{"label:Red", "label:Green"}, core.RoleNone, ""},
		{"date picker", base.DatePicker{TestID: "trigger", Presentation: base.PresentSheet, Trigger: core.Text{Content: "Date"}, Presets: []base.DatePreset{{Label: "Today"}}},
			"id:trigger", []string{"label:Today"}, core.RoleNone, ""},
		{"menu", base.Menu{Label: "More", Presentation: base.PresentSheet, Trigger: core.Text{Content: "More"},
			Children: []core.Node{base.MenuItem{Label: "Copy", Children: []core.Node{core.Text{Content: "Copy"}}}}},
			"label:More", []string{"label:Copy"}, core.RoleMenu, ""},
		{"sheet", base.Sheet{DefaultOpen: true, Label: "Settings", Children: panel}, "", []string{"text:Choose one", "label:Save"}, core.RoleDialog, "Settings"},
		{"dialog", base.Dialog{DefaultOpen: true, Label: "Settings", Children: panel}, "", []string{"text:Choose one", "label:Save"}, core.RoleDialog, "Settings"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			app := nsgotest.Start(t, func(*core.Scope) core.Node { return tt.node },
				nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}), nsgotest.Size(390, 844))
			if tt.trigger != "" {
				app.Press(tt.trigger)
			}
			app.Advance(time.Second)
			for _, inside := range tt.inside {
				checkVoiceOverReaches(t, inside, app.Find(inside))
			}
			if tt.role == core.RoleNone {
				return
			}
			// A panel with a role still announces it.
			p := app.Find(tt.inside[0]).Parent
			for p != nil && p.Props.Role != tt.role {
				p = p.Parent
			}
			if p == nil {
				t.Fatalf("nothing around %s has role %v", tt.inside[0], tt.role)
			}
			if p.Props.Label != tt.label || p.Props.Accessible == core.AccessibleNo {
				t.Errorf("the panel has label %q and accessible %v, want %q announced", p.Props.Label, p.Props.Accessible, tt.label)
			}
		})
	}
}
