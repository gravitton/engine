package ui_test

import (
	"slices"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ ui.Widget          = (*ui.Scroll)(nil)
	_ ui.Arranger        = (*ui.Scroll)(nil)
	_ ui.Container       = (*ui.Scroll)(nil)
	_ ui.Handler         = (*ui.Scroll)(nil)
	_ engine.Snapshotter = (*ui.Scroll)(nil)
)

func TestScroll_Measure(t *testing.T) {
	cases := []struct {
		name   string
		scroll *ui.Scroll
		size   geom.Size[float64]
	}{
		{"its size", &ui.Scroll{Child: &block{size: geom.Sz(40.0, 300)}, Size: geom.Sz(100.0, 50)}, geom.Sz(100.0, 50)},
		{"the child and the bar beside it on an axis of zero", &ui.Scroll{Child: &block{size: geom.Sz(40.0, 300)}, Size: geom.Sz(0.0, 50)}, geom.Sz(46.0, 50)},
		{"nothing on an axis of zero without a child", &ui.Scroll{Size: geom.Sz(0.0, 50)}, geom.Sz(0.0, 50)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g, root := start(t, centered(c.scroll))

			g.Step(1)
			assert.Equal(t, boundsOf(t, g, root, c.scroll).Size(), c.size)
		})
	}
	t.Run("offers the child the width the bar leaves and any height", func(t *testing.T) {
		child := &probe{size: geom.Sz(40.0, 300)}
		g, _ := start(t, centered(&ui.Scroll{Child: child, Size: geom.Sz(100.0, 50)}))

		g.Step(1)
		assert.Equal(t, child.available.Width, 94.0)
		assert.Greater(t, child.available.Height, 1e300)
	})
}

func TestScroll_Arrange(t *testing.T) {
	t.Run("gives the child the width the bar leaves and its height, moved up by the offset", func(t *testing.T) {
		child := &block{size: geom.Sz(40.0, 300)}
		scroll := &ui.Scroll{Child: child, Size: geom.Sz(100.0, 50), Offset: 30}
		g, root := start(t, centered(scroll))

		g.Step(1)
		corner := boundsOf(t, g, root, scroll).Min
		assert.Equal(t, boundsOf(t, g, root, child), geom.BoxFromMin(corner.AddXY(0, -30), geom.Sz(94.0, 300)))
	})
	t.Run("keeps the offset within how far the child passes the scroll", func(t *testing.T) {
		scroll := &ui.Scroll{Child: &block{size: geom.Sz(40.0, 300)}, Size: geom.Sz(100.0, 50), Offset: 900}
		g, _ := start(t, centered(scroll))

		g.Step(1)
		assert.Equal(t, scroll.Offset, 250.0)
		scroll.Offset = -5
		g.Step(1)
		assert.Equal(t, scroll.Offset, 0.0)
	})
	t.Run("hits no child where it lies outside the scroll", func(t *testing.T) {
		first, second := &probe{size: geom.Sz(40.0, 40)}, &probe{size: geom.Sz(40.0, 40)}
		scroll := &ui.Scroll{Child: &ui.Column{Children: []ui.Widget{first, second}}, Size: geom.Sz(100.0, 50)}
		g, root := start(t, centered(scroll))
		hovered := hovering(root)

		g.Step(1)
		hidden := boundsOf(t, g, root, second).Max.AddXY(-2, -2)
		g.Input.Cursor = hidden
		g.Step(1)
		assert.Nil(t, *hovered)
		g.Input.Cursor = boundsOf(t, g, root, second).Min.AddXY(2, 2)
		g.Step(1)
		assert.Equal[ui.Widget](t, *hovered, second)
	})
	t.Run("clips what its child draws to the scroll", func(t *testing.T) {
		scroll := &ui.Scroll{Child: &ui.Label{Text: "Hi"}, Size: geom.Sz(100.0, 50)}
		g, root := start(t, centered(scroll))

		g.Step(1)
		clip := boundsOf(t, g, root, scroll).Int()
		assert.NotEmpty(t, g.Commands())
		for _, command := range g.Commands() {
			assert.Equal(t, command.Style.Clip, draw.ClipTo(clip))
		}
	})
	t.Run("draws nothing of a scroll within another it lies beyond", func(t *testing.T) {
		inner := &ui.Scroll{Child: &ui.Label{Text: "Hi"}, Size: geom.Sz(40.0, 20)}
		outer := &ui.Scroll{Child: &ui.Column{Children: []ui.Widget{&block{size: geom.Sz(40.0, 200)}, inner}}, Size: geom.Sz(100.0, 50)}
		g, root := start(t, centered(outer))

		g.Step(1)
		assert.Empty(t, slices.Collect(root.Theme.Label.Font.Texts(g.Annotations(), g.Commands())))
	})
	t.Run("arranges nothing without a child", func(t *testing.T) {
		scroll := &ui.Scroll{Size: geom.Sz(100.0, 50)}
		g, root := start(t, centered(scroll))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, scroll).Size(), geom.Sz(100.0, 50))
	})
}

func TestScroll_VisitChildren(t *testing.T) {
	t.Run("passes the child", func(t *testing.T) {
		child := &block{size: geom.SzU(4.0)}

		assert.Equal(t, childrenOf(&ui.Scroll{Child: child}), []ui.Widget{child})
	})
	t.Run("passes none for no child", func(t *testing.T) {
		assert.Empty(t, childrenOf(&ui.Scroll{}))
	})
}

