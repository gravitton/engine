package input_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
)

func TestBindings_BindKeys(t *testing.T) {
	t.Run("holds the action while any of the keys is held", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindKeys(jump, input.KeySpace, input.KeyW)

		for _, key := range []input.Key{input.KeySpace, input.KeyW} {
			assert.Equal(t, input.Actions{}.Next(held(key), &bindings).Held, input.SetOf(jump))
		}
		assert.True(t, input.Actions{}.Next(held(input.KeyA), &bindings).Held.IsEmpty())
	})
	t.Run("adds to the keys bound before", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindKeys(jump, input.KeySpace)
		bindings.BindKeys(jump, input.KeyW)

		assert.Equal(t, input.Actions{}.Next(held(input.KeySpace), &bindings).Held, input.SetOf(jump))
	})
	t.Run("binds nothing for none", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindKeys(input.ActionNone, input.KeySpace)
		bindings.BindKeys(jump, input.KeyNone)

		assert.Equal(t, input.Actions{}.Next(held(input.KeySpace, input.KeyNone), &bindings), input.Actions{})
	})
}

func TestBindings_BindMouseButtons(t *testing.T) {
	t.Run("holds the action while any of the buttons is held", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindMouseButtons(fire, input.MouseButtonLeft, input.MouseButtonRight)

		for _, button := range []input.MouseButton{input.MouseButtonLeft, input.MouseButtonRight} {
			state := input.State{Mouse: input.Mouse{Buttons: buttonsDown(button)}}
			assert.Equal(t, input.Actions{}.Next(state, &bindings).Held, input.SetOf(fire))
		}
	})
	t.Run("reads no key of the same number", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindMouseButtons(fire, input.MouseButtonLeft)

		assert.True(t, input.Actions{}.Next(held(input.Key(input.MouseButtonLeft)), &bindings).Held.IsEmpty())
	})
}
