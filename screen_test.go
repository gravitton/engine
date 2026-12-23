package engine_test

import (
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/errors/errorstest"
	geom "github.com/gravitton/geometry"
)

var (
	_ engine.Target = (*engine.Screen)(nil)
	_ engine.Target = (*engine.Canvas)(nil)
	_ engine.Target = (*engine.View)(nil)
)

func TestFillBox(t *testing.T) {
	box := geom.BoxFromMinMax(geom.Pt(2.0, 3.0), geom.Pt(8.0, 5.0))
	var target enginetest.Target
	engine.FillBox(&target, box, draw.Style{Order: 2, Tint: dark})

	assert.Equal(t, target.Commands, []draw.Command{{Sprite: draw.UnitSprite(), Transform: box.Matrix().Cast[float32](), Style: draw.Style{Order: 2, Tint: dark}}})
}

func TestFillBar(t *testing.T) {
	box := geom.BoxFromMinMax(geom.Pt(2.0, 3.0), geom.Pt(10.0, 5.0))
	track, fill := draw.Style{Order: 2, Tint: dark}, draw.Style{Order: 3, Tint: draw.RGB(240, 240, 250)}

	for _, row := range []struct {
		name   string
		part   float64
		filled float64
	}{
		{"fills the part from the left", 0.25, 2},
		{"fills the whole", 1, 8},
		{"keeps a part over the whole within", 1.5, 8},
	} {
		t.Run(row.name, func(t *testing.T) {
			var target, expected enginetest.Target
			engine.FillBar(&target, box, row.part, track, fill)
			engine.FillBox(&expected, box, track)
			engine.FillBox(&expected, geom.BoxFromMin(box.Min, geom.Sz(row.filled, 2.0)), fill)

			assert.Equal(t, target.Commands, expected.Commands)
		})
	}

	for _, row := range []struct {
		name string
		part float64
	}{
		{"nothing leaves the track", 0},
		{"a negative part leaves the track", -1},
		{"NaN leaves the track", math.NaN()},
	} {
		t.Run(row.name, func(t *testing.T) {
			var target, expected enginetest.Target
			engine.FillBar(&target, box, row.part, track, fill)
			engine.FillBox(&expected, box, track)

			assert.Equal(t, target.Commands, expected.Commands)
		})
	}
}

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

