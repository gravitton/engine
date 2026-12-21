package draw_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
)

func TestJoins(t *testing.T) {
	t.Run("lists every one in order", func(t *testing.T) {
		assert.Equal(t, draw.Joins(), [3]draw.Join{draw.JoinMiter, draw.JoinBevel, draw.JoinRound})
	})
	t.Run("returns a fresh array", func(t *testing.T) {
		values := draw.Joins()
		values[0] = draw.JoinBevel

		assert.Equal(t, draw.Joins()[0], draw.JoinMiter)
	})
}

func TestJoin_IsValid(t *testing.T) {
	t.Run("the constants", func(t *testing.T) {
		for _, value := range draw.Joins() {
			assert.True(t, value.IsValid(), value.String()+": ")
		}
	})
	t.Run("out of range", func(t *testing.T) {
		values := draw.Joins()

		assert.False(t, draw.Join(255).IsValid())
		assert.False(t, (values[len(values)-1] + 1).IsValid())
	})
}

func TestJoin_String(t *testing.T) {
	t.Run("the constants", func(t *testing.T) {
		assert.Equal(t, draw.JoinMiter.String(), "Miter")
		assert.Equal(t, draw.JoinBevel.String(), "Bevel")
		assert.Equal(t, draw.JoinRound.String(), "Round")
	})
	t.Run("names every one", func(t *testing.T) {
		for _, value := range draw.Joins() {
			assert.NotContains(t, value.String(), "(", value.String()+": ")
		}
	})
	t.Run("out of range", func(t *testing.T) {
		assert.Equal(t, draw.Join(255).String(), "Join(255)")
		assert.Equal(t, draw.Join(99).String(), "Join(99)")
	})
}
