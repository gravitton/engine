package ui

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
)

// Painter is what a widget draws through: the target of the root, its theme, and the order of its
// style and the clip of the widget drawn.
type Painter struct {
	target engine.Target
	theme  *Theme
	order  int32
	clip   geom.Box[int]
}

// Theme returns the theme of the root.
func (p *Painter) Theme() *Theme {
	return p.theme
}

// Target returns the target the root draws onto, for what a widget draws itself.
func (p *Painter) Target() engine.Target {
	return p.target
}

// Style returns the style of the root with the tint, clipped to the scroll the widget drawn is in.
func (p *Painter) Style(tint draw.Color) draw.Style {
	return draw.Style{Order: p.order, Tint: tint, Clip: p.clip}
}

// StyleWithin returns the style of the root with the tint, clipped to the bounds within the scroll
// the widget drawn is in, which hides all where they share nothing.
func (p *Painter) StyleWithin(tint draw.Color, bounds geom.Box[float64]) draw.Style {
	style := p.Style(tint)
	inside := bounds.Int()
	if p.clip.IsZero() {
		style.Clip = inside

		return style
	}

	common, ok := p.clip.ClipBox(inside)
	if !ok {
		style.Clip = geom.BoxFromMin(inside.Min.AddXY(1, 1), geom.Size[int]{})

		return style
	}

	style.Clip = common

	return style
}

// NineSlice records the nine-slice stretched over the bounds in the style.
func (p *Painter) NineSlice(image NineSlice, bounds geom.Box[float64], style draw.Style) {
	image.Draw(p.target, bounds, style)
}

// Text records the line in the font centered in the bounds in the style, on whole points so it
// stays sharp.
func (p *Painter) Text(font text.Font, line string, bounds geom.Box[float64], style draw.Style) {
	corner := geom.BoxFromCenter(bounds.Center(), font.Measure(line)).Min.Round()

	font.Draw(p.target, line, geom.TranslationMatrix(corner.XY()), style)
}
