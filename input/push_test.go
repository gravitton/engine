package input_test

import (
	"fmt"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/errors/errorstest"
	geom "github.com/gravitton/geometry"
)

func TestPushOf(t *testing.T) {
	t.Run("gives each stick and direction a push of its own, within PushMax", func(t *testing.T) {
		seen := map[input.Push]bool{}
		for _, stick := range []input.Stick{input.StickLeft, input.StickRight} {
			for direction := range geom.Direction(8) {
				push := input.PushOf(stick, direction)

				assert.False(t, seen[push])
				assert.Greater(t, push, input.Push(0))
				assert.LessOrEqual(t, push, input.PushMax)
				seen[push] = true
			}
		}
	})
	t.Run("gives no push of no direction", func(t *testing.T) {
		assert.Equal(t, input.PushOf(input.StickRight, geom.DirectionNone), input.Push(0))
	})
	t.Run("numbers the pushes from one, the left stick's before the right's", func(t *testing.T) {
		assert.Equal(t, input.PushOf(input.StickLeft, geom.DirectionRight), input.Push(1))
		assert.Equal(t, input.PushOf(input.StickRight, geom.DirectionRight), input.Push(9))
		assert.Equal(t, input.PushOf(input.StickRight, geom.DirectionUpRight), input.PushMax)
	})
	t.Run("wraps a direction past the eight into them", func(t *testing.T) {
		assert.Equal(t, input.PushOf(input.StickLeft, geom.Direction(9)), input.PushOf(input.StickLeft, geom.DirectionDownRight))
		assert.Equal(t, input.PushOf(input.StickLeft, geom.Direction(-2)), input.PushOf(input.StickLeft, geom.DirectionUp))
	})
	t.Run("panics with ErrUnknownStick for a stick that is none of the sticks", func(t *testing.T) {
		errorstest.AssertPanicsWith(t, func() {
			input.PushOf(input.Stick(2), geom.DirectionUp)
		}, input.ErrUnknownStick, map[string]any{"stick": 2})
	})
}

func TestPush_Stick(t *testing.T) {
	t.Run("gives back the stick and the direction of every push", func(t *testing.T) {
		for push := input.Push(1); push <= input.PushMax; push++ {
			assert.Equal(t, input.PushOf(push.Stick(), push.Direction()), push)
		}
	})
	t.Run("is the stick of the push", func(t *testing.T) {
		assert.Equal(t, input.PushOf(input.StickRight, geom.DirectionUp).Stick(), input.StickRight)
		assert.Equal(t, input.PushOf(input.StickLeft, geom.DirectionUpRight).Stick(), input.StickLeft)
		assert.Equal(t, input.Push(0).Stick(), input.StickLeft)
	})
}

func TestPush_Direction(t *testing.T) {
	assert.Equal(t, input.PushOf(input.StickRight, geom.DirectionUp).Direction(), geom.DirectionUp)
	assert.Equal(t, input.Push(0).Direction(), geom.DirectionNone)
}

func TestPush_String(t *testing.T) {
	assert.Equal(t, input.PushOf(input.StickLeft, geom.DirectionDown).String(), "Left Down")
	assert.Equal(t, input.Push(0).String(), "None")
}

func ExamplePushOf() {
	push := input.PushOf(input.StickLeft, geom.DirectionUp)
	fmt.Println(push, push.Stick(), push.Direction())
	// Output: Left Up Left Up
}
