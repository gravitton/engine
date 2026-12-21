package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ ui.Widget    = (*ui.Listener)(nil)
	_ ui.Arranger  = (*ui.Listener)(nil)
	_ ui.Container = (*ui.Listener)(nil)
	_ ui.Handler   = (*ui.Listener)(nil)
)

func TestListener_Measure(t *testing.T) {
	t.Run("the size the child asks for", func(t *testing.T) {
		listener := &ui.Listener{Child: &block{size: geom.Sz(40.0, 20)}}
		g, root := start(t, centered(listener))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, listener).Size(), geom.Sz(40.0, 20))
	})
	t.Run("nothing without a child", func(t *testing.T) {
		listener := &ui.Listener{}
		g, root := start(t, centered(listener))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, listener).Size(), geom.Size[float64]{})
	})
}

func TestListener_Arrange(t *testing.T) {
	child := &block{size: geom.Sz(40.0, 20)}
	listener := &ui.Listener{Child: child}
	g, root := start(t, centered(listener))

	g.Step(1)
	assert.Equal(t, boundsOf(t, g, root, child), boundsOf(t, g, root, listener))
}

func TestListener_VisitChildren(t *testing.T) {
	t.Run("passes the child", func(t *testing.T) {
		child := &block{size: geom.SzU(4.0)}

		assert.Equal(t, childrenOf(&ui.Listener{Child: child}), []ui.Widget{child})
	})
	t.Run("passes none for no child", func(t *testing.T) {
		assert.Empty(t, childrenOf(&ui.Listener{}))
	})
}

func TestListener_Handle(t *testing.T) {
	t.Run("hands its own events to OnEvent", func(t *testing.T) {
		var held []string
		listener := &ui.Listener{Child: &block{size: geom.Sz(40.0, 20)}, OnEvent: func(event *ui.Event) {
			held = append(held, event.Kind.String())
		}}
		g, root := start(t, centered(listener))

		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, listener).Center())
		assert.Equal(t, held, []string{"enter", "press", "release", "click"})
	})
	t.Run("calls nothing without OnEvent", func(t *testing.T) {
		listener := &ui.Listener{Child: &block{size: geom.Sz(40.0, 20)}}
		g, root := start(t, centered(listener))
		hovered := hovering(root)

		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, listener).Center())
		assert.Equal[ui.Widget](t, *hovered, listener)
	})
}