func TestScreen_Scale(t *testing.T) {
	t.Run("is the scale of the display the driver reports", func(t *testing.T) {
		var scale float64
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			scale = screen.Scale()
		}))

		g.Input.Scale = 2
		g.step(1)
		assert.Equal(t, scale, 2.0)
	})
	t.Run("is one where the driver reports none", func(t *testing.T) {
		var scale float64
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			scale = screen.Scale()
		}))

		g.step(1)
		assert.Equal(t, scale, 1.0)
	})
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
		assert.Equal(t, g.recording.Clears, []draw.Clear{{Color: dark}, {Color: faint}})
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
			screen.Draw(unit, at(1), draw.Style{Order: 2})
			screen.Draw(draw.SolidSprite(geom.Sz(2, 4)), at(0), draw.Style{Tint: draw.RGB(24, 24, 40)})
		}))

		g.step(1)
		assert.Equal(t, g.recording.Commands, []draw.Command{
			{Sprite: unit, Transform: drawnAt(1), Style: draw.Style{Order: 2}},
			{Sprite: draw.SolidSprite(geom.Sz(2, 4)), Transform: drawnAt(0), Style: draw.Style{Tint: draw.RGB(24, 24, 40)}},
		})
	})
	t.Run("records in points and draws onto the pixels of the scale", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Draw(unit, at(1), draw.Style{})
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
				screen.Draw(unit, at(0), draw.Style{})
				first = false
			}
		}))

		g.step(2)
		assert.Empty(t, g.recording.Commands)
	})
	t.Run("is drawn into the frame", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Draw(draw.SolidSprite(geom.Sz(2, 4)), at(10), draw.Style{})
		}))

		g.step(1)
		assert.Equal(t, g.Frame.Vertices[0].Position, geom.Pt[float32](9, -2))
		assert.Equal(t, g.Frame.Vertices[2].Position, geom.Pt[float32](11, 2))
	})
	t.Run("is drawn by its style, its clip in the pixels of the scale", func(t *testing.T) {
		style := draw.Style{Filter: draw.FilterLinear, Effect: draw.Effect{Desaturation: 1}, Blend: draw.BlendAdd, Clip: draw.ClipTo(geom.Bx(geom.Pt(1, 2), geom.Pt(3, 4)))}
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Draw(unit, at(10), style)
		}))
		g.Input.Scale = 2

		g.step(1)
		assert.Equal(t, g.recording.Commands[0].Style, style)
		assert.Equal(t, g.Frame.Draws[0].Blend, draw.BlendAdd)
		assert.Equal(t, g.Frame.Draws[0].Filter, draw.FilterLinear)
		assert.Equal(t, g.Frame.Draws[0].Clip, geom.Bx(geom.Pt(2, 4), geom.Pt(6, 8)))
		assert.Equal(t, g.Frame.Draws[0].Effect, draw.Effect{Desaturation: 1})
	})
	t.Run("panics for no blend", func(t *testing.T) {
		errorstest.AssertPanicsWith(t, func() {
			(&engine.Screen{}).Draw(unit, at(0), draw.Style{Blend: draw.Blend(255)})
		}, engine.ErrUnknownBlend, map[string]any{"blend": 255})
	})
	t.Run("panics for no filter", func(t *testing.T) {
		errorstest.AssertPanicsWith(t, func() {
			(&engine.Screen{}).Draw(unit, at(0), draw.Style{Filter: draw.Filter(7)})
		}, engine.ErrUnknownFilter, map[string]any{"filter": 7})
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
		assert.Equal(t, g.recording.Commands, []draw.Command{{Kind: draw.KindFill, Transform: drawnAt(1), Style: draw.Style{Order: 2}}})
		assert.Equal(t, g.recording.Shapes, []draw.Shape{{Path: box}})
	})
	t.Run("records nothing of an empty path", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Fill(&draw.Path{}, at(0), draw.Style{})
		}))

		g.step(1)
		assert.Empty(t, g.recording.Commands)
	})
	t.Run("panics for no blend", func(t *testing.T) {
		errorstest.AssertPanicsWith(t, func() {
			(&engine.Screen{}).Fill(&box, at(0), draw.Style{Blend: draw.Blend(7)})
		}, engine.ErrUnknownBlend, map[string]any{"blend": 7})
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
		assert.Equal(t, g.recording.Commands, []draw.Command{{Kind: draw.KindStroke, Transform: drawnAt(1), Style: draw.Style{Order: 2}}})
		assert.Equal(t, g.recording.Shapes, []draw.Shape{{Path: box, Stroke: stroke}})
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
		errorstest.AssertPanicsWith(t, func() {
			(&engine.Screen{}).Stroke(&box, draw.Stroke{Width: 1, Join: draw.Join(255)}, at(0), draw.Style{})
		}, engine.ErrUnknownJoin, map[string]any{"join": 255})
	})
	t.Run("panics for no cap", func(t *testing.T) {
		errorstest.AssertPanicsWith(t, func() {
			(&engine.Screen{}).Stroke(&box, draw.Stroke{Width: 1, Cap: draw.Cap(7)}, at(0), draw.Style{})
		}, engine.ErrUnknownCap, map[string]any{"cap": 7})
	})
	t.Run("panics for no filter", func(t *testing.T) {
		errorstest.AssertPanicsWith(t, func() {
			(&engine.Screen{}).Stroke(&box, draw.Stroke{Width: 1}, at(0), draw.Style{Filter: draw.Filter(255)})
		}, engine.ErrUnknownFilter, map[string]any{"filter": 255})
	})
	t.Run("is drawn into the frame", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Stroke(&box, draw.Stroke{Width: 2}, at(10), draw.Style{})
		}))

		g.step(1)
		assert.Equal(t, g.Frame.Vertices[4].Position, geom.Pt[float32](10, 1.5))
	})
}

