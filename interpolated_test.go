package engine_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	geom "github.com/gravitton/geometry"
)

func TestInterpolated_Current(t *testing.T) {
	t.Run("is the zero value at first", func(t *testing.T) {
		var i engine.Interpolated[geom.Point[float64]]

		assert.Equal(t, i.Current(), geom.Point[float64]{})
	})
	t.Run("is the value set last", func(t *testing.T) {
		var i engine.Interpolated[geom.Point[float64]]
		i.Set(geom.Pt(1.0, 2.0))

		i.Set(geom.Pt(3.0, 4.0))
		assert.Equal(t, i.Current(), geom.Pt(3.0, 4.0))
	})
}

func TestInterpolated_At(t *testing.T) {
	var i engine.Interpolated[float64]
	i.Set(10)
	i.Set(20)

	for _, row := range []struct {
		name     string
		alpha    float64
		expected float64
	}{
		{"is the value at the tick before at zero", 0, 10},
		{"is the value between the ticks between", 0.25, 12.5},
		{"is the value at the last tick at one", 1, 20},
	} {
		t.Run(row.name, func(t *testing.T) {
			assert.Equal(t, i.At(row.alpha, geom.Lerp), row.expected)
		})
	}
	t.Run("is Current at one", func(t *testing.T) {
		assert.Equal(t, i.At(1, geom.Lerp), i.Current())
	})
	t.Run("takes the lerp of the value", func(t *testing.T) {
		var angle engine.Interpolated[float64]
		angle.Set(3)
		angle.Set(-3)

		assert.Greater(t, angle.At(0.5, geom.LerpAngle), 3.0)
	})
}

func TestInterpolated_Set(t *testing.T) {
	t.Run("keeps the value it replaces as the value at the tick before", func(t *testing.T) {
		var i engine.Interpolated[geom.Point[float64]]
		i.Set(geom.Pt(1.0, 2.0))

		i.Set(geom.Pt(3.0, 4.0))
		assert.Equal(t, i.At(0, geom.Point[float64].Lerp), geom.Pt(1.0, 2.0))
	})
	t.Run("draws no change once the value is set again unchanged", func(t *testing.T) {
		var i engine.Interpolated[geom.Point[float64]]
		i.Set(geom.Pt(1.0, 2.0))

		i.Set(i.Current())
		assert.Equal(t, i.At(0, geom.Point[float64].Lerp), i.Current())
	})
}

func TestInterpolated_Reset(t *testing.T) {
	var i engine.Interpolated[geom.Point[float64]]
	i.Set(geom.Pt(1.0, 2.0))

	i.Reset(geom.Pt(3.0, 4.0))
	assert.Equal(t, i.Current(), geom.Pt(3.0, 4.0))
	assert.Equal(t, i.At(0, geom.Point[float64].Lerp), geom.Pt(3.0, 4.0))
}
