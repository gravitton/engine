package anim_test

import (
	"testing"

	"github.com/gravitton/assert"
	anim "github.com/gravitton/engine/animation"
)

func TestPlayer_Play(t *testing.T) {
	var animations anim.Animations
	walk := animations.Add(anim.Strip{Frames: frames(5, 5, 5, 5), Loop: true})
	wave := animations.Add(anim.Strip{Frames: frames(5, 5, 5)})

	t.Run("starts another animation from its first tick", func(t *testing.T) {
		player := anim.Player{Animation: walk, Ticks: 7}

		assert.Equal(t, player.Play(wave), anim.Player{Animation: wave})
	})
	t.Run("keeps playing the animation it plays", func(t *testing.T) {
		player := anim.Player{Animation: walk, Ticks: 7}

		assert.Equal(t, player.Play(walk), player)
	})
	t.Run("keeps a strip that does not loop on its last frame once done", func(t *testing.T) {
		player := anim.Player{Animation: wave, Ticks: 15}

		assert.True(t, animations.Done(player.Play(wave)))
	})
	t.Run("stops on no animation", func(t *testing.T) {
		player := anim.Player{Animation: walk, Ticks: 7}

		assert.Equal(t, player.Play(anim.Animation{}), anim.Player{})
	})
}

func TestPlayer_Tick(t *testing.T) {
	var animations anim.Animations
	walk := animations.Add(anim.Strip{Frames: frames(5, 5, 5, 5), Loop: true})

	t.Run("counts a tick more", func(t *testing.T) {
		assert.Equal(t, anim.Player{Animation: walk, Ticks: 7}.Tick(), anim.Player{Animation: walk, Ticks: 8})
	})
	t.Run("counts the ticks of no animation too", func(t *testing.T) {
		assert.Equal(t, anim.Player{}.Tick(), anim.Player{Ticks: 1})
	})
}
