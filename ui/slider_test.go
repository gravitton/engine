package ui_test

import (
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ ui.Widget  = (*ui.Slider)(nil)
	_ ui.Handler = (*ui.Slider)(nil)
)

func TestSlider_Measure(t *testing.T) {
	cases := []struct {
		name string
		axis geom.Axis
		size geom.Size[float64]
	}{
		{"its length along a horizontal axis, the thumb across", geom.AxisHorizontal, geom.Sz(110.0, 10)},
		{"its length along a vertical axis, the thumb across", geom.AxisVertical, geom.Sz(10.0, 110)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			slider := &ui.Slider{Axis: c.axis, Length: 110}
			g, root := start(t, centered(slider))

			g.Step(1)
			assert.Equal(t, boundsOf(t, g, root, slider).Size(), c.size)
		})
	}
}

func TestSlider_Draw(t *testing.T) {
	cases := []struct {
		name   string
		slider *ui.Slider
		thumb  geom.Point[float64]
	}{
		{"the thumb at the value along a horizontal slider", &ui.Slider{Value: 25, Max: 100, Length: 110}, geom.Pt(30.0, 5)},
		{"the thumb at the value up a vertical slider", &ui.Slider{Value: 25, Max: 100, Axis: geom.AxisVertical, Length: 110}, geom.Pt(5.0, 80)},
		{"the thumb at the start for a value below the least", &ui.Slider{Value: -5, Max: 100, Length: 110}, geom.Pt(5.0, 5)},
		{"the thumb at the end for a value past the most", &ui.Slider{Value: 500, Max: 100, Length: 110}, geom.Pt(105.0, 5)},
		{"the thumb at the start for a value of NaN", &ui.Slider{Value: math.NaN(), Max: 100, Length: 110}, geom.Pt(5.0, 5)},
		{"the thumb at the start where the least is the most", &ui.Slider{Value: 5, Min: 5, Max: 5, Length: 110}, geom.Pt(5.0, 5)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g, root := start(t, centered(c.slider))

			g.Step(1)
			corner := boundsOf(t, g, root, c.slider).Min
			commands := g.Commands()
			assert.Equal(t, coveredBy(commands[len(commands)-9:]).Center(), corner.Add(c.thumb.Vector()))
		})
	}
	t.Run("draws as it looks disabled", func(t *testing.T) {
		g, _ := start(t, func(textures *engine.Textures) ui.Widget {
			style := newTheme(textures).Slider
			style.Thumb.Disabled = ui.FlatBox{Fill: markFill}.NineSlice(textures)

			return &ui.Anchor{Child: &ui.Slider{Max: 100, Length: 110, Disabled: true, Style: &style}}
		})

		g.Step(1)
		assert.Equal(t, g.Capture().RGBAAt(270, 180), opaque(markFill))
	})
}

func TestSlider_Handle(t *testing.T) {
	t.Run("sets the value from where it is pressed and dragged, calling OnChange", func(t *testing.T) {
		var values []float64
		slider := &ui.Slider{Max: 100, Length: 110}
		slider.OnChange = func(*ui.Event) {
			values = append(values, slider.Value)
		}
		g, root := start(t, centered(slider))

		corner := boundsOf(t, g, root, slider).Min
		g.Drag(input.MouseButtonLeft, corner.AddXY(55, 5), corner.AddXY(95, 5))
		assert.Equal(t, values, []float64{50, 90})
	})
	t.Run("sets the value up a vertical slider", func(t *testing.T) {
		slider := &ui.Slider{Max: 100, Axis: geom.AxisVertical, Length: 110}
		g, root := start(t, centered(slider))

		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, slider).Min.AddXY(5, 85))
		assert.Equal(t, slider.Value, 20.0)
	})
	t.Run("keeps the value within the least and the most, and a whole number of steps", func(t *testing.T) {
		slider := &ui.Slider{Min: 10, Max: 20, Step: 4, Length: 110}
		g, root := start(t, centered(slider))

		corner := boundsOf(t, g, root, slider).Min
		g.Click(input.MouseButtonLeft, corner.AddXY(42, 5))
		assert.Equal(t, slider.Value, 14.0)
		g.Click(input.MouseButtonLeft, corner.AddXY(109, 5))
		assert.Equal(t, slider.Value, 20.0)
		g.Click(input.MouseButtonLeft, corner.AddXY(1, 5))
		assert.Equal(t, slider.Value, 10.0)
	})
	t.Run("calls OnChange only where the value changed", func(t *testing.T) {
		changes := 0
		slider := &ui.Slider{Value: 50, Max: 100, Length: 110, OnChange: func(*ui.Event) {
			changes++
		}}
		g, root := start(t, centered(slider))

		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, slider).Min.AddXY(55, 5))
		assert.Equal(t, changes, 0)
	})
	t.Run("takes the least where the thumb leaves it no travel", func(t *testing.T) {
		slider := &ui.Slider{Value: 5, Min: 1, Max: 9, Length: 6}
		g, root := start(t, centered(slider))

		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, slider).Center())
		assert.Equal(t, slider.Value, 1.0)
	})
	t.Run("stops every event of the left button", func(t *testing.T) {
		held := heardOver(t, &ui.Slider{Max: 100, Length: 110}, input.MouseButtonLeft)

		assert.Empty(t, held)
	})
	t.Run("leaves the events of another button to the handlers holding it", func(t *testing.T) {
		held := heardOver(t, &ui.Slider{Max: 100, Length: 110}, input.MouseButtonRight)

		assert.Equal(t, held, []string{"press", "release", "click"})
	})
	t.Run("leaves its events to the handlers holding it while disabled", func(t *testing.T) {
		slider := &ui.Slider{Max: 100, Length: 110, Disabled: true}
		held := heardOver(t, slider, input.MouseButtonLeft)

		assert.Equal(t, slider.Value, 0.0)
		assert.Equal(t, held, []string{"press", "release", "click"})
	})
}

// coveredBy returns the box the sprites of the commands cover together.
func coveredBy(commands []draw.Command) geom.Box[float64] {
	var covered geom.Box[float64]
	for i, command := range commands {
		size := command.Sprite.Region.Size().Float()
		center := geom.Pt(float64(command.Transform.C), float64(command.Transform.F))
		box := geom.BoxFromCenter(center, geom.Sz(float64(command.Transform.A)*size.Width, float64(command.Transform.E)*size.Height))
		if i == 0 {
			covered = box
		}
		covered = covered.Union(box)
	}

	return covered
}
