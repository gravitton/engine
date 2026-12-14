package ui

import (
	"math"

	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

// ProgressBar is a track filled in part by its value: from the left along a horizontal bar, up a
// vertical one from the bottom.
type ProgressBar struct {
	// Value is the part of the bar filled, from nothing to the whole; a value outside them is
	// kept within, and NaN fills nothing.
	Value float64
	// Axis is the axis the bar fills along.
	Axis geom.Axis
	// Length is the length of the bar along its axis, in points.
	Length float64
	// Style replaces the progress bar style of the theme where it is not nil.
	Style *ProgressBarStyle
}

// Measure returns the length along the axis and the thickness of the style across it.
//
//engine:simulation
func (p *ProgressBar) Measure(layout *Layout, _ geom.Size[float64]) geom.Size[float64] {
	return p.Axis.Size(p.Length, p.style(layout.Theme()).Thickness)
}

// Draw records the track over the bounds and the fill over the part of them the value fills.
func (p *ProgressBar) Draw(painter *Painter, bounds geom.Box[float64], _ State) {
	style := p.style(painter.Theme())
	filled := p.filled()
	fill := geom.BoxFromMin(bounds.Min, geom.Sz(float64(bounds.Width()*filled), bounds.Height()))
	if p.Axis == geom.AxisVertical {
		fill = geom.BoxFromMax(bounds.Max, geom.Sz(bounds.Width(), float64(bounds.Height()*filled)))
	}

	painter.NineSlice(style.Track, bounds, painter.Style(draw.Color{}))
	painter.NineSlice(style.Fill, fill, painter.Style(draw.Color{}))
}

// style returns the style of the bar, its own or the theme's.
//
//engine:simulation
func (p *ProgressBar) style(theme *Theme) *ProgressBarStyle {
	if p.Style != nil {
		return p.Style
	}

	return &theme.ProgressBar
}

// filled returns the value kept between nothing and the whole, and nothing for NaN.
func (p *ProgressBar) filled() float64 {
	if math.IsNaN(p.Value) {
		return 0
	}

	return min(max(p.Value, 0), 1)
}