func TestScreen_Annotate(t *testing.T) {
	t.Run("annotates the text over the last commands recorded", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Draw(unit, at(0), draw.Style{})
			screen.Draw(unit, at(1), draw.Style{})
			screen.Draw(unit, at(2), draw.Style{})
			screen.Annotate("two", 2)
		}))

		g.step(1)
		assert.Equal(t, g.recording.Annotations, []draw.Annotation{{Text: "two", First: 1, Count: 2}})
	})
	t.Run("annotations as many as were recorded, and none for a count not positive", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Draw(unit, at(0), draw.Style{})
			screen.Annotate("all", 5)
			screen.Annotate("none", 0)
			screen.Annotate("negative", -2)
		}))

		g.step(1)
		assert.Equal(t, g.recording.Annotations, []draw.Annotation{{Text: "all", First: 0, Count: 1}, {Text: "none", First: 1}, {Text: "negative", First: 1}})
	})
	t.Run("starts every frame with none", func(t *testing.T) {
		first := true
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			if first {
				screen.Annotate("first", 0)
				first = false
			}
		}))

		g.step(2)
		assert.Empty(t, g.recording.Annotations)
	})
}

func TestCanvas_Aim(t *testing.T) {
	t.Run("records onto the target among the commands of the screen, in order", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Draw(unit, at(1), draw.Style{})
			aim(screen, target).Draw(unit, at(2), draw.Style{Order: 1})
		}))

		g.step(1)
		assert.Equal(t, g.recording.Commands, []draw.Command{
			{Sprite: unit, Transform: drawnAt(1)},
			{Target: target.ID, Sprite: unit, Transform: drawnAt(2), Style: draw.Style{Order: 1}},
		})
	})
	t.Run("draws into the target before the screen", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Draw(unit, at(1), draw.Style{})
			aim(screen, target).Draw(unit, at(2), draw.Style{})
		}))

		g.step(1)
		assert.Length(t, g.Frame.Draws, 2)
		assert.Equal(t, g.Frame.Draws[0].Target, target.ID)
		assert.Equal(t, g.Frame.Draws[1].Target, draw.TextureID(0))
	})
	for _, row := range []struct {
		name    string
		texture draw.Texture
	}{
		{"panics for a texture that is not a target", draw.Texture{ID: 2, Size: geom.Sz(4, 4)}},
		{"panics for the zero texture", draw.Texture{}},
	} {
		t.Run(row.name, func(t *testing.T) {
			errorstest.AssertPanicsWith(t, func() {
				var canvas engine.Canvas
				canvas.Aim(&engine.Screen{}, row.texture)
			}, engine.ErrNotTarget, map[string]any{"texture": row.texture.ID})
		})
	}
	t.Run("leaves a canvas kept past its frame panicking with ErrPastFrame", func(t *testing.T) {
		var kept engine.Canvas
		assertPastFrame(t, func(screen *engine.Screen) {
			kept.Aim(screen, target)
		}, func() {
			kept.Draw(unit, at(0), draw.Style{})
		})
	})
	t.Run("keeps the target of a canvas aimed twice in a frame in the order first aimed at", func(t *testing.T) {
		var first, second engine.Canvas
		other := draw.Texture{ID: 10, Size: geom.Sz(4, 4), Target: true}
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			first.Aim(screen, target)
			first.Draw(unit, at(1), draw.Style{})
			second.Aim(screen, other)
			second.Draw(unit, at(2), draw.Style{})
			first.Aim(screen, target)
			first.Draw(unit, at(3), draw.Style{})
		}))

		g.step(1)
		targets := []draw.TextureID{}
		for _, d := range g.Frame.Draws {
			targets = append(targets, d.Target)
		}
		assert.Equal(t, targets, []draw.TextureID{target.ID, other.ID})
	})
	t.Run("records again once aimed again in a later frame", func(t *testing.T) {
		var kept engine.Canvas
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			kept.Aim(screen, target)
			kept.Draw(unit, at(0), draw.Style{})
		}))

		g.step(2)
		assert.Equal(t, g.recording.Commands, []draw.Command{{Target: target.ID, Sprite: unit, Transform: drawnAt(0)}})
	})
}

