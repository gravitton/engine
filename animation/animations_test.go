package anim_test

import (
	"testing"

	"github.com/gravitton/assert"
	anim "github.com/gravitton/engine/animation"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/internal/errorstest"
	geom "github.com/gravitton/geometry"
)

func TestAnimations_Add(t *testing.T) {
	var animations anim.Animations
	first := animations.Add(anim.Strip{Frames: frames(4, 4), Loop: true})
	second := animations.Add(anim.Strip{Frames: frames(1)})

	t.Run("returns animations distinct from each other and from none", func(t *testing.T) {
		assert.NotEqual(t, first, anim.Animation{})
		assert.NotEqual(t, second, anim.Animation{})
		assert.NotEqual(t, first, second)
	})
	t.Run("panics for a strip of no frame", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			animations.Add(anim.Strip{})
		}, anim.ErrNoFrame)
	})
	t.Run("panics for a frame of less than a tick", func(t *testing.T) {
		errorstest.AssertPanics(t, func() {
			animations.Add(anim.Strip{Frames: frames(0)})
		}, anim.ErrFrameTicks, map[string]any{"frame": 0, "ticks": 0})
		errorstest.AssertPanics(t, func() {
			animations.Add(anim.Strip{Frames: frames(3, 1, -2)})
		}, anim.ErrFrameTicks, map[string]any{"frame": 2, "ticks": -2})
	})
}

func TestAnimations_Sprite(t *testing.T) {
	var animations anim.Animations
	looping := animations.Add(anim.Strip{Frames: frames(2, 2, 2), Loop: true})
	once := animations.Add(anim.Strip{Frames: frames(2, 2, 2)})
	uneven := animations.Add(anim.Strip{Frames: frames(1, 3, 2), Loop: true})

	t.Run("shows each frame for its ticks", func(t *testing.T) {
		for ticks, frame := range []int{0, 0, 1, 1, 2, 2} {
			assert.Equal(t, animations.Sprite(anim.Player{Animation: looping, Ticks: ticks}), sprite(frame))
			assert.Equal(t, animations.Sprite(anim.Player{Animation: once, Ticks: ticks}), sprite(frame))
		}
	})
	t.Run("shows frames of other ticks each for its own", func(t *testing.T) {
		for ticks, frame := range []int{0, 1, 1, 1, 2, 2, 0, 1} {
			assert.Equal(t, animations.Sprite(anim.Player{Animation: uneven, Ticks: ticks}), sprite(frame))
		}
	})
	t.Run("starts a looping strip over after its last frame", func(t *testing.T) {
		assert.Equal(t, animations.Sprite(anim.Player{Animation: looping, Ticks: 6}), sprite(0))
		assert.Equal(t, animations.Sprite(anim.Player{Animation: looping, Ticks: 605}), sprite(2))
	})
	t.Run("stays on the last frame of a strip that does not loop", func(t *testing.T) {
		assert.Equal(t, animations.Sprite(anim.Player{Animation: once, Ticks: 6}), sprite(2))
		assert.Equal(t, animations.Sprite(anim.Player{Animation: once, Ticks: 600}), sprite(2))
	})
	t.Run("shows the first frame for negative ticks", func(t *testing.T) {
		assert.Equal(t, animations.Sprite(anim.Player{Animation: looping, Ticks: -1}), sprite(0))
		assert.Equal(t, animations.Sprite(anim.Player{Animation: looping, Ticks: -9}), sprite(0))
		assert.Equal(t, animations.Sprite(anim.Player{Animation: once, Ticks: -9}), sprite(0))
	})
	t.Run("returns the zero sprite for no animation", func(t *testing.T) {
		assert.Equal(t, animations.Sprite(anim.Player{Ticks: 3}), draw.Sprite{})
	})
	t.Run("panics for an animation of another table", func(t *testing.T) {
		var other anim.Animations
		other.Add(anim.Strip{Frames: frames(1)})

		errorstest.AssertPanics(t, func() {
			other.Sprite(anim.Player{Animation: once})
		}, anim.ErrUnknownAnimation, map[string]any{"animation": 2})
	})
}

func TestAnimations_Done(t *testing.T) {
	var animations anim.Animations
	looping := animations.Add(anim.Strip{Frames: frames(3, 3), Loop: true})
	once := animations.Add(anim.Strip{Frames: frames(2, 4)})

	t.Run("is not done before the last frame has shown its ticks", func(t *testing.T) {
		assert.False(t, animations.Done(anim.Player{Animation: once, Ticks: 5}))
	})
	t.Run("is done once the last frame has shown its ticks", func(t *testing.T) {
		assert.True(t, animations.Done(anim.Player{Animation: once, Ticks: 6}))
		assert.True(t, animations.Done(anim.Player{Animation: once, Ticks: 600}))
	})
	t.Run("is never done for a looping strip", func(t *testing.T) {
		assert.False(t, animations.Done(anim.Player{Animation: looping, Ticks: 600}))
	})
	t.Run("is done for no animation", func(t *testing.T) {
		assert.True(t, animations.Done(anim.Player{}))
	})
	t.Run("agrees with the sprite staying on the last frame", func(t *testing.T) {
		last := animations.Sprite(anim.Player{Animation: once, Ticks: 600})
		player := anim.Player{Animation: once}
		for !animations.Done(player) {
			player = player.Tick()
		}

		assert.Equal(t, animations.Sprite(player), last)
		assert.Equal(t, player.Ticks, 6)
	})
	t.Run("panics for an animation of another table", func(t *testing.T) {
		var other anim.Animations

		errorstest.AssertPanics(t, func() {
			other.Done(anim.Player{Animation: once})
		}, anim.ErrUnknownAnimation, map[string]any{"animation": 2})
	})
}

func frames(ticks ...int) []anim.Frame {
	frames := make([]anim.Frame, len(ticks))
	for i, shown := range ticks {
		frames[i] = anim.Frame{Sprite: sprite(i), Ticks: shown}
	}

	return frames
}

func sprite(index int) draw.Sprite {
	return draw.SolidSprite(geom.Sz(index+1, 1))
}
