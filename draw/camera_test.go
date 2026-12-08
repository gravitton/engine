package draw_test

import (
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/geometry/geomtest"
)

func TestCameraFitting(t *testing.T) {
	bounds := geom.BoxFromMinMax(geom.Pt(-20.0, 10.0), geom.Pt(180.0, 60.0))

	t.Run("centers the camera on the bounds", func(t *testing.T) {
		assert.Equal(t, draw.CameraFitting(geom.Sz(400, 300), bounds).Center, geom.Pt(80.0, 35.0))
	})
	t.Run("zooms to the axis that fits tighter", func(t *testing.T) {
		assert.Equal(t, draw.CameraFitting(geom.Sz(400, 300), bounds).Zoom, 2)
		assert.Equal(t, draw.CameraFitting(geom.Sz(1000, 50), bounds).Zoom, 1)
	})
	t.Run("shows the bounds whole on a screen of the size", func(t *testing.T) {
		camera := draw.CameraFitting(screen, bounds)
		view := camera.WorldView(screen).Bounds()

		assert.True(t, view.ContainsBox(bounds))
	})
	t.Run("leaves an even margin for a size smaller than the screen", func(t *testing.T) {
		camera := draw.CameraFitting(screen.Grow(-2*20), bounds)
		box := geom.BoxFromMinMax(camera.ScreenAt(screen, bounds.Min), camera.ScreenAt(screen, bounds.Max))

		geomtest.AssertNumber(t, min(box.Min.X, box.Min.Y, float64(screen.Width)-box.Max.X, float64(screen.Height)-box.Max.Y), 20)
		geomtest.AssertNumber(t, box.Min.X, float64(screen.Width)-box.Max.X)
		geomtest.AssertNumber(t, box.Min.Y, float64(screen.Height)-box.Max.Y)
	})
	t.Run("zooms to one for bounds with no area", func(t *testing.T) {
		point := geom.BoxFromMinMax(geom.Pt(5.0, 5.0), geom.Pt(5.0, 5.0))

		assert.Equal(t, draw.CameraFitting(screen, point), draw.Camera{Center: geom.Pt(5.0, 5.0), Zoom: 1})
	})
	t.Run("zooms to one for a screen with no area", func(t *testing.T) {
		assert.Equal(t, draw.CameraFitting(geom.Sz(-10, 300), bounds).Zoom, 1)
	})
	t.Run("allocates nothing", func(t *testing.T) {

		assert.Allocates(t, func() {
			sinkCamera = draw.CameraFitting(screen, bounds)
		}, 0)
	})
}

func BenchmarkCameraFitting(b *testing.B) {
	bounds := geom.BoxFromMinMax(geom.Pt(-20.0, 10.0), geom.Pt(180.0, 60.0))
	for range b.N {
		sinkCamera = draw.CameraFitting(screen, bounds)
	}
}

