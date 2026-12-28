package core

import (
	"fmt"
	"image"
	"reflect"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func newPerfTestTree(t *testing.T, size Size, checkCommits bool, app func(cx *Scope) Node) (*Scope, *Tree) {
	t.Helper()
	root := NewRoot(RootOptions{
		CheckCommits: checkCommits,
		Post:         func(func()) {},
		Clock:        NewManualClock(time.Unix(0, 0)),
		RequestFrame: func() {},
	})
	t.Cleanup(root.Dispose)
	tree := NewTree(root, ApproxTextEngine{})
	tree.Resize(size, Geometry{})
	tree.Mount(app)
	tree.Commit()
	return root, tree
}

// TestEmitPartsParityAcrossKinds verifies that clean-node fast paths and
// stack-allocated kind configs in emitParts produce exact MountItem sequences
// under CheckCommits across View, Text, Image, Scroll, Canvas, Input, Animated,
// nodeExtra != &zeroExtra, fullRound, overflow, and culling.
func TestEmitPartsParityAcrossKinds(t *testing.T) {
	iconPix := image.NewRGBA(image.Rect(0, 0, 16, 16))
	iconSrc := ImageSource{Pixels: iconPix, Frozen: true, Size: Size{Width: 16, Height: 16}}

	var (
		spacerH    *Signal[Points]
		spriteStep *Signal[int]
		imgVer     *Signal[uint64]
		imgPosEnd  *Signal[bool]
		canvasTick *Signal[int]
		scrollFlex *Signal[bool]
		inputVal   *Signal[string]
		textVal    *Signal[string]
		hitSlopOn  *Signal[bool]
		animVal    *AnimatedValue
		viewRef    Ref
		scrollRef  Ref
		canvasRef  Ref
		imageRef   Ref
	)

	root, tree := newPerfTestTree(t, Size{Width: 500, Height: 900}, true, func(cx *Scope) Node {
		spacerH = NewSignal(cx, Points(10))
		spriteStep = NewSignal(cx, 0)
		imgVer = NewSignal(cx, uint64(1))
		imgPosEnd = NewSignal(cx, false)
		canvasTick = NewSignal(cx, 0)
		scrollFlex = NewSignal(cx, false)
		inputVal = NewSignal(cx, "hello")
		textVal = NewSignal(cx, "alpha")
		hitSlopOn = NewSignal(cx, false)
		animVal = NewAnimatedValue(cx, 1.0)

		return View{
			Style: Style{Width: Pt(500)},
			Children: []Node{
				View{StyleFunc: func() Style { return Style{Height: Pt(spacerH.Get())} }},
				// Plain View and View with nodeExtra != &zeroExtra (Elevation + Tooltip + Ref).
				View{Style: Style{Height: Pt(20), Background: RGB(0x223344), CornerRadius: 4}},
				View{
					Ref:     &viewRef,
					Android: AndroidViewProps{Elevation: 4},
					Tooltip: Text{Content: "elevated tip"},
					StyleFunc: func() Style {
						return Style{Height: Pt(20), Background: RGB(0x334455)}
					},
					HitSlopFunc: func() Edges {
						if hitSlopOn.Get() {
							return All(8)
						}
						return Edges{}
					},
				},
				// Text with nodeExtra != &zeroExtra (LabelledBy) and plain reactive Text.
				Text{ContentFunc: textVal.Get, LabelledBy: []*Ref{&viewRef}, Style: Style{Height: Pt(20), FontSize: 13}},
				// Sprite-clipped Image (StyleFunc Left: Pct).
				View{
					Style: Style{Width: Pt(32), Height: Pt(32), Overflow: Hidden},
					Children: []Node{
						Image{
							Ref:    &imageRef,
							Source: iconSrc,
							Style:  Style{Position: Absolute, Top: Pt(0), Width: Pt(128), Height: Pt(32)},
							StyleFunc: func() Style {
								s := Style{Left: Pct(-float32(spriteStep.Get()%4) * 100)}
								if imgPosEnd.Get() {
									s.ObjectPosition = ObjectPosition{X: PositionEnd, Y: PositionEnd}
								}
								return s
							},
						},
					},
				},
				// Reactive SourceFunc Image.
				Image{
					Style: Style{Width: Pt(24), Height: Pt(24)},
					SourceFunc: func() ImageSource {
						return ImageSource{Pixels: iconPix, Frozen: true, Version: imgVer.Get(), Size: Size{Width: 24, Height: 24}}
					},
				},
				// Clean Scroll and FlexContent Scroll.
				Scroll{
					Ref:   &scrollRef,
					Style: Style{Height: Pt(40)},
					BehaviorFunc: func() ScrollBehavior {
						return ScrollBehavior{NoScroll: scrollFlex.Get()}
					},
					Children: []Node{
						View{Style: Style{Height: Pt(120)}},
					},
				},
				Scroll{
					FlexContent: true,
					Style:       Style{Height: Pt(40)},
					Children:    []Node{View{Style: Style{Height: Pt(20)}}},
				},
				// Canvas (clean on shift, redraw on signal).
				Canvas{
					Ref:   &canvasRef,
					Style: Style{Width: Pt(60), Height: Pt(20)},
					Draw: func(d *Drawing, sz Size) {
						v := float32(canvasTick.Get()%10 + 4)
						d.SetFillColor(RGB(0x4466ff)).FillRect(0, 0, v, float32(sz.Height))
					},
				},
				// Input.
				Input{
					Value: inputVal.Get,
					Style: Style{Height: Pt(28)},
				},
				// Animated View.
				View{
					Style: Style{
						Height:   Pt(20),
						Animated: &AnimatedStyle{Opacity: animVal},
					},
				},
			},
		}
	})

	// 1. Idle commit right after checked mount must return nil.
	if b := tree.Commit(); b != nil {
		t.Fatalf("idle commit after checked mount returned %d items, want nil", len(b.Items))
	}

	// 2. Shift all mixed-kind siblings by changing spacer height: only ItemFrame/ItemOverflow expected.
	spacerH.Set(20)
	b := tree.Commit()
	if b == nil || len(b.Items) == 0 {
		t.Fatal("expected MountBatch on spacer shift")
	}
	for _, it := range b.Items {
		switch it.Kind {
		case driver.ItemFrame, driver.ItemOverflow:
		default:
			t.Fatalf("unexpected non-frame item kind %d for view %d on clean shift", it.Kind, it.ID)
		}
	}

	// 3. Sprite-sheet Image Left: Pct(...) tick: only ItemFrame expected (no ItemImage / ItemViewStyle).
	spriteStep.Set(1)
	b = tree.Commit()
	if b == nil || len(b.Items) != 1 || b.Items[0].Kind != driver.ItemFrame || b.Items[0].ID != imageRef.n.id {
		t.Fatalf("sprite tick emitted %+v, want single ItemFrame for image %d", b, imageRef.n.id)
	}

	// 4. Image ObjectPosition change MUST emit ItemImage.
	imgPosEnd.Set(true)
	b = tree.Commit()
	sawImage := false
	if b != nil {
		for _, it := range b.Items {
			if it.Kind == driver.ItemImage && it.ID == imageRef.n.id {
				sawImage = true
			}
		}
	}
	if !sawImage {
		t.Fatal("ObjectPosition change did not emit ItemImage")
	}

	// 5. Image SourceFunc Version tick MUST emit ItemImage.
	imgVer.Set(2)
	b = tree.Commit()
	if b == nil || len(b.Items) != 1 || b.Items[0].Kind != driver.ItemImage {
		t.Fatalf("image version tick emitted %+v, want single ItemImage", b)
	}

	// 6. Canvas redraw MUST emit ItemCanvas.
	canvasTick.Set(1)
	b = tree.Commit()
	if b == nil || len(b.Items) != 1 || b.Items[0].Kind != driver.ItemCanvas || b.Items[0].ID != canvasRef.n.id {
		t.Fatalf("canvas redraw emitted %+v, want single ItemCanvas for canvas %d", b, canvasRef.n.id)
	}

	// 7. Scroll behavior change MUST emit ItemScrollConfig.
	scrollFlex.Set(true)
	b = tree.Commit()
	sawScrollCfg := false
	if b != nil {
		for _, it := range b.Items {
			if it.Kind == driver.ItemScrollConfig && it.ID == scrollRef.n.id {
				sawScrollCfg = true
			}
		}
	}
	if !sawScrollCfg {
		t.Fatal("Scroll BehaviorFunc change did not emit ItemScrollConfig")
	}

	// 8. HitSlop overflow, Input value, and Text content updates under CheckCommits.
	hitSlopOn.Set(true)
	if b := tree.Commit(); b == nil {
		t.Fatal("expected MountBatch on HitSlop change")
	}
	root.Batch(func() {
		inputVal.Set("world")
		textVal.Set("beta")
	})
	if b := tree.Commit(); b == nil {
		t.Fatal("expected MountBatch on input + text change")
	}

	// 9. fullRound (FontScale + Remount) under CheckCommits.
	root.SetFontScale(1.25)
	if b := tree.Commit(); b == nil {
		t.Fatal("expected MountBatch on font scale change")
	}
	tree.Remount()
	if b := tree.Commit(); b == nil {
		t.Fatal("expected MountBatch on remount")
	}
	if b := tree.Commit(); b != nil {
		t.Fatalf("idle commit after remount returned %d items, want nil", len(b.Items))
	}
}

// TestCommitOnLayoutTriggersSecondRound ensures clearing t.changed at the end
// of commitRound before post-emit callbacks still allows OnLayout handlers to
// schedule a second round in the same Commit batch.
func TestCommitOnLayoutTriggersSecondRound(t *testing.T) {
	var width *Signal[Points]
	var measured *Signal[Points]
	var boxRef Ref

	_, tree := newPerfTestTree(t, Size{Width: 400, Height: 200}, true, func(cx *Scope) Node {
		width = NewSignal(cx, Points(40))
		measured = NewSignal(cx, Points(40))
		return View{
			Children: []Node{
				View{
					StyleFunc: func() Style { return Style{Width: Pt(width.Get()), Height: Pt(20)} },
					OnLayout: func(b Bounds) {
						if measured.GetUntracked() != b.Size.Width {
							measured.Set(b.Size.Width)
						}
					},
				},
				View{
					Ref:       &boxRef,
					StyleFunc: func() Style { return Style{Width: Pt(measured.Get()), Height: Pt(20)} },
				},
			},
		}
	})

	width.Set(120)
	b := tree.Commit()
	if b == nil {
		t.Fatal("expected MountBatch on width change")
	}
	if boxRef.n.frame.Size.Width != 120 {
		t.Fatalf("dependent view width = %v, want 120 in same commit", boxRef.n.frame.Size.Width)
	}
	if b := tree.Commit(); b != nil {
		t.Fatalf("idle commit after OnLayout round returned %d items, want nil", len(b.Items))
	}
}

// TestEmitCulledRowsQuietAndScrollPromotion verifies that skipping holdView for
// clean paceCulled rows during non-scroll incremental updates preserves culling
// and still promotes rows when scrolling brings them into sight.
func TestEmitCulledRowsQuietAndScrollPromotion(t *testing.T) {
	var tick *Signal[int]
	var scrollRef Ref
	var rowRefs [80]Ref

	_, tree := newPerfTestTree(t, Size{Width: 320, Height: 240}, true, func(cx *Scope) Node {
		tick = NewSignal(cx, 0)
		rows := make([]Node, len(rowRefs))
		for i := range rows {
			idx := i
			var label Node
			if idx == 0 {
				label = Text{ContentFunc: func() string { return fmt.Sprintf("tick %d", tick.Get()) }}
			} else {
				label = Text{Content: fmt.Sprintf("row %d", idx)}
			}
			rows[idx] = View{
				Ref:      &rowRefs[idx],
				Style:    Style{Height: Pt(40)},
				Children: []Node{label},
			}
		}
		return Scroll{Ref: &scrollRef, Style: Style{FlexGrow: 1}, Children: rows}
	})

	if rowRefs[75].n.created {
		t.Fatal("expected far offscreen row 75 to be culled initially")
	}

	// Incremental update to visible row 0 keeps row 75 culled and passes CheckCommits.
	tick.Set(1)
	if b := tree.Commit(); b == nil {
		t.Fatal("expected MountBatch on row 0 update")
	}
	if rowRefs[75].n.created {
		t.Fatal("expected far offscreen row 75 to stay culled after row 0 update")
	}

	// Scrolling down near row 75 must promote and create it.
	tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: scrollRef.n.id, Point: Point{Y: 2900}})
	tree.Commit()
	for range 4 {
		if rowRefs[75].n.created {
			break
		}
		tree.root.RunFrame()
		tree.Commit()
	}
	if !rowRefs[75].n.created {
		t.Fatal("expected row 75 to be created after scrolling into view")
	}
}

