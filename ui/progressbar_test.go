package ui_test

import (
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var _ ui.Widget = (*ui.ProgressBar)(nil)

func TestProgressBar_Measure(t *testing.T) {
	cases := []struct {
		name string
		bar  *ui.ProgressBar
		size geom.Size[float64]
	}{
		{"its length along a horizontal axis, the thickness across", &ui.ProgressBar{Length: 100}, geom.Sz(100.0, 10)},
		{"its length along a vertical axis, the thickness across", &ui.ProgressBar{Axis: geom.AxisVertical, Length: 100}, geom.Sz(10.0, 100)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g, root := start(t, centered(c.bar))

			g.Step(1)
			assert.Equal(t, boundsOf(t, g, root, c.bar).Size(), c.size)
		})
	}
}

func TestProgressBar_Draw(t *testing.T) {
	cases := []struct {
		name          string
		bar           *ui.ProgressBar
		filled, empty geom.Point[float64]
	}{
		{"fills from the left along a horizontal bar", &ui.ProgressBar{Value: 0.25, Length: 100}, geom.Pt(20.0, 5), geom.Pt(30.0, 5)},
		{"fills from the bottom up a vertical bar", &ui.ProgressBar{Value: 0.25, Axis: geom.AxisVertical, Length: 100}, geom.Pt(5.0, 80), geom.Pt(5.0, 70)},
		{"fills the whole bar for a value past it", &ui.ProgressBar{Value: 3, Length: 100}, geom.Pt(99.0, 5), geom.Pt(-1.0, -1)},
		{"fills nothing for a negative value", &ui.ProgressBar{Value: -1, Length: 100}, geom.Pt(-1.0, -1), geom.Pt(1.0, 5)},
		{"fills nothing for NaN", &ui.ProgressBar{Value: math.NaN(), Length: 100}, geom.Pt(-1.0, -1), geom.Pt(1.0, 5)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g, root := start(t, centered(c.bar))

			g.Step(1)
			corner := boundsOf(t, g, root, c.bar).Min
			picture := g.Capture()
			if c.filled.X >= 0 {
				filled := corner.Add(c.filled.Vector())
				assert.Equal(t, picture.RGBAAt(int(filled.X), int(filled.Y)), opaque(markFill))
			}
			if c.empty.X >= 0 {
				empty := corner.Add(c.empty.Vector())
				assert.Equal(t, picture.RGBAAt(int(empty.X), int(empty.Y)), opaque(panelFill))
			}
		})
	}
	t.Run("draws in a style of its own", func(t *testing.T) {
		var bar *ui.ProgressBar
		g, root := start(t, func(textures *engine.Textures) ui.Widget {
			style := ui.ProgressBarStyle{Track: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: labelText}), Thickness: 10}
			bar = &ui.ProgressBar{Length: 100, Style: &style}

			return &ui.Anchor{Child: bar}
		})

		g.Step(1)
		center := boundsOf(t, g, root, bar).Center()
		assert.Equal(t, g.Capture().RGBAAt(int(center.X), int(center.Y)), opaque(labelText))
	})
}