func TestCameraFittingWhole(t *testing.T) {
	bounds := geom.BoxFromSize(geom.Sz(200.0, 50.0))

	t.Run("zooms to the largest whole zoom that shows the bounds whole", func(t *testing.T) {
		assert.Equal(t, draw.CameraFittingWhole(geom.Sz(400, 300), bounds).Zoom, 2)
		assert.Equal(t, draw.CameraFittingWhole(geom.Sz(599, 300), bounds).Zoom, 2)
		assert.Equal(t, draw.CameraFittingWhole(geom.Sz(600, 300), bounds).Zoom, 3)
	})
	t.Run("zooms to one for bounds no whole zoom shows whole", func(t *testing.T) {
		assert.Equal(t, draw.CameraFittingWhole(geom.Sz(100, 300), bounds).Zoom, 1)
	})
	t.Run("is the camera fitting the bounds, unturned and pixel perfect", func(t *testing.T) {
		camera := draw.CameraFittingWhole(geom.Sz(500, 300), bounds)

		assert.Equal(t, camera, draw.Camera{Center: draw.CameraFitting(geom.Sz(500, 300), bounds).Center, Zoom: 2, PixelPerfect: true})
	})
	t.Run("agrees with the bounds scaled whole and centered by hand, rounded", func(t *testing.T) {
		for width := 150; width < 900; width += 7 {
			for height := 40; height < 400; height += 11 {
				size := geom.Sz(width, height)

				assert.Equal(t, draw.CameraFittingWhole(size, bounds).Matrix(size), wholeFit(size, bounds.Size()), size.String()+": ")
			}
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		assert.Allocates(t, func() {
			sinkCamera = draw.CameraFittingWhole(screen, bounds)
		}, 0)
	})
}

func BenchmarkCameraFittingWhole(b *testing.B) {
	bounds := geom.BoxFromSize(geom.Sz(200.0, 50.0))
	for range b.N {
		sinkCamera = draw.CameraFittingWhole(screen, bounds)
	}
}

func FuzzCameraFittingWhole(f *testing.F) {
	f.Add(400, 300, 200.0, 50.0)
	f.Add(599, 301, 31.0, 17.0)

	f.Fuzz(func(t *testing.T, width, height int, w, h float64) {
		if width < 1 || height < 1 || width > 1<<14 || height > 1<<14 ||
			w < 1 || w > 1<<12 || h < 1 || h > 1<<12 || math.IsNaN(w) || math.IsNaN(h) {
			return
		}
		size, bounds := geom.Sz(width, height), geom.Sz(math.Round(w), math.Round(h))

		assert.Equal(t, draw.CameraFittingWhole(size, geom.BoxFromSize(bounds)).Matrix(size), wholeFit(size, bounds))
	})
}

func TestCamera_Translate(t *testing.T) {
	vector := geom.Vec(-380.0, 260.0)

	t.Run("moves the center by the vector", func(t *testing.T) {
		assert.Equal(t, draw.Camera{Center: geom.Pt(10.0, 20.0)}.Translate(vector).Center, geom.Pt(-370.0, 280.0))
	})
	t.Run("keeps the zoom, the angle and the rounding", func(t *testing.T) {
		camera := cameras["all"]

		assert.Equal(t, camera.Translate(vector).MoveTo(camera.Center), camera)
	})
	t.Run("returns the camera for no vector, to the bit", func(t *testing.T) {
		for name, camera := range cameras {
			assert.Equal(t, camera.Translate(geom.Vector[float64]{}), camera, name+": ")
		}
		assert.Equal(t, tiny.Translate(geom.Vector[float64]{}), tiny)
	})
	t.Run("agrees with WorldAt across the screen points it moves the world between", func(t *testing.T) {
		from, to := geom.Pt(500.0, 40.0), geom.Pt(120.0, 300.0)
		for name, camera := range cameras {
			exact := unrounded(camera)
			dragged := exact.Translate(exact.WorldAt(screen, from).Subtract(exact.WorldAt(screen, to)))

			geomtest.AssertPoint(t, dragged.WorldAt(screen, to), exact.WorldAt(screen, from), name+": ")
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		camera := cameras["all"]

		assert.Allocates(t, func() {
			sinkCamera = camera.Translate(vector)
		}, 0)
	})
}

func BenchmarkCamera_Translate(b *testing.B) {
	camera := cameras["all"]
	for range b.N {
		sinkCamera = camera.Translate(geom.Vec(-380.0, 260.0))
	}
}

func TestCamera_Pan(t *testing.T) {
	point, offset := geom.Pt(500.0, 40.0), geom.Vec(-380.0, 260.0)

	t.Run("moves the point of the world under a point of the screen by the offset", func(t *testing.T) {
		for name, camera := range cameras {
			panned := unrounded(camera.Pan(offset))

			geomtest.AssertPoint(t, panned.WorldAt(screen, point.Add(offset)), unrounded(camera).WorldAt(screen, point), name+": ")
		}
	})
	t.Run("returns the camera for no offset, to the bit", func(t *testing.T) {
		for name, camera := range cameras {
			assert.Equal(t, camera.Pan(geom.Vector[float64]{}), camera, name+": ")
		}
		assert.Equal(t, tiny.Pan(geom.Vector[float64]{}), tiny)
	})
	t.Run("allocates nothing", func(t *testing.T) {
		camera := cameras["all"]

		assert.Allocates(t, func() {
			sinkCamera = camera.Pan(offset)
		}, 0)
	})
}

func BenchmarkCamera_Pan(b *testing.B) {
	camera := cameras["all"]
	for range b.N {
		sinkCamera = camera.Pan(geom.Vec(-380.0, 260.0))
	}
}

func TestCamera_MoveTo(t *testing.T) {
	t.Run("puts the center at the point", func(t *testing.T) {
		assert.Equal(t, cameras["all"].MoveTo(geom.Pt(3.0, -4.0)).Center, geom.Pt(3.0, -4.0))
	})
	t.Run("draws the point in the middle of the screen", func(t *testing.T) {
		for name, camera := range cameras {
			moved := unrounded(camera.MoveTo(geom.Pt(3.0, -4.0)))

			geomtest.AssertPoint(t, moved.ScreenAt(screen, geom.Pt(3.0, -4.0)), geom.Pt(320.0, 180.0), name+": ")
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		camera := cameras["all"]

		assert.Allocates(t, func() {
			sinkCamera = camera.MoveTo(geom.Pt(3.0, -4.0))
		}, 0)
	})
}

func BenchmarkCamera_MoveTo(b *testing.B) {
	camera := cameras["all"]
	for range b.N {
		sinkCamera = camera.MoveTo(geom.Pt(3.0, -4.0))
	}
}

func TestCamera_MoveAt(t *testing.T) {
	point := geom.Pt(500.0, 40.0)

	t.Run("centers the camera on the point of the world under the point of the screen", func(t *testing.T) {
		for name, camera := range cameras {
			geomtest.AssertPoint(t, camera.MoveAt(screen, point).Center, unrounded(camera).WorldAt(screen, point), name+": ")
		}
	})
	t.Run("returns the camera for the middle of the screen", func(t *testing.T) {
		camera := unrounded(cameras["all"])

		geomtest.AssertPoint(t, camera.MoveAt(screen, geom.Pt(320.0, 180.0)).Center, camera.Center)
	})
	t.Run("allocates nothing", func(t *testing.T) {
		camera := cameras["all"]

		assert.Allocates(t, func() {
			sinkCamera = camera.MoveAt(screen, point)
		}, 0)
	})
}

func BenchmarkCamera_MoveAt(b *testing.B) {
	camera := cameras["all"]
	for range b.N {
		sinkCamera = camera.MoveAt(screen, geom.Pt(500.0, 40.0))
	}
}

func TestCamera_Clamp(t *testing.T) {
	bounds := geom.BoxFromMinMax(geom.Pt(-500.0, -300.0), geom.Pt(700.0, 400.0))

	t.Run("keeps the bounding box of the view within bounds it fits", func(t *testing.T) {
		wide := bounds.Grow(4000)
		for name, camera := range cameras {
			view := unrounded(camera.Translate(geom.Vec(50000.0, -22000.0)).Clamp(screen, wide)).WorldView(screen).Bounds()

			assert.True(t, wide.Grow(1e-9).ContainsBox(view), name+": ")
		}
	})
	t.Run("puts the view against the side it crossed", func(t *testing.T) {
		camera := draw.Camera{Center: geom.Pt(1000.0, 0.0)}.Clamp(screen, bounds)

		assert.Equal(t, camera.Center, geom.Pt(380.0, 0.0))
	})
	t.Run("centers the view on the bounds along an axis where it is the larger", func(t *testing.T) {
		narrow := geom.BoxFromMinMax(geom.Pt(-200.0, -300.0), geom.Pt(400.0, 400.0))
		camera := draw.Camera{Center: geom.Pt(1000.0, 1000.0)}.Clamp(screen, narrow)

		assert.Equal(t, camera.Center, geom.Pt(100.0, 220.0))
	})
	t.Run("returns the camera with its view within the bounds", func(t *testing.T) {
		for name, camera := range cameras {
			assert.Equal(t, camera.Clamp(screen, bounds.Grow(4000)), camera, name+": ")
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		camera := cameras["all"]

		assert.Allocates(t, func() {
			sinkCamera = camera.Clamp(screen, bounds)
		}, 0)
	})
}

func BenchmarkCamera_Clamp(b *testing.B) {
	camera := cameras["all"].Translate(geom.Vec(5000.0, -2200.0))
	bounds := geom.BoxFromMinMax(geom.Pt(-500.0, -300.0), geom.Pt(700.0, 400.0))
	for range b.N {
		sinkCamera = camera.Clamp(screen, bounds)
	}
}

func TestCamera_Rotate(t *testing.T) {
	t.Run("adds the angle to the angle of the camera", func(t *testing.T) {
		assert.Equal(t, draw.Camera{Angle: 0.5}.Rotate(0.25).Angle, 0.75)
	})
	t.Run("normalizes the angle", func(t *testing.T) {
		geomtest.AssertNumber(t, draw.Camera{Angle: 0.5}.Rotate(-1).Angle, 2*math.Pi-0.5)
	})
	t.Run("keeps the center", func(t *testing.T) {
		for name, camera := range cameras {
			assert.Equal(t, camera.Rotate(1.1).Center, camera.Center, name+": ")
		}
	})
	t.Run("agrees with RotateAround the center", func(t *testing.T) {
		for name, camera := range cameras {
			assert.Equal(t, camera.RotateAround(camera.Center, 1.1), camera.Rotate(1.1), name+": ")
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		camera := cameras["all"]

		assert.Allocates(t, func() {
			sinkCamera = camera.Rotate(1.1)
		}, 0)
	})
}

func BenchmarkCamera_Rotate(b *testing.B) {
	camera := cameras["all"]
	for range b.N {
		sinkCamera = camera.Rotate(1.1)
	}
}

func TestCamera_RotateAround(t *testing.T) {
	pivot := geom.Pt(90.0, -35.0)

	t.Run("keeps the pivot in its place on the screen", func(t *testing.T) {
		for name, camera := range cameras {
			rotated := unrounded(camera.RotateAround(pivot, 0.9))

			geomtest.AssertPoint(t, rotated.ScreenAt(screen, pivot), unrounded(camera).ScreenAt(screen, pivot), name+": ")
		}
	})
	t.Run("adds the angle to the angle of the camera", func(t *testing.T) {
		assert.Equal(t, draw.Camera{Angle: 0.5}.RotateAround(pivot, 0.25).Angle, 0.75)
	})
	t.Run("returns the camera turned back by the negated angle", func(t *testing.T) {
		for name, camera := range cameras {
			back := camera.RotateAround(pivot, 0.9).RotateAround(pivot, -0.9)

			geomtest.AssertPoint(t, back.Center, camera.Center, name+": ")
			geomtest.AssertAngle(t, back.Angle, camera.Angle, name+": ")
		}
	})
	t.Run("returns the camera for a zero angle, to the bit", func(t *testing.T) {
		for name, camera := range cameras {
			assert.Equal(t, camera.RotateAround(pivot, 0), camera, name+": ")
		}
		assert.Equal(t, tiny.RotateAround(geom.Pt(1.0, 0.3), 0), tiny)
	})
	t.Run("allocates nothing", func(t *testing.T) {
		camera := cameras["all"]

		assert.Allocates(t, func() {
			sinkCamera = camera.RotateAround(pivot, 0.9)
		}, 0)
	})
}

func BenchmarkCamera_RotateAround(b *testing.B) {
	camera := cameras["all"]
	for range b.N {
		sinkCamera = camera.RotateAround(geom.Pt(90.0, -35.0), 0.9)
	}
}

func TestCamera_RotateAt(t *testing.T) {
	point := geom.Pt(500.0, 40.0)

	t.Run("keeps the point of the world under the point of the screen", func(t *testing.T) {
		for name, camera := range cameras {
			rotated := unrounded(camera.RotateAt(screen, point, 0.9))

			geomtest.AssertPoint(t, rotated.WorldAt(screen, point), unrounded(camera).WorldAt(screen, point), name+": ")
		}
	})
	t.Run("agrees with Rotate about the middle of the screen", func(t *testing.T) {
		for name, camera := range cameras {
			rotated := camera.RotateAt(screen, geom.Pt(320.0, 180.0), 0.9)

			geomtest.AssertPoint(t, rotated.Center, camera.Center, name+": ")
			assert.Equal(t, rotated.Angle, camera.Rotate(0.9).Angle, name+": ")
		}
	})
	t.Run("returns the camera for a zero angle, to the bit", func(t *testing.T) {
		for name, camera := range cameras {
			assert.Equal(t, camera.RotateAt(screen, point, 0), camera, name+": ")
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		camera := cameras["all"]

		assert.Allocates(t, func() {
			sinkCamera = camera.RotateAt(screen, point, 0.9)
		}, 0)
	})
}

func BenchmarkCamera_RotateAt(b *testing.B) {
	camera := cameras["all"]
	for range b.N {
		sinkCamera = camera.RotateAt(screen, geom.Pt(500.0, 40.0), 0.9)
	}
}

func TestCamera_ZoomAround(t *testing.T) {
	pivot := geom.Pt(90.0, -35.0)

	t.Run("keeps the pivot in its place on the screen", func(t *testing.T) {
		for name, camera := range cameras {
			zoomed := unrounded(camera.ZoomAround(pivot, 1.25))

			geomtest.AssertPoint(t, zoomed.ScreenAt(screen, pivot), unrounded(camera).ScreenAt(screen, pivot), name+": ")
		}
	})
	t.Run("multiplies the zoom by the factor", func(t *testing.T) {
		assert.Equal(t, draw.Camera{Zoom: 2}.ZoomAround(pivot, 1.5).Zoom, 3)
	})
	t.Run("multiplies the zero zoom as one", func(t *testing.T) {
		assert.Equal(t, draw.Camera{}.ZoomAround(pivot, 1.5).Zoom, 1.5)
	})
	t.Run("returns the camera for a factor of zero", func(t *testing.T) {
		camera := cameras["all"]

		assert.Equal(t, camera.ZoomAround(pivot, 0), camera)
	})
	t.Run("returns the camera for a factor of one, to the bit", func(t *testing.T) {
		for name, camera := range cameras {
			assert.Equal(t, camera.ZoomAround(pivot, 1), camera, name+": ")
		}
		assert.Equal(t, tiny.ZoomAround(geom.Pt(1.0, 0.3), 1), tiny)
	})
	t.Run("keeps a camera zoomed about its center on it", func(t *testing.T) {
		camera := cameras["all"]

		assert.Equal(t, camera.ZoomAround(camera.Center, 3).Center, camera.Center)
	})
	t.Run("returns the camera zoomed back by the inverse factor", func(t *testing.T) {
		for name, camera := range cameras {
			back := camera.ZoomAround(pivot, 1.25).ZoomAround(pivot, 0.8)

			geomtest.AssertPoint(t, back.Center, camera.Center, name+": ")
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		camera := cameras["all"]

		assert.Allocates(t, func() {
			sinkCamera = camera.ZoomAround(pivot, 1.25)
		}, 0)
	})
}

func BenchmarkCamera_ZoomAround(b *testing.B) {
	camera := cameras["all"]
	for range b.N {
		sinkCamera = camera.ZoomAround(geom.Pt(90.0, -35.0), 1.25)
	}
}

func TestCamera_ZoomAt(t *testing.T) {
	point := geom.Pt(500.0, 40.0)

	t.Run("keeps the point of the world under the point of the screen", func(t *testing.T) {
		for name, camera := range cameras {
			zoomed := unrounded(camera.ZoomAt(screen, point, 1.25))

			geomtest.AssertPoint(t, zoomed.WorldAt(screen, point), unrounded(camera).WorldAt(screen, point), name+": ")
		}
	})
	t.Run("keeps a camera zoomed about the middle of the screen on its center", func(t *testing.T) {
		for name, camera := range cameras {
			geomtest.AssertPoint(t, camera.ZoomAt(screen, geom.Pt(320.0, 180.0), 3).Center, camera.Center, name+": ")
		}
	})
	t.Run("returns the camera for a factor of zero", func(t *testing.T) {
		camera := cameras["all"]

		assert.Equal(t, camera.ZoomAt(screen, point, 0), camera)
	})
	t.Run("returns the camera for a factor of one, to the bit", func(t *testing.T) {
		for name, camera := range cameras {
			assert.Equal(t, camera.ZoomAt(screen, point, 1), camera, name+": ")
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		camera := cameras["all"]

		assert.Allocates(t, func() {
			sinkCamera = camera.ZoomAt(screen, point, 1.25)
		}, 0)
	})
}

func BenchmarkCamera_ZoomAt(b *testing.B) {
	camera := cameras["all"]
	for range b.N {
		sinkCamera = camera.ZoomAt(screen, geom.Pt(500.0, 40.0), 1.25)
	}
}

func TestCamera_Lerp(t *testing.T) {
	from := draw.Camera{Center: geom.Pt(0.0, 10.0), Zoom: 1, Angle: 3}
	to := draw.Camera{Center: geom.Pt(20.0, 30.0), Zoom: 3, Angle: -3, PixelPerfect: true}

	t.Run("returns the camera lerped to itself", func(t *testing.T) {
		for name, camera := range cameras {
			assert.Equal(t, camera.Lerp(camera, 0.3), camera, name+": ")
		}
	})
	t.Run("starts at the camera", func(t *testing.T) {
		assert.Equal(t, from.Lerp(to, 0), from)
	})
	t.Run("ends at the given one but for PixelPerfect", func(t *testing.T) {
		lerped := from.Lerp(to, 1)

		geomtest.AssertPoint(t, lerped.Center, to.Center)
		assert.Equal(t, lerped.Zoom, to.Zoom)
		geomtest.AssertAngle(t, lerped.Angle, to.Angle)
		assert.False(t, lerped.PixelPerfect)
	})
	t.Run("moves the center and the zoom along a line", func(t *testing.T) {
		lerped := from.Lerp(to, 0.25)

		geomtest.AssertPoint(t, lerped.Center, geom.Pt(5.0, 15.0))
		assert.Equal(t, lerped.Zoom, 1.5)
	})
	t.Run("turns the shorter way round", func(t *testing.T) {
		geomtest.AssertAngle(t, from.Lerp(to, 0.5).Angle, math.Pi)
	})
	t.Run("normalizes the angle", func(t *testing.T) {
		assert.Equal(t, draw.Camera{Angle: 0.5}.Lerp(draw.Camera{Angle: -1}, 1).Angle, geom.NormalizeAngle(-1))
	})
	t.Run("takes the zero zoom as one", func(t *testing.T) {
		assert.Equal(t, draw.Camera{}.Lerp(draw.Camera{Zoom: 3}, 0.5).Zoom, 2)
	})
	t.Run("allocates nothing", func(t *testing.T) {

		assert.Allocates(t, func() {
			sinkCamera = from.Lerp(to, 0.25)
		}, 0)
	})
}

func BenchmarkCamera_Lerp(b *testing.B) {
	from, to := cameras["zero"], cameras["all"]
	for range b.N {
		sinkCamera = from.Lerp(to, 0.25)
	}
}

func TestCamera_Matrix(t *testing.T) {
	t.Run("maps the origin to the middle of the screen with the zero camera", func(t *testing.T) {
		assert.Equal(t, draw.Camera{}.Matrix(screen), geom.TranslationMatrix[float64](320, 180))
	})
	t.Run("maps the center within half a pixel of the middle of the screen", func(t *testing.T) {
		for name, camera := range cameras {
			offset := camera.Center.Transform(camera.Matrix(screen)).Subtract(geom.Pt[float64](320, 180)).Abs()

			assert.LessOrEqual(t, max(offset.X, offset.Y), 0.5, name+": ")
		}
	})
	t.Run("covers zoom pixels with a unit of the world", func(t *testing.T) {
		m := draw.Camera{Center: geom.Pt(160.0, 90.0), Zoom: 2}.Matrix(screen)
		step := geom.Pt[float64](1, 1).Transform(m).Subtract(geom.Pt[float64](0, 0).Transform(m))

		assert.Equal(t, step, geom.Vec[float64](2, 2))
	})
	t.Run("turns the world against the camera", func(t *testing.T) {
		turned := geom.Pt[float64](10, 0).Transform(draw.Camera{Angle: math.Pi / 2}.Matrix(screen))

		geomtest.AssertPoint(t, turned, geom.Pt[float64](320, 170))
	})
	t.Run("rounds the translation to whole pixels when pixel perfect", func(t *testing.T) {
		m := draw.Camera{Center: geom.Pt(10.3, -4.6), PixelPerfect: true}.Matrix(geom.Sz(641, 360))

		assert.Equal(t, m.Translation(), geom.Vec[float64](310, 185))
	})
	t.Run("keeps the translation unrounded otherwise", func(t *testing.T) {
		m := draw.Camera{Center: geom.Pt(10.25, -4.5)}.Matrix(geom.Sz(641, 360))

		assert.Equal(t, m.Translation(), geom.Vec[float64](310.25, 184.5))
	})
	t.Run("allocates nothing", func(t *testing.T) {
		camera := cameras["all"]

		assert.Allocates(t, func() {
			sinkMatrix = camera.Matrix(screen)
		}, 0)
	})
}

func BenchmarkCamera_Matrix(b *testing.B) {
	camera := cameras["all"]
	for range b.N {
		sinkMatrix = camera.Matrix(screen)
	}
}

func TestCamera_ScreenAt(t *testing.T) {
	t.Run("is the point under Matrix", func(t *testing.T) {
		point := geom.Pt(37.5, -12.25)
		for name, camera := range cameras {
			assert.Equal(t, camera.ScreenAt(screen, point), point.Transform(camera.Matrix(screen)), name+": ")
		}
	})
	t.Run("returns the middle of the screen at the center", func(t *testing.T) {
		for name, camera := range cameras {
			geomtest.AssertPoint(t, unrounded(camera).ScreenAt(screen, camera.Center), geom.Pt(320.0, 180.0), name+": ")
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		camera := cameras["all"]

		assert.Allocates(t, func() {
			sinkPoint = camera.ScreenAt(screen, geom.Pt(37.5, -12.25))
		}, 0)
	})
}

func BenchmarkCamera_ScreenAt(b *testing.B) {
	camera := cameras["all"]
	for range b.N {
		sinkPoint = camera.ScreenAt(screen, geom.Pt(37.5, -12.25))
	}
}

func TestCamera_WorldAt(t *testing.T) {
	t.Run("undoes ScreenAt", func(t *testing.T) {
		point := geom.Pt(37.5, -12.25)
		for name, camera := range cameras {
			geomtest.AssertPoint(t, camera.WorldAt(screen, camera.ScreenAt(screen, point)), point, name+": ")
		}
	})
	t.Run("returns the center at the middle of the screen", func(t *testing.T) {
		for name, camera := range cameras {
			geomtest.AssertPoint(t, unrounded(camera).WorldAt(screen, geom.Pt(320.0, 180.0)), camera.Center, name+": ")
		}
	})
	t.Run("answers at a zoom too small for a determinant", func(t *testing.T) {
		assert.Equal(t, draw.Camera{Zoom: 1e-200}.WorldAt(screen, geom.Pt(320.0, 180.0)), geom.Pt(0.0, 0.0))
	})
	t.Run("allocates nothing", func(t *testing.T) {
		camera := cameras["all"]

		assert.Allocates(t, func() {
			sinkPoint = camera.WorldAt(screen, geom.Pt(500.0, 40.0))
		}, 0)
	})
}

func BenchmarkCamera_WorldAt(b *testing.B) {
	camera := cameras["all"]
	for range b.N {
		sinkPoint = camera.WorldAt(screen, geom.Pt(500.0, 40.0))
	}
}

func TestCamera_WorldView(t *testing.T) {
	t.Run("has the corners of the screen at its vertices", func(t *testing.T) {
		corners := []geom.Point[float64]{geom.Pt(0.0, 0.0), geom.Pt(640.0, 0.0), geom.Pt(640.0, 360.0), geom.Pt(0.0, 360.0)}
		for name, camera := range cameras {
			view := camera.WorldView(screen)
			for _, corner := range corners {
				world := camera.WorldAt(screen, corner)
				nearest := math.Inf(1)
				for vertex := range view.Vertices() {
					nearest = min(nearest, vertex.DistanceTo(world))
				}

				assert.Less(t, nearest, 1e-9, name+": ")
			}
		}
	})
	t.Run("is the screen over the zoom about the center, turned by the angle", func(t *testing.T) {
		camera := draw.Camera{Center: geom.Pt(30.0, -20.0), Zoom: 2, Angle: 0.5}

		geomtest.AssertRectangle(t, camera.WorldView(screen), geom.Rect(camera.Center, geom.Sz(320.0, 180.0), 0.5))
	})
	t.Run("allocates nothing", func(t *testing.T) {
		camera := cameras["all"]

		assert.Allocates(t, func() {
			sinkRectangle = camera.WorldView(screen)
		}, 0)
	})
}

func BenchmarkCamera_WorldView(b *testing.B) {
	camera := cameras["all"]
	for range b.N {
		sinkRectangle = camera.WorldView(screen)
	}
}

// wholeFit returns the matrix that draws bounds of the size from the origin in the middle of a
// screen of the size at the largest whole zoom that shows them whole, at least one, its corner
// rounded to whole points.
func wholeFit(screen geom.Size[int], bounds geom.Size[float64]) geom.Matrix[float64] {
	zoom := max(1, math.Floor(bounds.FitFactor(screen.Float())))
	corner := screen.Float().Vector().Subtract(bounds.Vector().Multiply(zoom)).Divide(2).Round()

	return geom.TranslationMatrix(corner.XY()).Scale(zoom, zoom)
}

// unrounded returns the camera with PixelPerfect off, so its mapping is exact on its fields.
func unrounded(camera draw.Camera) draw.Camera {
	camera.PixelPerfect = false

	return camera
}

var (
	sinkCamera    draw.Camera
	sinkMatrix    geom.Matrix[float64]
	sinkPoint     geom.Point[float64]
	sinkRectangle geom.Rectangle[float64]

	// screen is the size of the screen the cameras of the tests map onto.
	screen = geom.Sz(640, 360)

	// cameras are cameras of every kind of change the fields make: none, a move, a zoom, a turn, a
	// rounding to whole pixels, and all of them.
	cameras = map[string]draw.Camera{
		"zero":          {},
		"moved":         {Center: geom.Pt(160.0, -90.0)},
		"zoomed":        {Zoom: 2.5},
		"turned":        {Angle: 0.7},
		"pixel perfect": {Center: geom.Pt(10.3, -4.6), Zoom: 1.5, PixelPerfect: true},
		"all":           {Center: geom.Pt(-40.0, 75.5), Zoom: 0.4, Angle: 4.1, PixelPerfect: true},
	}
	tiny = draw.Camera{Center: geom.Pt(1e-17, 0.1)}
)
