package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestLayout_Theme(t *testing.T) {
	target := &probe{size: geom.Sz(40.0, 20)}
	g, root := start(t, centered(target))

	g.Step(1)
	assert.Same(t, target.theme, &root.Theme)
}

func TestLayout_Measure(t *testing.T) {
	target := &probe{size: geom.Sz(40.0, 20)}
	g, root := start(t, centered(&holder{child: target}))

	g.Step(1)
	assert.Equal(t, boundsOf(t, g, root, target).Size(), geom.Sz(40.0, 20))
}

func TestLayout_Arrange(t *testing.T) {
	t.Run("gives the widget the bounds", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		outer := &holder{child: target}
		g, root := start(t, centered(outer))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, target), boundsOf(t, g, root, outer))
	})
	t.Run("hits the handler drawn last where handlers overlap", func(t *testing.T) {
		inner := &probe{size: geom.Sz(40.0, 20)}
		outer := &holder{child: inner}
		g, root := start(t, centered(outer))

		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, inner).Center())
		assert.Equal(t, inner.events, []string{"enter None", "press Left", "release Left", "click Left"})
		assert.Equal(t, outer.events, []string{"press Left", "release Left", "click Left"})
	})
}