func TestCanvas_Size(t *testing.T) {
	t.Run("is the size of its texture", func(t *testing.T) {
		screen := &engine.Screen{}

		assert.Equal(t, aim(screen, target).Size(), geom.Sz(16, 8))
	})
	t.Run("panics for the zero canvas", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			(&engine.Canvas{}).Size()
		}, engine.ErrNoScreen)
	})
}

func TestCanvas_Bounds(t *testing.T) {
	screen := &engine.Screen{}

	assert.Equal(t, aim(screen, target).Bounds(), geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(16.0, 8.0)))
}

func TestCanvas_Clear(t *testing.T) {
	t.Run("records a clear of the target among those of the screen, in order", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Clear(dark)
			aim(screen, target).Clear(faint)
		}))

		g.step(1)
		assert.Equal(t, g.recording.Clears, []draw.Clear{{Color: dark}, {Target: target.ID, Color: faint}})
	})
	t.Run("panics for the zero canvas", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			(&engine.Canvas{}).Clear(dark)
		}, engine.ErrNoScreen)
	})
}

func TestCanvas_Sprite(t *testing.T) {
	t.Run("records in texels and draws onto them whatever the scale", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			aim(screen, target).Draw(unit, at(1), draw.Style{})
		}))
		g.Input.Scale = 2

		g.step(1)
		assert.Equal(t, g.recording.Commands[0].Transform, drawnAt(1))
		assert.Equal(t, g.Frame.Vertices[0].Position, geom.Pt[float32](0.5, -0.5))
	})
	t.Run("panics for a sprite of its own texture", func(t *testing.T) {
		errorstest.AssertPanicsWith(t, func() {
			screen := &engine.Screen{}
			aim(screen, target).Draw(target.Sprite(), at(0), draw.Style{})
		}, engine.ErrOwnTexture, map[string]any{"texture": target.ID})
	})
	t.Run("panics for the zero canvas", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			(&engine.Canvas{}).Draw(unit, at(0), draw.Style{})
		}, engine.ErrNoScreen)
	})
}

func TestCanvas_Fill(t *testing.T) {
	t.Run("records a fill of a copy of the path onto the target", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			aim(screen, target).Fill(&box, at(1), draw.Style{})
		}))

		g.step(1)
		assert.Equal(t, g.recording.Commands, []draw.Command{{Kind: draw.KindFill, Target: target.ID, Transform: drawnAt(1)}})
		assert.Equal(t, g.recording.Shapes, []draw.Shape{{Path: box}})
	})
	t.Run("records nothing of an empty path", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			aim(screen, target).Fill(&draw.Path{}, at(1), draw.Style{})
		}))

		g.step(1)
		assert.Empty(t, g.recording.Commands)
	})
	t.Run("panics for the zero canvas", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			(&engine.Canvas{}).Fill(&box, at(0), draw.Style{})
		}, engine.ErrNoScreen)
	})
}

func TestCanvas_Stroke(t *testing.T) {
	t.Run("records a stroke of a copy of the path onto the target", func(t *testing.T) {
		stroke := draw.Stroke{Width: 1}
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			aim(screen, target).Stroke(&box, stroke, at(1), draw.Style{})
		}))

		g.step(1)
		assert.Equal(t, g.recording.Commands, []draw.Command{{Kind: draw.KindStroke, Target: target.ID, Transform: drawnAt(1)}})
		assert.Equal(t, g.recording.Shapes, []draw.Shape{{Path: box, Stroke: stroke}})
	})
	t.Run("panics for no join", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			screen := &engine.Screen{}
			aim(screen, target).Stroke(&box, draw.Stroke{Width: 1, Join: draw.Join(255)}, at(0), draw.Style{})
		}, engine.ErrUnknownJoin)
	})
	t.Run("panics for the zero canvas", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			(&engine.Canvas{}).Stroke(&box, draw.Stroke{Width: 1}, at(0), draw.Style{})
		}, engine.ErrNoScreen)
	})
}

