package engine_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

var (
	_ engine.Target = (*engine.Screen)(nil)
	_ engine.Target = engine.View{}
)

func TestScreen_Size(t *testing.T) {
	for _, row := range []struct {
		name     string
		screen   geom.Size[int]
		scale    float64
		expected geom.Size[int]
	}{
		{"is the screen of the driver where it reports no scale", geom.Sz(320, 180), 0, geom.Sz(320, 180)},
		{"is the screen of the driver at a scale of one", geom.Sz(320, 180), 1, geom.Sz(320, 180)},
		{"is the screen in points of the scale", geom.Sz(640, 360), 2, geom.Sz(320, 180)},
		{"is the screen in points of a fractional scale", geom.Sz(1920, 1080), 1.5, geom.Sz(1280, 720)},
		{"rounds up a part of a point", geom.Sz(641, 359), 2, geom.Sz(321, 180)},
	} {
		t.Run(row.name, func(t *testing.T) {
			var size geom.Size[int]
			g := start(t, sceneFunc(func(screen *engine.Screen) {
				size = screen.Size()
			}))
			g.Input.Screen, g.Input.Scale = row.screen, row.scale

			g.step(1)
			assert.Equal(t, size, row.expected)
		})
	}
}

func TestScreen_Bounds(t *testing.T) {
	var bounds geom.Box[float64]
	g := start(t, sceneFunc(func(screen *engine.Screen) {
		bounds = screen.Bounds()
	}))
	g.Input.Screen = geom.Sz(321, 180)

	g.step(1)
	assert.Equal(t, bounds, geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(321.0, 180.0)))
	assert.Equal(t, bounds.Center(), geom.Pt(160.5, 90.0))
}

func TestScreen_Clear(t *testing.T) {
	t.Run("records every clear in order", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Clear(dark)
			screen.Clear(faint)
		}))

		g.step(1)
		assert.Equal(t, g.recording.Clears, []draw.Color{dark, faint})
	})
	t.Run("starts every frame with none", func(t *testing.T) {
		first := true
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			if first {
				screen.Clear(dark)
				first = false
			}
		}))

		g.step(2)
		assert.Empty(t, g.recording.Clears)
	})
}

func TestScreen_Sprite(t *testing.T) {
	t.Run("records every sprite in order, as asked", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Sprite(unit, at(1), draw.Style{Order: 2})
			screen.Sprite(draw.SolidSprite(geom.Sz(2, 4)), at(0), draw.Style{Tint: draw.RGB(24, 24, 40)})
		}))

		g.step(1)
		assert.Equal(t, g.recording.Commands, []draw.Command{
			{Sprite: unit, Transform: drawnAt(1), Style: draw.Style{Order: 2}},
			{Sprite: draw.SolidSprite(geom.Sz(2, 4)), Transform: drawnAt(0), Style: draw.Style{Tint: draw.RGB(24, 24, 40)}},
		})
	})
	t.Run("records in points and draws onto the pixels of the scale", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Sprite(unit, at(1), draw.Style{})
		}))
		g.Input.Scale = 2

		g.step(1)
		assert.Equal(t, g.recording.Commands[0].Transform, drawnAt(1))
		assert.Equal(t, g.Frame.Vertices[0].Position, geom.Pt[float32](1, -1))
	})
	t.Run("starts every frame with none", func(t *testing.T) {
		first := true
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			if first {
				screen.Sprite(unit, at(0), draw.Style{})
				first = false
			}
		}))

		g.step(2)
		assert.Empty(t, g.recording.Commands)
	})
	t.Run("is drawn into the frame", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Sprite(draw.SolidSprite(geom.Sz(2, 4)), at(10), draw.Style{})
		}))

		g.step(1)
		assert.Equal(t, g.Frame.Vertices[0].Position, geom.Pt[float32](9, -2))
		assert.Equal(t, g.Frame.Vertices[2].Position, geom.Pt[float32](11, 2))
	})
}

