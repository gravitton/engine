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
	assert.Equal(t, slices.Collect(root.Theme.Label.Font.Texts(g.Commands())), []string{"Hi"})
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