func TestCanvas_Annotate(t *testing.T) {
	t.Run("annotations among the annotations of the screen, over the commands of the screen", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Draw(unit, at(1), draw.Style{})
			canvas := aim(screen, target)
			canvas.Draw(unit, at(2), draw.Style{})
			canvas.Annotate("both", 2)
		}))

		g.step(1)
		assert.Equal(t, g.recording.Annotations, []draw.Annotation{{Text: "both", First: 0, Count: 2}})
	})
	t.Run("panics for the zero canvas", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			(&engine.Canvas{}).Annotate("none", 0)
		}, engine.ErrNoScreen)
	})
}

func TestView_Look(t *testing.T) {
	t.Run("maps the world onto the screen by the camera", func(t *testing.T) {
		camera := draw.Camera{Center: geom.Pt(40.0, -10.0), Zoom: 2, Angle: 0.5}
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			look(screen, camera).Draw(unit, at(3), draw.Style{Order: 1})
		}))

		g.step(1)
		assert.Equal(t, g.recording.Commands, []draw.Command{
			{Sprite: unit, Transform: camera.Matrix(g.Input.Screen).Multiply(at(3)).Cast[float32](), Style: draw.Style{Order: 1}},
		})
	})
	t.Run("puts the world origin in the middle of the screen through the zero camera", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			look(screen, draw.Camera{}).Draw(unit, at(0), draw.Style{})
		}))
		g.Input.Screen = geom.Sz(320, 180)

		g.step(1)
		assert.Equal(t, g.recording.Commands[0].Transform, geom.TranslationMatrix[float32](160, 90))
	})
	t.Run("keeps each view of a frame its own camera", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			left, right := look(screen, draw.Camera{Center: geom.Pt(10.0, 0.0)}), look(screen, draw.Camera{Center: geom.Pt(-10.0, 0.0)})
			left.Draw(unit, at(0), draw.Style{})
			right.Draw(unit, at(0), draw.Style{})
		}))
		g.Input.Screen = geom.Sz(320, 180)

		g.step(1)
		assert.Equal(t, g.recording.Commands[0].Transform, geom.TranslationMatrix[float32](150, 90))
		assert.Equal(t, g.recording.Commands[1].Transform, geom.TranslationMatrix[float32](170, 90))
	})
	t.Run("allocates nothing drawn through as a target once the screen has held as many", func(t *testing.T) {
		var (
			near, far, inside engine.View
			canvas            engine.Canvas
		)
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			near.Look(screen, draw.Camera{})
			far.Look(screen, draw.Camera{Zoom: 2})
			canvas.Aim(screen, target)
			inside.LookInto(&canvas, draw.Camera{})
			for _, onto := range [4]engine.Target{&near, &far, &canvas, &inside} {
				onto.Draw(unit, at(0), draw.Style{})
				onto.Fill(&box, at(0), draw.Style{})
				onto.Stroke(&box, draw.Stroke{Width: 1}, at(0), draw.Style{})
			}
			canvas.Clear(dark)
		}))
		g.step(1)

		assert.Allocates(t, func() {
			g.step(1)
		}, 0)
	})
	t.Run("draws through the camera it looked through last", func(t *testing.T) {
		var view engine.View
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			view.Look(screen, draw.Camera{Center: geom.Pt(10.0, 0.0)})
			view.Draw(unit, at(0), draw.Style{})
			view.Look(screen, draw.Camera{Center: geom.Pt(-10.0, 0.0)})
			view.Draw(unit, at(0), draw.Style{})
		}))
		g.Input.Screen = geom.Sz(320, 180)

		g.step(1)
		assert.Equal(t, g.recording.Commands[0].Transform, geom.TranslationMatrix[float32](150, 90))
		assert.Equal(t, g.recording.Commands[1].Transform, geom.TranslationMatrix[float32](170, 90))
	})
	t.Run("leaves a view kept past its frame panicking with ErrPastFrame", func(t *testing.T) {
		var kept engine.View
		assertPastFrame(t, func(screen *engine.Screen) {
			kept.Look(screen, draw.Camera{})
		}, func() {
			kept.Draw(unit, at(0), draw.Style{})
		})
	})
}

