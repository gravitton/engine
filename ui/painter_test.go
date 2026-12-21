package ui_test

import (
	"slices"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

func TestPainter_Theme(t *testing.T) {
	var theme *ui.Theme
	g, root := start(t, centered(&painted{paint: func(painter *ui.Painter, _ geom.Box[float64]) {
		theme = painter.Theme()
	}}))

	g.Step(1)
	assert.Same(t, theme, &root.Theme)
}

func TestPainter_Target(t *testing.T) {
	g, _ := start(t, centered(&painted{paint: func(painter *ui.Painter, bounds geom.Box[float64]) {
		painter.Target().Draw(draw.UnitSprite(), bounds.Matrix(), painter.Style(draw.RGB(1, 2, 3)))
	}}))

	g.Step(1)
	assert.Equal(t, tints(g.Commands()), []draw.Color{draw.RGB(1, 2, 3)})
}

func TestPainter_Style(t *testing.T) {
	var style draw.Style
	g, root := start(t, centered(&painted{paint: func(painter *ui.Painter, _ geom.Box[float64]) {
		style = painter.Style(draw.RGB(1, 2, 3))
	}}))
	root.Order = 5

	g.Step(1)
	assert.Equal(t, style, draw.Style{Order: 5, Tint: draw.RGB(1, 2, 3)})
}

func TestPainter_StyleWithin(t *testing.T) {
	t.Run("clips to the bounds in no scroll", func(t *testing.T) {
		var style draw.Style
		inside := geom.BoxFromMin(geom.Pt(10.0, 20), geom.Sz(30.0, 40))
		g, _ := start(t, centered(&painted{paint: func(painter *ui.Painter, _ geom.Box[float64]) {
			style = painter.StyleWithin(draw.RGB(1, 2, 3), inside)
		}}))

		g.Step(1)
		assert.Equal(t, style, draw.Style{Tint: draw.RGB(1, 2, 3), Clip: draw.ClipTo(inside.Int())})
	})
	t.Run("clips to what the bounds share with the scroll", func(t *testing.T) {
		var style draw.Style
		var bounds geom.Box[float64]
		widget := &painted{paint: func(painter *ui.Painter, drawn geom.Box[float64]) {
			bounds = drawn.Translate(geom.Vec(0.0, 15))
			style = painter.StyleWithin(draw.RGB(1, 2, 3), bounds)
		}}
		scroll := &ui.Scroll{Child: widget, Size: geom.Sz(41.0, 30)}
		g, root := start(t, centered(scroll))

		g.Step(1)
		clip := boundsOf(t, g, root, scroll).Int()
		assert.Equal(t, style.Clip, draw.ClipTo(geom.BoxFromMinMax(bounds.Int().Min, geom.Pt(bounds.Int().Max.X, clip.Max.Y))))
	})
	t.Run("hides all where the bounds share nothing with the scroll", func(t *testing.T) {
		var style draw.Style
		widget := &painted{paint: func(painter *ui.Painter, drawn geom.Box[float64]) {
			style = painter.StyleWithin(draw.RGB(1, 2, 3), drawn.Translate(geom.Vec(0.0, 100)))
		}}
		g, _ := start(t, centered(&ui.Scroll{Child: widget, Size: geom.Sz(41.0, 30)}))

		g.Step(1)
		box, bounded := style.Clip.Box()
		assert.True(t, bounded)
		assert.False(t, box.Size().IsPositive())
	})
}

func TestPainter_NineSlice(t *testing.T) {
	g, root := start(t, centered(&painted{paint: func(painter *ui.Painter, bounds geom.Box[float64]) {
		painter.NineSlice(painter.Theme().Panel.Background, bounds, painter.Style(draw.RGB(1, 2, 3)))
	}}))
	root.Order = 5

	g.Step(1)
	assert.NotEmpty(t, g.Commands())
	for _, command := range g.Commands() {
		assert.Equal(t, command.Style.Order, int32(5))
		assert.Equal(t, command.Style.Tint, draw.RGB(1, 2, 3))
	}
}

func TestPainter_Text(t *testing.T) {
	g, root := start(t, centered(&painted{paint: func(painter *ui.Painter, bounds geom.Box[float64]) {
		painter.Text(painter.Theme().Label.Font, "Hi", bounds, painter.Style(draw.RGB(1, 2, 3)))
	}}))

	g.Step(1)
	assert.Equal(t, slices.Collect(root.Theme.Label.Font.Texts(g.Annotations(), g.Commands())), []string{"Hi"})
	assert.Equal(t, g.Commands()[0].Style.Tint, draw.RGB(1, 2, 3))
}

// painted is a widget of a fixed size drawn by a function.
type painted struct {
	paint func(painter *ui.Painter, bounds geom.Box[float64])
}

func (p *painted) Measure(*ui.Layout, geom.Size[float64]) geom.Size[float64] {
	return geom.Sz(41.0, 21)
}

func (p *painted) Draw(painter *ui.Painter, bounds geom.Box[float64], _ ui.State) {
	p.paint(painter, bounds)
}
