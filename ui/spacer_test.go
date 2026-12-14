package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var _ ui.Widget = (*ui.Spacer)(nil)

func TestSpacer_Measure(t *testing.T) {
	spacer := &ui.Spacer{}
	g, root := start(t, centered(spacer))

	g.Step(1)
	assert.Equal(t, boundsOf(t, g, root, spacer).Size(), geom.Size[float64]{})
}

func TestSpacer_Arrange(t *testing.T) {
	t.Run("pushes the widgets after it to the end of a row", func(t *testing.T) {
		last := &block{size: geom.Sz(40.0, 20)}
		g, root := start(t, filled(&ui.Row{Children: []ui.Widget{&block{size: geom.Sz(40.0, 20)}, &ui.Spacer{}, last}}))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, last).Max.X, 640.0)
	})
	t.Run("shares the length by the weights", func(t *testing.T) {
		middle := &block{size: geom.Sz(40.0, 20)}
		g, root := start(t, filled(&ui.Row{Children: []ui.Widget{&ui.Spacer{Weight: 3}, middle, &ui.Spacer{}}}))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, middle).Min.X, 450.0)
	})
}