func TestView_LookInto(t *testing.T) {
	t.Run("puts the world origin in the middle of the canvas through the zero camera", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			lookInto(aim(screen, target), draw.Camera{}).Draw(unit, at(0), draw.Style{})
		}))
		g.Input.Screen = geom.Sz(320, 180)

		g.step(1)
		assert.Equal(t, g.recording.Commands, []draw.Command{{Target: target.ID, Sprite: unit, Transform: geom.TranslationMatrix[float32](8, 4)}})
	})
	t.Run("panics for a sprite of the texture of the canvas", func(t *testing.T) {
		errorstest.AssertPanicsWith(t, func() {
			screen := &engine.Screen{}
			lookInto(aim(screen, target), draw.Camera{}).Draw(target.Sprite(), at(0), draw.Style{})
		}, engine.ErrOwnTexture, map[string]any{"texture": target.ID})
	})
	t.Run("panics for the zero canvas", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			new(engine.View).LookInto(&engine.Canvas{}, draw.Camera{})
		}, engine.ErrNoScreen)
	})
	t.Run("panics with ErrPastFrame for a canvas kept past its frame", func(t *testing.T) {
		var kept engine.Canvas
		assertPastFrame(t, func(screen *engine.Screen) {
			kept.Aim(screen, target)
		}, func() {
			new(engine.View).LookInto(&kept, draw.Camera{})
		})
	})
}

func TestView_Sprite(t *testing.T) {
	t.Run("records among the sprites of the screen, in order", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			world := look(screen, draw.Camera{})
			screen.Draw(unit, at(1), draw.Style{})
			world.Draw(unit, at(2), draw.Style{})
			screen.Draw(unit, at(3), draw.Style{})
		}))
		g.Input.Screen = geom.Sz(320, 180)

		g.step(1)
		assert.Length(t, g.recording.Commands, 3)
		assert.Equal(t, g.recording.Commands[1].Transform, geom.TranslationMatrix[float64](160, 90).Multiply(at(2)).Cast[float32]())
	})
	t.Run("panics for the zero view", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			(&engine.View{}).Draw(unit, at(0), draw.Style{})
		}, engine.ErrNoScreen)
	})
}

func TestView_Fill(t *testing.T) {
	t.Run("records among the commands of the screen, mapped by the camera", func(t *testing.T) {
		camera := draw.Camera{Center: geom.Pt(40.0, -10.0), Zoom: 2, Angle: 0.5}
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			look(screen, camera).Fill(&box, at(3), draw.Style{Order: 1})
		}))

		g.step(1)
		assert.Equal(t, g.recording.Commands, []draw.Command{
			{Kind: draw.KindFill, Transform: camera.Matrix(g.Input.Screen).Multiply(at(3)).Cast[float32](), Style: draw.Style{Order: 1}},
		})
		assert.Equal(t, g.recording.Shapes, []draw.Shape{{Path: box}})
	})
	t.Run("panics for the zero view", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			(&engine.View{}).Fill(&box, at(0), draw.Style{})
		}, engine.ErrNoScreen)
	})
}

