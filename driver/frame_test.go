package driver_test

import (
	"image/color"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
)

func TestFrame_Reset(t *testing.T) {
	t.Run("empties every slice", func(t *testing.T) {
		frame := filled(1, 1)
		frame.Reset()

		assert.Empty(t, frame.Creates)
		assert.Empty(t, frame.Uploads)
		assert.Empty(t, frame.Clears)
		assert.Empty(t, frame.Vertices)
		assert.Empty(t, frame.Indices)
		assert.Empty(t, frame.Draws)
		assert.Empty(t, frame.Frees)
	})
	t.Run("lets go of the pixels of its uploads", func(t *testing.T) {
		frame := filled(1, 1)
		frame.Reset()

		assert.Empty(t, frame.Uploads[:1][0].Pixels)
	})
	t.Run("asks for no screenshot", func(t *testing.T) {
		frame := filled(1, 1)
		frame.Reset()

		assert.False(t, frame.Capture)
	})
	t.Run("keeps the capacity", func(t *testing.T) {
		frame := filled(3, 8)
		frame.Reset()

		assert.Equal(t, cap(frame.Creates), 8)
		assert.Equal(t, cap(frame.Uploads), 8)
		assert.Equal(t, cap(frame.Clears), 8)
		assert.Equal(t, cap(frame.Vertices), 8)
		assert.Equal(t, cap(frame.Indices), 8)
		assert.Equal(t, cap(frame.Draws), 8)
		assert.Equal(t, cap(frame.Frees), 8)
	})
}

func filled(length, capacity int) driver.Frame {
	frame := driver.Frame{
		Creates:  make([]driver.Create, length, capacity),
		Uploads:  make([]driver.Upload, length, capacity),
		Clears:   make([]driver.Clear, length, capacity),
		Vertices: make([]driver.Vertex, length, capacity),
		Indices:  make([]uint16, length, capacity),
		Draws:    make([]driver.Draw, length, capacity),
		Frees:    make([]draw.TextureID, length, capacity),
		Capture:  true,
	}
	frame.Uploads[0].Pixels = []byte{1, 2, 3, 4}
	frame.Clears[0].Color = color.RGBA{A: 255}

	return frame
}
