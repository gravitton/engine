package ui

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
)

// Painter is what a widget draws through: the target of the root, its theme, the order of its
// style, the alpha of the frame and the clip of the widget drawn.
type Painter struct {
	target engine.Target
	theme  *Theme
	order  int32
	alpha  float64
	clip   draw.Clip
}

// Theme returns the theme of the root.
func (p *Painter) Theme() *Theme {
	return p.theme
}

// Target returns the target the root draws onto, for what a widget draws itself.
func (p *Painter) Target() engine.Target {
	return p.target
}

// Alpha returns how far the frame is past the last tick, in ticks, for a widget that moves between
// them, as through clock.Interpolated.
func (p *Painter) Alpha() float64 {
	return p.alpha
}

// Style returns the style of the root with the tint, clipped to the scroll the widget drawn is in.
func (p *Painter) Style(tint draw.Color) draw.Style {
	return draw.Style{Order: p.order, Tint: tint, Clip: p.clip}
}

// StyleWithin returns the style of the root with the tint, clipped to the bounds within the scroll
// the widget drawn is in, which hides all where they share nothing.
func (p *Painter) StyleWithin(tint draw.Color, bounds geom.Box[float64]) draw.Style {
	style := p.Style(tint)
	style.Clip = p.clip.ClipBox(bounds.Int())

	return style
}

// NineSlice records the nine-slice stretched over the bounds in the style.
func (p *Painter) NineSlice(image NineSlice, bounds geom.Box[float64], style draw.Style) {
	image.Draw(p.target, bounds, style)
}

// Text records the line in the font centered in the bounds in the style, on whole points so it
// stays sharp.
func (p *Painter) Text(font text.Font, line string, bounds geom.Box[float64], style draw.Style) {
	font.DrawAt(p.target, line, geom.DirectionNone, bounds.Center(), style)
}
