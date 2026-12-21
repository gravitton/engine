package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ ui.Widget    = (*ui.Expanded)(nil)
	_ ui.Arranger  = (*ui.Expanded)(nil)
	_ ui.Container = (*ui.Expanded)(nil)
)

func TestExpanded_Measure(t *testing.T) {
	t.Run("the size the child asks for", func(t *testing.T) {
		expanded := &ui.Expanded{Child: &block{size: geom.Sz(40.0, 20)}}
		g, root := start(t, centered(expanded))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, expanded).Size(), geom.Sz(40.0, 20))
	})
	t.Run("nothing without a child", func(t *testing.T) {
		expanded := &ui.Expanded{}
		g, root := start(t, centered(expanded))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, expanded).Size(), geom.Size[float64]{})
	})
}

func TestExpanded_Arrange(t *testing.T) {
	t.Run("takes what length its siblings leave in a row, and what its child asks for across", func(t *testing.T) {
		child := &block{size: geom.Sz(10.0, 20)}
		expanded := &ui.Expanded{Child: child}
		g, root := start(t, filled(&ui.Row{Children: []ui.Widget{&block{size: geom.Sz(100.0, 40)}, expanded}, Spacing: 10}))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, child), geom.BoxFromMin(geom.Pt(110.0, 170), geom.Sz(530.0, 20)))
	})
	t.Run("shares the length its siblings leave in a column by the weights", func(t *testing.T) {
		light, heavy := &ui.Expanded{Child: &block{}}, &ui.Expanded{Child: &block{}, Weight: 3}
		g, root := start(t, filled(&ui.Column{Children: []ui.Widget{&block{size: geom.Sz(10.0, 40)}, light, nil, heavy}}))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, light).Size().Height, 80.0)
		assert.Equal(t, boundsOf(t, g, root, heavy).Min.Y, 120.0)
		assert.Equal(t, boundsOf(t, g, root, heavy).Size().Height, 240.0)
	})
	t.Run("takes nothing where its siblings pass the length", func(t *testing.T) {
		expanded := &ui.Expanded{Child: &block{size: geom.Sz(10.0, 20)}}
		g, root := start(t, filled(&ui.Row{Children: []ui.Widget{&block{size: geom.Sz(700.0, 40)}, expanded}}))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, expanded).Size().Width, 0.0)
	})
	t.Run("arranges nothing without a child", func(t *testing.T) {
		expanded := &ui.Expanded{}
		g, root := start(t, filled(&ui.Row{Children: []ui.Widget{expanded}}))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, expanded).Size().Width, 640.0)
	})
}

func TestExpanded_VisitChildren(t *testing.T) {
	t.Run("passes the child", func(t *testing.T) {
		child := &block{size: geom.SzU(4.0)}

		assert.Equal(t, childrenOf(&ui.Expanded{Child: child}), []ui.Widget{child})
	})
	t.Run("passes none for no child", func(t *testing.T) {
		assert.Empty(t, childrenOf(&ui.Expanded{}))
	})
}

// filled returns a tree of the widget stretched over the whole screen.
func filled(widget ui.Widget) func(*engine.Textures) ui.Widget {
	return func(*engine.Textures) ui.Widget {
		return &ui.Anchor{Child: widget, X: ui.AlignFill, Y: ui.AlignFill}
	}
}