func TestScreen_Fill(t *testing.T) {
	t.Run("records a fill of a copy of the path, as asked", func(t *testing.T) {
		var path draw.Path
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			path.Reset()
			path.Box(geom.BoxFromSize(geom.Sz(2.0, 2.0)))
			screen.Fill(&path, at(1), draw.Style{Order: 2})
			path.Reset()
			path.PointXY(9, 9)
		}))

		g.step(1)
		assert.Equal(t, g.recording.Commands, []draw.Command{{Path: box, Transform: drawnAt(1), Style: draw.Style{Order: 2}}})
	})
	t.Run("records nothing of an empty path", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Fill(&draw.Path{}, at(0), draw.Style{})
		}))

		g.step(1)
		assert.Empty(t, g.recording.Commands)
	})
	t.Run("is drawn into the frame", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Fill(&box, at(10), draw.Style{})
		}))

		g.step(1)
		assert.Equal(t, g.Frame.Vertices[4].Position, geom.Pt[float32](9.5, -0.5))
		assert.Equal(t, g.Frame.Vertices[6].Position, geom.Pt[float32](12.5, 2.5))
	})
}

func TestScreen_Stroke(t *testing.T) {
	t.Run("records a stroke of a copy of the path, as asked", func(t *testing.T) {
		stroke := draw.Stroke{Width: 2, Join: draw.JoinBevel, Cap: draw.CapSquare}
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Stroke(&box, stroke, at(1), draw.Style{Order: 2})
		}))

		g.step(1)
		assert.Equal(t, g.recording.Commands, []draw.Command{{Path: box, Stroke: stroke, Transform: drawnAt(1), Style: draw.Style{Order: 2}}})
	})
	t.Run("records nothing of no width, a negative one or an empty path", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Stroke(&box, draw.Stroke{}, at(0), draw.Style{})
			screen.Stroke(&box, draw.Stroke{Width: -1}, at(0), draw.Style{})
			screen.Stroke(&draw.Path{}, draw.Stroke{Width: 1}, at(0), draw.Style{})
		}))

		g.step(1)
		assert.Empty(t, g.recording.Commands)
	})
	t.Run("panics for no join", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			(&engine.Screen{}).Stroke(&box, draw.Stroke{Width: 1, Join: draw.JoinNone}, at(0), draw.Style{})
		}, engine.ErrJoin)
	})
	t.Run("panics for no cap", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			(&engine.Screen{}).Stroke(&box, draw.Stroke{Width: 1, Cap: draw.Cap(7)}, at(0), draw.Style{})
		}, engine.ErrCap)
	})
	t.Run("is drawn into the frame", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Stroke(&box, draw.Stroke{Width: 2}, at(10), draw.Style{})
		}))

		g.step(1)
		assert.Equal(t, g.Frame.Vertices[4].Position, geom.Pt[float32](10, 1.5))
	})
}

func TestScreen_View(t *testing.T) {
	t.Run("maps the world onto the screen by the camera", func(t *testing.T) {
		camera := draw.Camera{Center: geom.Pt(40.0, -10.0), Zoom: 2, Angle: 0.5}
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.View(camera).Sprite(unit, at(3), draw.Style{Order: 1})
		}))

		g.step(1)
		assert.Equal(t, g.recording.Commands, []draw.Command{
			{Sprite: unit, Transform: camera.Matrix(g.Input.Screen).Multiply(at(3)).Cast[float32](), Style: draw.Style{Order: 1}},
		})
	})
	t.Run("puts the world origin in the middle of the screen through the zero camera", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.View(draw.Camera{}).Sprite(unit, at(0), draw.Style{})
		}))
		g.Input.Screen = geom.Sz(320, 180)

		g.step(1)
		assert.Equal(t, g.recording.Commands[0].Transform, geom.TranslationMatrix[float32](160, 90))
	})
	t.Run("keeps each view of a frame its own camera", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			left := screen.View(draw.Camera{Center: geom.Pt(10.0, 0.0)})
			right := screen.View(draw.Camera{Center: geom.Pt(-10.0, 0.0)})
			left.Sprite(unit, at(0), draw.Style{})
			right.Sprite(unit, at(0), draw.Style{})
		}))
		g.Input.Screen = geom.Sz(320, 180)

		g.step(1)
		assert.Equal(t, g.recording.Commands[0].Transform, geom.TranslationMatrix[float32](150, 90))
		assert.Equal(t, g.recording.Commands[1].Transform, geom.TranslationMatrix[float32](170, 90))
	})
	t.Run("allocates nothing drawn through as a target once the screen has held as many", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			for _, target := range [2]engine.Target{screen.View(draw.Camera{}), screen.View(draw.Camera{Zoom: 2})} {
				target.Sprite(unit, at(0), draw.Style{})
				target.Fill(&box, at(0), draw.Style{})
				target.Stroke(&box, draw.Stroke{Width: 1}, at(0), draw.Style{})
			}
		}))
		g.step(1)

		assert.Allocates(t, func() {
			g.step(1)
		}, 0)
	})
}