// TestIsDefaultViewStyleCoversEveryStyleField verifies that whenever
// Style.isDefaultViewStyle reports true, viewStyleWithPalette produces
// driver.DefaultViewStyle (and Display != DisplayNone).
func TestIsDefaultViewStyleCoversEveryStyleField(t *testing.T) {
	if !zeroStyle.isDefaultViewStyle() {
		t.Fatal("zeroStyle.isDefaultViewStyle() = false, want true")
	}
	stType := reflect.TypeFor[Style]()
	size := Size{Width: 120, Height: 48}
	color := RGB(0x112233)
	for i := range stType.NumField() {
		f := stType.Field(i)
		if !f.IsExported() {
			continue
		}
		var s Style
		setNonZero(t, reflect.ValueOf(&s).Elem().Field(i))
		if !s.isDefaultViewStyle() {
			continue
		}
		if s.Display == DisplayNone {
			t.Errorf("isDefaultViewStyle() = true when Display == DisplayNone")
		}
		if got := s.viewStyleWithPalette(size, color, false, nil); got != defaultViewStyle {
			t.Errorf("isDefaultViewStyle() = true when %s is set, but viewStyleWithPalette = %+v != defaultViewStyle", f.Name, got)
		}
		if got := s.viewStyleWithPalette(size, color, true, nil); got != defaultViewStyle {
			t.Errorf("isDefaultViewStyle() = true when %s is set (rtl), but viewStyleWithPalette = %+v != defaultViewStyle", f.Name, got)
		}
	}
}

