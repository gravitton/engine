package ui

import geom "github.com/gravitton/geometry"

// Image is a picture, a nine-slice stretched over its bounds.
type Image struct {
	// NineSlice is the picture drawn.
	NineSlice NineSlice
	// Size is the size the image asks for; the zero size asks for the size of the sprite.
	Size geom.Size[float64]
	// Style replaces the image style of the theme where it is not nil.
	Style *ImageStyle
}

// Measure returns the size of the image.
//
//engine:simulation
func (i *Image) Measure(*Layout, geom.Size[float64]) geom.Size[float64] {
	if i.Size.IsZero() {
		return i.NineSlice.Sprite.Region.Size().Float()
	}

	return i.Size
}

// Draw records the picture stretched over the bounds, tinted and read through the filter of the
// style.
func (i *Image) Draw(painter *Painter, bounds geom.Box[float64], _ State) {
	style := i.style(painter.Theme())
	drawn := painter.Style(style.Tint)
	drawn.Filter = style.Filter

	painter.NineSlice(i.NineSlice, bounds, drawn)
}

// style returns the style of the image, its own or the theme's.
func (i *Image) style(theme *Theme) *ImageStyle {
	if i.Style != nil {
		return i.Style
	}

	return &theme.Image
}