func TestScroll_Draw(t *testing.T) {
	t.Run("draws the bar and the thumb over the part shown, while the child is longer", func(t *testing.T) {
		scroll := &ui.Scroll{Child: &block{size: geom.Sz(40.0, 200)}, Size: geom.Sz(100.0, 50), Offset: 50}
		g, root := start(t, centered(scroll))

		g.Step(1)
		bounds := boundsOf(t, g, root, scroll)
		picture := g.Capture()
		x := int(bounds.Max.X) - 3
		assert.Equal(t, picture.RGBAAt(x, int(bounds.Min.Y)+2), opaque(panelFill))
		assert.Equal(t, picture.RGBAAt(x, int(bounds.Min.Y)+18), opaque(markFill))
	})
	t.Run("draws in a style of its own", func(t *testing.T) {
		var scroll *ui.Scroll
		g, root := start(t, func(textures *engine.Textures) ui.Widget {
			style := ui.ScrollStyle{Bar: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: labelText}), Width: 6}
			scroll = &ui.Scroll{Child: &block{size: geom.Sz(40.0, 200)}, Size: geom.Sz(100.0, 50), Style: &style}

			return &ui.Anchor{Child: scroll}
		})

		g.Step(1)
		bounds := boundsOf(t, g, root, scroll)
		assert.Equal(t, g.Capture().RGBAAt(int(bounds.Max.X)-3, int(bounds.Max.Y)-2), opaque(labelText))
	})
	t.Run("draws no bar while the child fits", func(t *testing.T) {
		g, _ := start(t, centered(&ui.Scroll{Child: &block{size: geom.Sz(40.0, 20)}, Size: geom.Sz(100.0, 50)}))

		g.Step(1)
		assert.Empty(t, g.Commands())
	})
}

func TestScroll_Handle(t *testing.T) {
	t.Run("scrolls the child by the wheel, a step a notch", func(t *testing.T) {
		scroll := &ui.Scroll{Child: &block{size: geom.Sz(40.0, 300)}, Size: geom.Sz(100.0, 50)}
		g, root := start(t, centered(scroll))

		g.Scroll(-2, boundsOf(t, g, root, scroll).Center())
		assert.Equal(t, scroll.Offset, 40.0)
		g.Scroll(1, boundsOf(t, g, root, scroll).Center())
		assert.Equal(t, scroll.Offset, 20.0)
	})
	t.Run("leaves the wheel to the scrolls holding it where it does not move", func(t *testing.T) {
		inner := &ui.Scroll{Child: &block{size: geom.Sz(40.0, 300)}, Size: geom.Sz(60.0, 50)}
		outer := &ui.Scroll{Child: &ui.Column{Children: []ui.Widget{inner, &block{size: geom.Sz(40.0, 300)}}}, Size: geom.Sz(100.0, 80)}
		g, root := start(t, centered(outer))

		g.Scroll(1, boundsOf(t, g, root, inner).Center())
		assert.Equal(t, outer.Offset, 0.0)
		g.Scroll(-1, boundsOf(t, g, root, inner).Center())
		assert.Equal(t, inner.Offset, 20.0)
		assert.Equal(t, outer.Offset, 0.0)
		inner.Offset = 250
		g.Scroll(-1, boundsOf(t, g, root, inner).Center())
		assert.Equal(t, outer.Offset, 20.0)
	})
	t.Run("scrolls within its own height where the wheel goes to a handler it holds", func(t *testing.T) {
		scroll := &ui.Scroll{Child: &ui.Panel{Child: &block{size: geom.Sz(40.0, 300)}}, Size: geom.Sz(100.0, 50)}
		g, root := start(t, centered(scroll))

		g.Scroll(-20, boundsOf(t, g, root, scroll).Center())
		assert.Equal(t, scroll.Offset, 258.0)
	})
	t.Run("leaves the wheel at its end to the scrolls holding it, over a handler it holds", func(t *testing.T) {
		inner := &ui.Scroll{Child: &ui.Panel{Child: &block{size: geom.Sz(40.0, 300)}}, Size: geom.Sz(60.0, 50)}
		outer := &ui.Scroll{Child: &ui.Column{Children: []ui.Widget{inner, &block{size: geom.Sz(40.0, 300)}}}, Size: geom.Sz(100.0, 80)}
		g, root := start(t, centered(outer))

		inner.Offset = 258
		g.Scroll(-1, boundsOf(t, g, root, inner).Center())
		assert.Equal(t, inner.Offset, 258.0)
		assert.Equal(t, outer.Offset, 20.0)
	})
	t.Run("leaves the events of the pointer to the handlers holding it", func(t *testing.T) {
		held := heardOver(t, &ui.Scroll{Child: &block{size: geom.Sz(40.0, 300)}, Size: geom.Sz(100.0, 50)}, input.MouseButtonLeft)

		assert.Equal(t, held, []string{"press", "release", "click"})
	})
}

func TestScroll_Snapshot(t *testing.T) {
	scroll := &ui.Scroll{Offset: 12}
	capture := captureOf(scroll)

	scroll.Offset = 0
	restore(t, capture, scroll)
	assert.Equal(t, scroll.Offset, 12.0)
}
