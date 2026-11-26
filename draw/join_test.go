package draw_test

import (
	"encoding/json"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
)

func TestJoins(t *testing.T) {
	t.Run("lists both in order", func(t *testing.T) {
		assert.Equal(t, draw.Joins(), [3]draw.Join{draw.JoinMiter, draw.JoinBevel, draw.JoinRound})
	})
	t.Run("returns a fresh array", func(t *testing.T) {
		values := draw.Joins()
		values[0] = draw.JoinBevel

		assert.Equal(t, draw.Joins()[0], draw.JoinMiter)
	})
}

func TestParseJoin(t *testing.T) {
	t.Run("every name round-trips", func(t *testing.T) {
		for _, value := range draw.Joins() {
			parsed, err := draw.ParseJoin(value.String())

			assert.NoError(t, err, value.String()+": ")
			assert.Equal(t, parsed, value, value.String()+": ")
		}
	})
	t.Run("none", func(t *testing.T) {
		parsed, err := draw.ParseJoin("None")

		assert.NoError(t, err)
		assert.Equal(t, parsed, draw.JoinNone)
	})
	t.Run("unknown is an error", func(t *testing.T) {
		parsed, err := draw.ParseJoin("Arch")

		assert.Error(t, err)
		assert.Equal(t, parsed, draw.JoinNone)
	})
}

func TestJoin_IsNone(t *testing.T) {
	t.Run("the constants", func(t *testing.T) {
		assert.False(t, draw.JoinMiter.IsNone())
		assert.False(t, draw.JoinBevel.IsNone())
		assert.False(t, draw.JoinRound.IsNone())
	})
	t.Run("none and out of range", func(t *testing.T) {
		assert.True(t, draw.JoinNone.IsNone())
		assert.True(t, draw.Join(99).IsNone())
	})
}

func TestJoin_String(t *testing.T) {
	t.Run("the constants", func(t *testing.T) {
		assert.Equal(t, draw.JoinMiter.String(), "Miter")
		assert.Equal(t, draw.JoinBevel.String(), "Bevel")
		assert.Equal(t, draw.JoinRound.String(), "Round")
	})
	t.Run("none and out of range", func(t *testing.T) {
		assert.Equal(t, draw.JoinNone.String(), "None")
		assert.Equal(t, draw.Join(99).String(), "None")
	})
}

func TestJoin_JSON(t *testing.T) {
	t.Run("wire format is the name", func(t *testing.T) {
		assert.JSON(t, draw.JoinBevel, `"Bevel"`)
		assert.JSON(t, draw.JoinNone, `"None"`)
	})
	t.Run("round-trip", func(t *testing.T) {
		values := draw.Joins()
		for _, value := range append(values[:], draw.JoinNone) {
			data, err := json.Marshal(value)
			assert.NoError(t, err)

			var decoded draw.Join
			assert.NoError(t, json.Unmarshal(data, &decoded))
			assert.Equal(t, decoded, value, value.String()+": ")
		}
	})
	t.Run("an unknown name is an error", func(t *testing.T) {
		var decoded draw.Join

		assert.Error(t, json.Unmarshal([]byte(`"Arch"`), &decoded))
	})
}
