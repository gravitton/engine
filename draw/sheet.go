package draw

import geom "github.com/gravitton/geometry"

// Sheet is a texture cut into a grid of cells of one size, from its top left corner. The zero
// value is plain white cut into cells of no size.
type Sheet struct {
	// Texture is the texture the cells are cut from.
	Texture Texture
	// Cell is the size of a cell in texels.
	Cell geom.Size[int]
}

// Sprite returns the sprite of the cell at the column and the row, counted from zero at the top
// left corner. It does not check that the cell lies within the texture.
func (s Sheet) Sprite(column, row int) Sprite {
	at := geom.Pt(column*s.Cell.Width, row*s.Cell.Height)

	return Sprite{Texture: s.Texture, Region: geom.BoxFromMin(at, s.Cell)}
}
