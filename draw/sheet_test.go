package draw_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

func TestSheet_Sprite(t *testing.T) {
	texture := draw.Texture{ID: 2, Size: geom.Sz(64, 48)}
	sheet := draw.Sheet{Texture: texture, Cell: geom.Sz(16, 12)}

	t.Run("cuts the top left cell", func(t *testing.T) {
		assert.Equal(t, sheet.Sprite(0, 0), draw.Sprite{Texture: texture, Region: geom.BoxFromSize(geom.Sz(16, 12))})
	})
	t.Run("steps a column across and a row down", func(t *testing.T) {
		assert.Equal(t, sheet.Sprite(3, 2).Region, geom.Bx(geom.Pt(48, 24), geom.Pt(64, 36)))
	})
	t.Run("cuts every cell of the size", func(t *testing.T) {
		for row := range 4 {
			for column := range 4 {
				assert.Equal(t, sheet.Sprite(column, row).Region.Size(), sheet.Cell)
			}
		}
	})
	t.Run("tiles the texture without gaps", func(t *testing.T) {
		assert.Equal(t, sheet.Sprite(0, 0).Region.Union(sheet.Sprite(3, 3).Region), geom.BoxFromSize(texture.Size))
		assert.Equal(t, sheet.Sprite(1, 0).Region.Min, geom.Pt(sheet.Sprite(0, 0).Region.Max.X, 0))
	})
	t.Run("leaves a cell past the texture where it falls", func(t *testing.T) {
		assert.Equal(t, sheet.Sprite(-1, 5).Region, geom.Bx(geom.Pt(-16, 60), geom.Pt(0, 72)))
	})
}