// TestBindStyleZeroDynamicAndEffectsReuse verifies that StyleFunc returning
// Style{} leaves n.dyn nil until non-zero, and sibling views with identical
// resolved gradients/shadows share cached *driver.Effects and *driver.ViewStyle
// cleanly under CheckCommits.
func TestBindStyleZeroDynamicAndEffectsReuse(t *testing.T) {
	var selected *Signal[int]
	var cardRefs [4]Ref
	grad := LinearGradient(135, ColorAccent.WithAlpha(0.14), Transparent)
	shadow := []BoxShadow{{Offset: Point{Y: 2}, Blur: 8, Color: RGBA(0, 0.12)}}

	_, tree := newPerfTestTree(t, Size{Width: 400, Height: 400}, true, func(cx *Scope) Node {
		selected = NewSignal(cx, 0)
		kids := make([]Node, len(cardRefs))
		for i := range kids {
			idx := i
			kids[i] = View{
				Ref: &cardRefs[idx],
				Style: Style{
					Height:       Pt(40),
					CornerRadius: 8,
					Gradients:    []Gradient{grad},
					Shadows:      shadow,
				},
				StyleFunc: func() Style {
					if selected.Get() == idx {
						return Style{BorderWidth: 1, BorderColor: ColorAccent}
					}
					return Style{}
				},
			}
		}
		return View{Style: Style{Width: Pt(400)}, Children: kids}
	})

	if cardRefs[0].n.dyn == nil {
		t.Fatal("selected card 0 should have non-nil dyn")
	}
	for i := 1; i < len(cardRefs); i++ {
		if cardRefs[i].n.dyn != nil {
			t.Fatalf("unselected card %d with zero StyleFunc allocated dyn", i)
		}
	}
	if cardRefs[1].n.sent.viewStyle.Effects == nil {
		t.Fatal("expected resolved Effects on card 1")
	}
	if cardRefs[1].n.sent.viewStyle.Effects != cardRefs[2].n.sent.viewStyle.Effects {
		t.Fatal("sibling cards with identical gradient/shadow did not share cached Effects")
	}
	if cardRefs[1].n.sent.viewStyle != cardRefs[2].n.sent.viewStyle {
		t.Fatal("sibling cards with identical ViewStyle did not share cached ViewStyle")
	}

	// Toggle selection across cards and verify CheckCommits stays clean.
	for step := 1; step <= 6; step++ {
		selected.Set(step % len(cardRefs))
		if b := tree.Commit(); b == nil {
			t.Fatalf("step %d: expected non-nil MountBatch", step)
		}
	}
	if b := tree.Commit(); b != nil {
		t.Fatalf("idle commit returned %d items, want nil", len(b.Items))
	}
}
