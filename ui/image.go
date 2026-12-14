package ui

import (
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

// Image is a picture, a nine-slice stretched over its bounds.
type Image struct {
	// NineSlice is the picture drawn.
	NineSlice NineSlice
	// Size is the size the image asks for; the zero size asks for the size of the sprite.
	Size geom.Size[float64]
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

// Draw records the picture stretched over the bounds.
func (i *Image) Draw(painter *Painter, bounds geom.Box[float64], _ State) {
	painter.NineSlice(i.NineSlice, bounds, painter.Style(draw.Color{}))
}
