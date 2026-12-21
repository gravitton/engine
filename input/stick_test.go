package input_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
)

func TestStick_String(t *testing.T) {
	assert.Equal(t, input.StickLeft.String(), "left")
	assert.Equal(t, input.StickRight.String(), "right")
	assert.Equal(t, input.Stick(7).String(), "unknown")
}
