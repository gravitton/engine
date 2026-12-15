package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/geometry/geomtest"
)

func TestNineSlice_Draw(t *testing.T) {
	sprite := draw.SolidSprite(geom.Sz(9, 9))

	t.Run("cuts the sprite into nine parts, the corners one point a texel", func(t *testing.T) {
		var target enginetest.Target
		ui.NineSlice{Sprite: sprite, Insets: geom.PadU(3)}.Draw(&target, geom.BoxFromSize(geom.Sz(30.0, 20)), draw.Style{})

		assert.Equal(t, regionsOf(target.Commands), []geom.Box[int]{
			box(0, 0, 3, 3), box(3, 0, 6, 3), box(6, 0, 9, 3),
			box(0, 3, 3, 6), box(3, 3, 6, 6), box(6, 3, 9, 6),
			box(0, 6, 3, 9), box(3, 6, 6, 9), box(6, 6, 9, 9),
		})
		assertCovered(t, target.Commands, []geom.Box[float32]{
			boxOf(0, 0, 3, 3), boxOf(3, 0, 27, 3), boxOf(27, 0, 30, 3),
			boxOf(0, 3, 3, 17), boxOf(3, 3, 27, 17), boxOf(27, 3, 30, 17),
			boxOf(0, 17, 3, 20), boxOf(3, 17, 27, 20), boxOf(27, 17, 30, 20),
		})
	})
	t.Run("draws in the style", func(t *testing.T) {
		var target enginetest.Target
		style := draw.Style{Order: 3, Tint: draw.RGB(1, 2, 3)}
		ui.NineSlice{Sprite: sprite, Insets: geom.PadU(3)}.Draw(&target, geom.BoxFromSize(geom.Sz(30.0, 20)), style)

		for _, command := range target.Commands {
			assert.Equal(t, command.Style, style)
		}
	})
	t.Run("shrinks the insets in proportion where the bounds are smaller", func(t *testing.T) {
		var target enginetest.Target
		ui.NineSlice{Sprite: sprite, Insets: geom.PadU(3)}.Draw(&target, geom.BoxFromSize(geom.Sz(4.0, 12)), draw.Style{})

		commands := target.Commands
		assertCovered(t, commands[:1], []geom.Box[float32]{boxOf(0, 0, 2, 2)})
		assertCovered(t, commands[len(commands)-1:], []geom.Box[float32]{boxOf(2, 10, 4, 12)})
	})
	t.Run("leaves out the parts of no area", func(t *testing.T) {
		var target enginetest.Target
		ui.NineSlice{Sprite: sprite, Insets: geom.PadU(3)}.Draw(&target, geom.BoxFromSize(geom.Sz(6.0, 12)), draw.Style{})

		assert.Length(t, target.Commands, 6)
	})
	t.Run("stretches the whole sprite with no insets", func(t *testing.T) {
		var target enginetest.Target
		ui.NineSlice{Sprite: sprite}.Draw(&target, geom.BoxFromSize(geom.Sz(30.0, 20)), draw.Style{})

		assertCovered(t, target.Commands, []geom.Box[float32]{boxOf(0, 0, 30, 20)})
	})
	t.Run("draws nothing over bounds inside out", func(t *testing.T) {
		var target enginetest.Target
		ui.NineSlice{Sprite: sprite, Insets: geom.PadU(3)}.Draw(&target, geom.Box[float64]{Min: geom.Pt(10.0, 10), Max: geom.Pt(0.0, 0)}, draw.Style{})

		assert.Empty(t, target.Commands)
	})
	t.Run("draws nothing for the zero value", func(t *testing.T) {
		var target enginetest.Target
		ui.NineSlice{}.Draw(&target, geom.BoxFromSize(geom.Sz(30.0, 20)), draw.Style{})

		assert.Empty(t, target.Commands)
	})
}

// assertCovered checks the boxes the sprites of the commands cover, in their order, within the
// precision of the float32 a command keeps its transform in.
func assertCovered(t *testing.T, commands []draw.Command, expected []geom.Box[float32]) {
	t.Helper()
	assert.Length(t, commands, len(expected))
	for i, command := range commands {
		size := command.Sprite.Region.Size().Cast[float32]()
		transform := command.Transform
		covered := geom.BoxFromCenter(geom.Pt(transform.C, transform.F), geom.Sz(transform.A*size.Width, transform.E*size.Height))
		geomtest.AssertBox(t, covered, expected[i])
	}
}

// regionsOf returns the regions of the sprites of the commands, in their order.
func regionsOf(commands []draw.Command) []geom.Box[int] {
	regions := make([]geom.Box[int], len(commands))
	for i, command := range commands {
		regions[i] = command.Sprite.Region
	}

	return regions
}

// box returns the box of texels from the corner to the corner.
func box(minX, minY, maxX, maxY int) geom.Box[int] {
	return geom.BoxFromMinMax(geom.Pt(minX, minY), geom.Pt(maxX, maxY))
}

// boxOf returns the box of points from the corner to the corner.
func boxOf(minX, minY, maxX, maxY float32) geom.Box[float32] {
	return geom.BoxFromMinMax(geom.Pt(minX, minY), geom.Pt(maxX, maxY))
}