func TestView_Stroke(t *testing.T) {
	t.Run("records among the commands of the screen, mapped by the camera", func(t *testing.T) {
		camera := draw.Camera{Center: geom.Pt(40.0, -10.0), Zoom: 2, Angle: 0.5}
		stroke := draw.Stroke{Width: 1}
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			look(screen, camera).Stroke(&box, stroke, at(3), draw.Style{Order: 1})
		}))

		g.step(1)
		assert.Equal(t, g.recording.Commands, []draw.Command{
			{Kind: draw.KindStroke, Transform: camera.Matrix(g.Input.Screen).Multiply(at(3)).Cast[float32](), Style: draw.Style{Order: 1}},
		})
		assert.Equal(t, g.recording.Shapes, []draw.Shape{{Path: box, Stroke: stroke}})
	})
	t.Run("panics for the zero view", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			(&engine.View{}).Stroke(&box, draw.Stroke{Width: 1}, at(0), draw.Style{})
		}, engine.ErrNoScreen)
	})
}

func TestView_Annotate(t *testing.T) {
	t.Run("annotations among the annotations of the screen", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			view := look(screen, draw.Camera{})
			view.Draw(unit, at(1), draw.Style{})
			view.Annotate("one", 1)
		}))

		g.step(1)
		assert.Equal(t, g.recording.Annotations, []draw.Annotation{{Text: "one", First: 0, Count: 1}})
	})
	t.Run("panics for the zero view", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			(&engine.View{}).Annotate("none", 0)
		}, engine.ErrNoScreen)
	})
}

func TestDrawing_Clears(t *testing.T) {
	var clears []draw.Clear
	recorder := watcherFunc(func(drawing engine.Drawing) {
		clears = append(clears, drawing.Clears()...)
	})
	g := startWatched(t, recorder, sceneFunc(func(screen *engine.Screen) {
		screen.Clear(dark)
	}))

	g.step(1)
	assert.Equal(t, clears, []draw.Clear{{Color: dark}})
}

func TestDrawing_Commands(t *testing.T) {
	var seen []uint32
	recorder := watcherFunc(func(drawing engine.Drawing) {
		for _, c := range drawing.Commands() {
			seen = append(seen, c.Layer)
		}
	})
	b := sceneFunc(func(screen *engine.Screen) {
		screen.Draw(unit, at(1), draw.Style{})
	})
	a := &scripted{script: script{1: push(b, engine.KeepBelowDrawn)}}
	g := startWatched(t, recorder, a)

	g.step(1)
	assert.Equal(t, seen, []uint32{0, 1})
}

func TestDrawing_Annotations(t *testing.T) {
	var annotations []draw.Annotation
	recorder := watcherFunc(func(drawing engine.Drawing) {
		annotations = append(annotations, drawing.Annotations()...)
	})
	g := startWatched(t, recorder, sceneFunc(func(screen *engine.Screen) {
		screen.Draw(unit, at(1), draw.Style{})
		screen.Annotate("one", 1)
	}))

	g.step(1)
	assert.Equal(t, annotations, []draw.Annotation{{Text: "one", First: 0, Count: 1}})
}

// assertPastFrame asserts that use panics with ErrPastFrame in the frame after the one aim aims in.
func assertPastFrame(t *testing.T, aim func(screen *engine.Screen), use func()) {
	t.Helper()
	drawn := 0
	g := start(t, sceneFunc(func(screen *engine.Screen) {
		drawn++
		switch drawn {
		case 1:
			aim(screen)
		case 2:
			assert.PanicsWith(t, use, engine.ErrPastFrame)
		}
	}))

	g.step(2)
	assert.GreaterOrEqual(t, drawn, 2, "a frame after the one aimed in: ")
}

// aim returns a canvas aimed at the texture through the screen.
func aim(screen *engine.Screen, texture draw.Texture) *engine.Canvas {
	var canvas engine.Canvas
	canvas.Aim(screen, texture)

	return &canvas
}

// look returns a view of the screen through the camera.
func look(screen *engine.Screen, camera draw.Camera) *engine.View {
	var view engine.View
	view.Look(screen, camera)

	return &view
}

// lookInto returns a view of the canvas through the camera.
func lookInto(canvas *engine.Canvas, camera draw.Camera) *engine.View {
	var view engine.View
	view.LookInto(canvas, camera)

	return &view
}
