package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ ui.Widget    = (*ui.Popup)(nil)
	_ ui.Arranger  = (*ui.Popup)(nil)
	_ ui.Container = (*ui.Popup)(nil)
)

func TestPopup_Measure(t *testing.T) {
	popup := &ui.Popup{Child: &block{size: geom.Sz(40.0, 20)}}
	first, last := &block{size: geom.Sz(10.0, 10)}, &block{size: geom.Sz(10.0, 10)}
	g, root := start(t, row(first, popup, last))

	g.Step(1)
	assert.Equal(t, boundsOf(t, g, root, popup).Width(), 0.0)
	assert.Equal(t, boundsOf(t, g, root, last).Min.X, boundsOf(t, g, root, first).Max.X)
}

func TestPopup_Arrange(t *testing.T) {
	screen := geom.BoxFromSize(geom.Sz(640.0, 360))
	size := geom.Sz(40.0, 20)
	middle := geom.BoxFromCenter(screen.Center().Round(), geom.Sz(30.0, 10))
	right := middle.AlignTo(geom.Right, screen.Anchor(geom.Right))
	bottom := middle.AlignTo(geom.Bottom, screen.Anchor(geom.Bottom))
	corner := middle.AlignTo(geom.BottomRight, screen.Max)
	wide := geom.BoxFromCenter(screen.Center().Round(), geom.Sz(screen.Width()-20, 10))

	cases := []struct {
		name  string
		popup ui.Popup
		at    geom.Direction
		point geom.Point[float64]
	}{
		{"on its side of the box, apart by the gap", ui.Popup{Beside: middle, Side: geom.Right, Gap: 6}, geom.Left, middle.Anchor(geom.Right).AddXY(6, 0)},
		{"under the box", ui.Popup{Beside: middle, Side: geom.Bottom}, geom.Top, middle.Anchor(geom.Bottom)},
		{"at a corner of the box", ui.Popup{Beside: middle, Side: geom.TopRight}, geom.BottomLeft, middle.Anchor(geom.TopRight)},
		{"over the middle of the box for no side", ui.Popup{Beside: middle, Side: geom.DirectionNone}, geom.DirectionNone, middle.Center()},
		{"on the opposite side where the screen has no room on its own", ui.Popup{Beside: right, Side: geom.Right, Gap: 6}, geom.Right, right.Anchor(geom.Left).AddXY(-6, 0)},
		{"on the opposite side where the margin leaves no room", ui.Popup{Beside: right.Translate(geom.Vec(-44.0, 0)), Side: geom.Right, Margin: 8}, geom.Right, right.Anchor(geom.Left).AddXY(-44, 0)},
		{"on its side, moved along it within the margin", ui.Popup{Beside: bottom, Side: geom.Right, Margin: 8}, geom.BottomLeft, geom.Pt(bottom.Max.X, screen.Max.Y-8)},
		{"on the opposite side, moved along it", ui.Popup{Beside: corner, Side: geom.Right, Margin: 8}, geom.BottomRight, geom.Pt(corner.Min.X, screen.Max.Y-8)},
		{"over the box within the screen where neither side has room", ui.Popup{Beside: wide, Side: geom.Right}, geom.Right, geom.Pt(screen.Max.X, wide.Center().Y)},
	}
	for _, c := range cases {
		t.Run("stands "+c.name, func(t *testing.T) {
			child := &block{size: size}
			c.popup.Child = child
			g, root := start(t, centered(&c.popup))

			g.Step(1)
			assert.Equal(t, boundsOf(t, g, root, child), geom.BoxFromSize(size).AlignTo(c.at, c.point))
		})
	}
	t.Run("stands beside its bounds for the zero box", func(t *testing.T) {
		button, child := &block{size: geom.Sz(30.0, 10)}, &block{size: size}
		g, root := start(t, centered(&ui.Overlay{Children: []ui.Widget{button, &ui.Popup{Child: child, Side: geom.Bottom}}}))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, child).Anchor(geom.Top), boundsOf(t, g, root, button).Anchor(geom.Bottom))
	})
	t.Run("offers the child the screen within the margin", func(t *testing.T) {
		child := &probe{size: size}
		g, _ := start(t, centered(&ui.Popup{Child: child, Margin: 10}))

		g.Step(1)
		assert.Equal(t, child.available, screen.Size().ShrinkXY(20, 20))
	})
	t.Run("lays out nothing without a child", func(t *testing.T) {
		popup := &ui.Popup{}
		g, root := start(t, centered(popup))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, popup).Size(), geom.Size[float64]{})
	})
	t.Run("draws and hits the child above what comes after it in the tree", func(t *testing.T) {
		under, child := &probe{size: geom.Sz(60.0, 60)}, &probe{size: size}
		g, root := start(t, centered(&ui.Overlay{Children: []ui.Widget{&ui.Popup{Child: child, Side: geom.DirectionNone}, under}}))
		hovered := hovering(root)

		g.Input.Cursor = boundsOf(t, g, root, child).Center()
		g.Step(1)
		assert.Equal[ui.Widget](t, *hovered, child)
	})
	t.Run("shows and hits the child outside the scroll holding it", func(t *testing.T) {
		child := &probe{size: size}
		scroll := &ui.Scroll{Child: &ui.Popup{Child: child, Beside: middle.Translate(geom.Vec(0.0, 90))}, Size: geom.SzU(30.0)}
		g, root := start(t, centered(scroll))
		hovered := hovering(root)

		g.Input.Cursor = boundsOf(t, g, root, child).Center()
		g.Step(1)
		assert.Equal[ui.Widget](t, *hovered, child)
	})
	t.Run("lets the pointer through to what lies under it", func(t *testing.T) {
		under, child, inner := &probe{size: geom.Sz(60.0, 60)}, &probe{size: size}, &probe{size: size}
		popup := &ui.Popup{PassThrough: true, Side: geom.DirectionNone, Child: &ui.Overlay{Children: []ui.Widget{child, &ui.Popup{Child: inner, Side: geom.DirectionNone}}}}
		g, root := start(t, centered(&ui.Overlay{Children: []ui.Widget{under, popup}}))
		hovered := hovering(root)

		g.Input.Cursor = boundsOf(t, g, root, child).Center()
		g.Step(1)
		assert.Equal[ui.Widget](t, *hovered, under)
	})
	t.Run("raises a popup within a popup above it", func(t *testing.T) {
		outer, inner := &probe{size: geom.Sz(60.0, 60)}, &probe{size: size}
		popup := &ui.Popup{Side: geom.DirectionNone, Child: &ui.Overlay{Children: []ui.Widget{&ui.Popup{Child: inner, Side: geom.DirectionNone}, outer}}}
		g, root := start(t, centered(popup))
		hovered := hovering(root)

		g.Input.Cursor = boundsOf(t, g, root, inner).Center()
		g.Step(1)
		assert.Equal[ui.Widget](t, *hovered, inner)
	})
	t.Run("scrolls no scroll holding it to show a widget it holds", func(t *testing.T) {
		child := &probeFocus{probe{size: size}}
		scroll := &ui.Scroll{Size: geom.SzU(30.0), Child: &ui.Column{Children: []ui.Widget{&block{size: geom.Sz(10.0, 300)}, &ui.Popup{Child: child}}}}
		g, root := start(t, centered(scroll))

		g.Step(1)
		root.Focus(child)
		g.Step(2)
		assert.Equal[ui.Widget](t, root.Focused(), child)
		assert.Equal(t, scroll.Offset, 0.0)
	})
}

func TestPopup_VisitChildren(t *testing.T) {
	child := &block{size: geom.SzU(4.0)}

	assert.Equal(t, childrenOf(&ui.Popup{Child: child}), []ui.Widget{child})
	assert.Empty(t, childrenOf(&ui.Popup{}))
}
