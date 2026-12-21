package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ ui.Widget    = (*ui.Overlay)(nil)
	_ ui.Arranger  = (*ui.Overlay)(nil)
	_ ui.Container = (*ui.Overlay)(nil)
)

func TestOverlay_Measure(t *testing.T) {
	overlay := &ui.Overlay{Children: []ui.Widget{&block{size: geom.Sz(40.0, 10)}, nil, &block{size: geom.Sz(20.0, 30)}}}
	g, root := start(t, centered(overlay))

	g.Step(1)
	assert.Equal(t, boundsOf(t, g, root, overlay).Size(), geom.Sz(40.0, 30))
}

func TestOverlay_Arrange(t *testing.T) {
	t.Run("gives every child the bounds of the overlay", func(t *testing.T) {
		first, second := &block{size: geom.Sz(40.0, 10)}, &block{size: geom.Sz(20.0, 30)}
		overlay := &ui.Overlay{Children: []ui.Widget{first, nil, second}}
		g, root := start(t, centered(overlay))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, first), boundsOf(t, g, root, overlay))
		assert.Equal(t, boundsOf(t, g, root, second), boundsOf(t, g, root, overlay))
	})
	t.Run("hits the last child first", func(t *testing.T) {
		bottom, top := &probe{size: geom.Sz(40.0, 20)}, &probe{size: geom.Sz(40.0, 20)}
		overlay := &ui.Overlay{Children: []ui.Widget{bottom, top}}
		g, root := start(t, centered(overlay))
		hovered := hovering(root)

		g.Input.Cursor = boundsOf(t, g, root, overlay).Center()
		g.Step(1)
		assert.Equal[ui.Widget](t, *hovered, top)
	})
}

func TestOverlay_VisitChildren(t *testing.T) {
	first, second := &block{size: geom.SzU(4.0)}, &block{size: geom.SzU(8.0)}

	assert.Equal(t, childrenOf(&ui.Overlay{Children: []ui.Widget{first, nil, second}}), []ui.Widget{first, second})
}
