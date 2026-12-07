package animation_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/animation"
)

func TestPlayer_Play(t *testing.T) {
	var animations animation.Animations
	walk := animations.Add(animation.Strip{Frames: frames(5, 5, 5, 5), Loop: true})
	wave := animations.Add(animation.Strip{Frames: frames(5, 5, 5)})

	t.Run("starts another animation from its first tick", func(t *testing.T) {
		player := animation.Player{Animation: walk, Ticks: 7}

		assert.Equal(t, player.Play(wave), animation.Player{Animation: wave})
	})
	t.Run("keeps playing the animation it plays", func(t *testing.T) {
		player := animation.Player{Animation: walk, Ticks: 7}

		assert.Equal(t, player.Play(walk), player)
	})
	t.Run("keeps a strip that does not loop on its last frame once done", func(t *testing.T) {
		player := animation.Player{Animation: wave, Ticks: 15}

		assert.True(t, animations.IsDone(player.Play(wave)))
	})
	t.Run("stops on no animation", func(t *testing.T) {
		player := animation.Player{Animation: walk, Ticks: 7}

		assert.Equal(t, player.Play(animation.Animation{}), animation.Player{})
	})
}

func TestPlayer_Tick(t *testing.T) {
	var animations animation.Animations
	walk := animations.Add(animation.Strip{Frames: frames(5, 5, 5, 5), Loop: true})

	t.Run("counts a tick more", func(t *testing.T) {
		assert.Equal(t, animation.Player{Animation: walk, Ticks: 7}.Tick(), animation.Player{Animation: walk, Ticks: 8})
	})
	t.Run("counts the ticks of no animation too", func(t *testing.T) {
		assert.Equal(t, animation.Player{}.Tick(), animation.Player{Ticks: 1})
	})
}
