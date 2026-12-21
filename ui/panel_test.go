package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ ui.Widget    = (*ui.Panel)(nil)
	_ ui.Arranger  = (*ui.Panel)(nil)
	_ ui.Container = (*ui.Panel)(nil)
	_ ui.Handler   = (*ui.Panel)(nil)
)

func TestPanel_Measure(t *testing.T) {
	t.Run("the size of the child with the padding around it", func(t *testing.T) {
		panel := &ui.Panel{Child: &block{size: geom.Sz(40.0, 20)}}
		g, root := start(t, centered(panel))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, panel).Size(), geom.Sz(48.0, 28))
	})
	t.Run("offers the child the available size within the padding", func(t *testing.T) {
		child := &probe{size: geom.Sz(40.0, 20)}
		g, _ := start(t, centered(&ui.Panel{Child: child}))

		g.Step(1)
		assert.Equal(t, child.available, geom.Sz(632.0, 352))
	})
	t.Run("the padding alone without a child", func(t *testing.T) {
		panel := &ui.Panel{}
		g, root := start(t, centered(panel))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, panel).Size(), geom.Sz(8.0, 8))
	})
	t.Run("the padding of its own style", func(t *testing.T) {
		panel := &ui.Panel{Child: &block{size: geom.Sz(40.0, 20)}, Style: &ui.PanelStyle{Padding: geom.PadU(10.0)}}
		g, root := start(t, centered(panel))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, panel).Size(), geom.Sz(60.0, 40))
	})
}

func TestPanel_Arrange(t *testing.T) {
	child := &block{size: geom.Sz(40.0, 20)}
	panel := &ui.Panel{Child: child}
	g, root := start(t, centered(panel))

	g.Step(1)
	assert.Equal(t, boundsOf(t, g, root, child), boundsOf(t, g, root, panel).Inset(geom.PadU(4.0)))
}

func TestPanel_VisitChildren(t *testing.T) {
	t.Run("passes the child", func(t *testing.T) {
		child := &block{size: geom.SzU(4.0)}

		assert.Equal(t, childrenOf(&ui.Panel{Child: child}), []ui.Widget{child})
	})
	t.Run("passes none for no child", func(t *testing.T) {
		assert.Empty(t, childrenOf(&ui.Panel{}))
	})
}

func TestPanel_Draw(t *testing.T) {
	panel := &ui.Panel{Child: &block{size: geom.Sz(40.0, 20)}}
	g, root := start(t, centered(panel))

	g.Step(1)
	corner := boundsOf(t, g, root, panel).Min
	picture := g.Capture()
	assert.Equal(t, picture.RGBAAt(int(corner.X)+1, int(corner.Y)+1), opaque(panelFill))
	assert.Equal(t, picture.RGBAAt(int(corner.X)-1, int(corner.Y)-1), opaque(background))
}

func TestPanel_Handle(t *testing.T) {
	t.Run("takes the pointer over it from what lies under the interface", func(t *testing.T) {
		panel := &ui.Panel{Child: &block{size: geom.Sz(40.0, 20)}}
		g, root := start(t, centered(panel))
		hovered := hovering(root)

		g.Input.Cursor = boundsOf(t, g, root, panel).Center()
		g.Step(1)
		assert.Equal[ui.Widget](t, *hovered, panel)
	})
	t.Run("leaves every event to the handlers holding it", func(t *testing.T) {
		var held []string
		panel := &ui.Panel{Child: &block{size: geom.Sz(40.0, 20)}}
		listener := &ui.Listener{Child: panel, OnEvent: func(event *ui.Event) {
			held = append(held, event.Kind.String())
		}}
		g, root := start(t, centered(listener))

		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, panel).Center())
		assert.Equal(t, held, []string{"press", "release", "click"})
	})
}
