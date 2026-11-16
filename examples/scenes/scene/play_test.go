package scene_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/scenes/scene"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestPlay_Tick(t *testing.T) {
	t.Run("steers the crate right with the right arrow held", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})
		g.Input.Keys = input.SetOf(input.KeyArrowRight)

		g.step(scene.SlideTicks/2 + 1)
		assert.Equal(t, g.recording.Commands[0].Transform, crateAt(320, 180))
	})
	t.Run("steers the crate back left with the left arrow held", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})
		g.Input.Keys = input.SetOf(input.KeyArrowRight)
		g.step(scene.SlideTicks + 1)
		g.Input.Keys = input.SetOf(input.KeyArrowLeft)

		g.step(scene.SlideTicks/2 + 1)
		assert.Equal(t, g.recording.Commands[0].Transform, crateAt(320, 180))
	})
	t.Run("keeps the crate on the screen", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})
		g.Input.Keys = input.SetOf(input.KeyArrowRight)

		g.step(2 * scene.SlideTicks)
		assert.Equal(t, g.recording.Commands[0].Transform, crateAt(608, 180))
	})
	t.Run("keeps the crate still with both arrows held", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})
		g.Input.Keys = input.SetOf(input.KeyArrowRight)
		g.step(scene.SlideTicks / 2)
		g.Input.Keys = input.SetOf(input.KeyArrowLeft, input.KeyArrowRight)

		g.step(10)
		assert.Equal(t, g.recording.Commands[0].Transform, crateAt(320, 180))
	})
	t.Run("drags the crate under the cursor with the left mouse button held", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Input.Cursor = geom.Pt(400.0, 100.0)

		g.step(2)
		assert.Equal(t, g.recording.Commands[0].Transform, crateAt(400, 180))
	})
	t.Run("keeps the crate dragged past the edge on the screen", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Input.Cursor = geom.Pt(700.0, 100.0)

		g.step(2)
		assert.Equal(t, g.recording.Commands[0].Transform, crateAt(608, 180))
	})
	t.Run("keeps the crate at the left of a screen no wider than it", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})
		g.Input.Screen = geom.Sz(64, 360)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Input.Cursor = geom.Pt(32.0, 100.0)

		g.step(2)
		assert.Equal(t, g.recording.Commands[0].Transform, crateAt(32, 180))
	})
	t.Run("leaves the crate where it is dragged to once the button is up", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Input.Cursor = geom.Pt(400.0, 100.0)
		g.step(1)
		g.Input.MouseButtons = input.Set[input.MouseButton]{}
		g.Input.Cursor = geom.Pt(100.0, 100.0)

		g.step(2)
		assert.Equal(t, g.recording.Commands[0].Transform, crateAt(400, 180))
	})
	t.Run("nudges the crate right with the wheel scrolled up", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})
		g.Input.Wheel = geom.Vec(0.0, 8.0)
		g.step(1)
		g.Input.Wheel = geom.Vector[float64]{}

		g.step(1)
		assert.Equal(t, g.recording.Commands[0].Transform, crateAt(320, 180))
	})
	t.Run("covers the play with the pause when Escape is pressed", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})
		g.Input.Keys = input.SetOf(input.KeyEscape)

		g.step(1)
		assert.Equal(t, layers(g.recording), []uint32{0, 0, 1, 1})
	})
	t.Run("covers the play with the pause when the right mouse button is pressed", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})
		g.Input.MouseButtons = input.SetOf(input.MouseButtonRight)

		g.step(1)
		assert.Equal(t, layers(g.recording), []uint32{0, 0, 1, 1})
	})
	t.Run("keeps the pause while Escape stays held", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})
		g.Input.Keys = input.SetOf(input.KeyEscape)

		g.step(10)
		assert.Equal(t, layers(g.recording), []uint32{0, 0, 1, 1})
	})
	t.Run("takes the pause away when Escape is pressed again", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})
		g.Input.Keys = input.SetOf(input.KeyEscape)
		g.step(1)
		g.Input.Keys = input.Set[input.Key]{}
		g.step(1)
		g.Input.Keys = input.SetOf(input.KeyEscape)

		g.step(1)
		assert.Equal(t, layers(g.recording), []uint32{0, 0})
	})
	t.Run("freezes the crate while paused", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})
		g.Input.Keys = input.SetOf(input.KeyArrowRight, input.KeyEscape)
		g.step(2)
		frozen := g.recording.Commands[0].Transform

		g.step(scene.SlideTicks)
		assert.Equal(t, g.recording.Commands[0].Transform, frozen)
	})
	t.Run("covers the play with the banner when its time comes", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})

		g.step(scene.BannerEvery)
		assert.Equal(t, layers(g.recording), []uint32{0, 0, 1})
	})
	t.Run("steers the crate on under the banner", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})
		g.step(scene.BannerEvery)
		before := g.recording.Commands[0].Transform
		g.Input.Keys = input.SetOf(input.KeyArrowRight)

		g.step(2)
		assert.Length(t, g.recording.Commands, 3)
		assert.NotEqual(t, g.recording.Commands[0].Transform, before)
	})
}

func TestPlay_Draw(t *testing.T) {
	t.Run("draws the crate at the left to begin with", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})

		g.step(1)
		assert.Equal(t, g.recording.Commands[0].Transform, crateAt(32, 180))
	})
	t.Run("draws the crate between where its last two ticks left it", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})
		g.Input.Keys = input.SetOf(input.KeyArrowRight)
		g.step(scene.SlideTicks/2 + 1)
		g.Input.Elapsed /= 2

		g.step(1)
		assert.EqualDelta(t, g.recording.Commands[0].Transform.C, 322.4, 1e-3)
	})
	t.Run("draws the whole crate, scaled, on a higher order than the pillar", func(t *testing.T) {
		g := start(t, &scene.Play{Crate: crate})

		g.step(1)
		assert.Equal(t, g.recording.Commands, []draw.Command{
			{Sprite: crate.Sprite(), Transform: crateAt(32, 180), Style: draw.Style{Order: 1}},
			{Sprite: draw.Solid(geom.Sz(96, 192)), Transform: at(320, 180), Style: draw.Style{Tint: draw.TintNRGBA(60, 140, 200, 255)}},
		})
	})
}
