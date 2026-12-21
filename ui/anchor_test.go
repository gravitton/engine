package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ ui.Widget    = (*ui.Anchor)(nil)
	_ ui.Arranger  = (*ui.Anchor)(nil)
	_ ui.Container = (*ui.Anchor)(nil)
)

func TestAnchor_Measure(t *testing.T) {
	t.Run("the size the child asks for", func(t *testing.T) {
		inner := &ui.Anchor{Child: &block{size: geom.Sz(40.0, 20)}}
		g, root := start(t, centered(inner))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, inner).Size(), geom.Sz(40.0, 20))
	})
	t.Run("nothing without a child", func(t *testing.T) {
		inner := &ui.Anchor{}
		g, root := start(t, centered(inner))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, inner), geom.BoxFromMin(geom.Pt(320.0, 180), geom.Size[float64]{}))
	})
}

func TestAnchor_Arrange(t *testing.T) {
	cases := []struct {
		name   string
		x, y   ui.Align
		bounds geom.Box[float64]
	}{
		{"centers the child by default", ui.AlignCenter, ui.AlignCenter, geom.BoxFromMin(geom.Pt(300.0, 170), geom.Sz(40.0, 20))},
		{"puts the child at the start", ui.AlignStart, ui.AlignStart, geom.BoxFromMin(geom.Pt(0.0, 0), geom.Sz(40.0, 20))},
		{"puts the child at the end", ui.AlignEnd, ui.AlignEnd, geom.BoxFromMin(geom.Pt(600.0, 340), geom.Sz(40.0, 20))},
		{"stretches the child over the whole bounds", ui.AlignFill, ui.AlignFill, geom.BoxFromSize(geom.Sz(640.0, 360))},
		{"aligns each axis on its own", ui.AlignStart, ui.AlignEnd, geom.BoxFromMin(geom.Pt(0.0, 340), geom.Sz(40.0, 20))},
		{"centers the child for an alignment of no name", ui.Align(99), ui.Align(99), geom.BoxFromMin(geom.Pt(300.0, 170), geom.Sz(40.0, 20))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			child := &block{size: geom.Sz(40.0, 20)}
			g, root := start(t, func(*engine.Textures) ui.Widget {
				return &ui.Anchor{Child: child, X: c.x, Y: c.y}
			})

			g.Step(1)
			assert.Equal(t, boundsOf(t, g, root, child), c.bounds)
		})
	}
	t.Run("puts the corner of the child on whole points", func(t *testing.T) {
		child := &block{size: geom.Sz(41.0, 21)}
		g, root := start(t, centered(child))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, child).Min, geom.Pt(300.0, 170))
	})
	t.Run("arranges nothing without a child", func(t *testing.T) {
		g, root := start(t, func(*engine.Textures) ui.Widget {
			return &ui.Anchor{}
		})
		hovered := hovering(root)

		g.Step(1)
		assert.Nil(t, *hovered)
	})
}

func TestAnchor_VisitChildren(t *testing.T) {
	t.Run("passes the child", func(t *testing.T) {
		child := &block{size: geom.SzU(4.0)}

		assert.Equal(t, childrenOf(&ui.Anchor{Child: child}), []ui.Widget{child})
	})
	t.Run("passes none for no child", func(t *testing.T) {
		assert.Empty(t, childrenOf(&ui.Anchor{}))
	})
}
