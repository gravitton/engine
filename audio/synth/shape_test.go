package synth_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/audio/synth"
)

func TestShape_String(t *testing.T) {
	cases := []struct {
		shape synth.Shape
		name  string
	}{
		{synth.ShapeSine, "Sine"},
		{synth.ShapeTriangle, "Triangle"},
		{synth.ShapeSquare, "Square"},
		{synth.ShapeSaw, "Saw"},
		{synth.ShapeNoise, "Noise"},
		{synth.Shape(99), "Shape(99)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.shape.String(), c.name)
		})
	}
}