func TestView_Sprite(t *testing.T) {
	t.Run("records among the sprites of the screen, in order", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			world := screen.View(draw.Camera{})
			screen.Sprite(unit, at(1), draw.Style{})
			world.Sprite(unit, at(2), draw.Style{})
			screen.Sprite(unit, at(3), draw.Style{})
		}))
		g.Input.Screen = geom.Sz(320, 180)

		g.step(1)
		assert.Length(t, g.recording.Commands, 3)
		assert.Equal(t, g.recording.Commands[1].Transform, geom.TranslationMatrix[float64](160, 90).Multiply(at(2)).Cast[float32]())
	})
	t.Run("panics for the zero view", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			engine.View{}.Sprite(unit, at(0), draw.Style{})
		}, engine.ErrNoScreen)
	})
}

func TestView_Fill(t *testing.T) {
	t.Run("records among the commands of the screen, mapped by the camera", func(t *testing.T) {
		camera := draw.Camera{Center: geom.Pt(40.0, -10.0), Zoom: 2, Angle: 0.5}
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.View(camera).Fill(&box, at(3), draw.Style{Order: 1})
		}))

		g.step(1)
		assert.Equal(t, g.recording.Commands, []draw.Command{
			{Path: box, Transform: camera.Matrix(g.Input.Screen).Multiply(at(3)).Cast[float32](), Style: draw.Style{Order: 1}},
		})
	})
	t.Run("panics for the zero view", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			engine.View{}.Fill(&box, at(0), draw.Style{})
		}, engine.ErrNoScreen)
	})
}

func TestView_Stroke(t *testing.T) {
	t.Run("records among the commands of the screen, mapped by the camera", func(t *testing.T) {
		camera := draw.Camera{Center: geom.Pt(40.0, -10.0), Zoom: 2, Angle: 0.5}
		stroke := draw.Stroke{Width: 1}
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.View(camera).Stroke(&box, stroke, at(3), draw.Style{Order: 1})
		}))

		g.step(1)
		assert.Equal(t, g.recording.Commands, []draw.Command{
			{Path: box, Stroke: stroke, Transform: camera.Matrix(g.Input.Screen).Multiply(at(3)).Cast[float32](), Style: draw.Style{Order: 1}},
		})
	})
	t.Run("panics for the zero view", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			engine.View{}.Stroke(&box, draw.Stroke{Width: 1}, at(0), draw.Style{})
		}, engine.ErrNoScreen)
	})
}

func TestDrawing_Clears(t *testing.T) {
	var clears []draw.Color
	recorder := recorderFunc(func(drawing engine.Drawing) {
		clears = append(clears, drawing.Clears()...)
	})
	g := startWith(t, engine.Config{FrameRecorder: recorder}, sceneFunc(func(screen *engine.Screen) {
		screen.Clear(dark)
	}))

	g.step(1)
	assert.Equal(t, clears, []draw.Color{dark})
}

func TestDrawing_Commands(t *testing.T) {
	var seen []uint32
	recorder := recorderFunc(func(drawing engine.Drawing) {
		for _, c := range drawing.Commands() {
			seen = append(seen, c.Layer)
		}
	})
	b := sceneFunc(func(screen *engine.Screen) {
		screen.Sprite(unit, at(1), draw.Style{})
	})
	a := &scripted{script: script{1: push(b, engine.KeepBelowDrawn)}}
	g := startWith(t, engine.Config{FrameRecorder: recorder}, a)

	g.step(1)
	assert.Equal(t, seen, []uint32{0, 1})
}
