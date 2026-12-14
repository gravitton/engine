package input_test

import (
	"strings"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
)

func TestText_Add(t *testing.T) {
	t.Run("adds the rune after the runes before it", func(t *testing.T) {
		assert.Equal(t, input.Text{}.Add('h').Add('é').String(), "hé")
	})
	t.Run("drops a rune past the most it holds", func(t *testing.T) {
		text := input.Text{}
		for range input.MaxText + 3 {
			text = text.Add('x')
		}

		assert.Equal(t, text.String(), strings.Repeat("x", input.MaxText))
	})
}

func TestText_Append(t *testing.T) {
	t.Run("adds the runes of the given text after its own", func(t *testing.T) {
		assert.Equal(t, input.Text{}.Add('a').Append(input.Text{}.Add('b').Add('c')).String(), "abc")
	})
	t.Run("keeps as many as fit", func(t *testing.T) {
		full := input.Text{}
		for range input.MaxText {
			full = full.Add('x')
		}

		assert.Equal(t, full.Append(input.Text{}.Add('y')), full)
	})
}

func TestText_IsEmpty(t *testing.T) {
	t.Run("true for no text", func(t *testing.T) {
		assert.True(t, input.Text{}.IsEmpty())
	})
	t.Run("false for a rune typed", func(t *testing.T) {
		assert.False(t, input.Text{}.Add('a').IsEmpty())
	})
}

func TestText_String(t *testing.T) {
	assert.Equal(t, input.Text{}.String(), "")
}
