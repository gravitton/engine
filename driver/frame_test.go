package driver_test

import (
	"image/color"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
)

func TestFrame_Reset(t *testing.T) {
	t.Run("empties every slice", func(t *testing.T) {
		frame := filled(1, 1)
		frame.Reset()

		assert.Empty(t, frame.Clears)
	})
	t.Run("keeps the capacity", func(t *testing.T) {
		frame := filled(3, 8)
		frame.Reset()

		assert.Equal(t, cap(frame.Clears), 8)
	})
}

func filled(length, capacity int) driver.Frame {
	frame := driver.Frame{
		Clears: make([]driver.Clear, length, capacity),
	}
	frame.Clears[0].Color = color.RGBA{A: 255}

	return frame
}
