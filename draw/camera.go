package draw

import (
	"math"

	geom "github.com/gravitton/geometry"
)

// Camera maps the world onto the screen: its center to the middle of the screen, zoomed and turned
// about it. The zero value maps the world origin to the middle of the screen, one pixel per unit.
type Camera struct {
	// Center is the point of the world at the middle of the screen.
	Center geom.Point[float64]
	// Zoom is how many pixels a unit of the world covers, one when zero.
	Zoom float64
	// Angle is how far the camera is turned, in radians by increasing angle, so the world turns the
	// other way on the screen.
	Angle float64
	// PixelPerfect rounds the translation of the mapping to whole pixels, so whole units land on
	// whole pixels at a whole zoom, unturned.
	PixelPerfect bool
}

// CameraFitting returns the unturned camera centered on the bounds, at the largest zoom that shows
// them whole on a screen of the size, and at the zoom of one for bounds or a screen with no area.
// A size smaller than the screen drawn on leaves an even margin around them.
func CameraFitting(bounds geom.Box[float64], screen geom.Size[int]) Camera {
	zoom := bounds.Size().FitFactor(screen.Float())
	if zoom <= 0 {
		zoom = 1
	}

	return Camera{bounds.Center(), zoom, 0, false}
}

// Translate returns the camera with its center moved by the vector.
func (c Camera) Translate(vector geom.Vector[float64]) Camera {
	return Camera{c.Center.Add(vector), c.Zoom, c.Angle, c.PixelPerfect}
}

// Pan returns the camera with the world moved on the screen by the offset in pixels.
func (c Camera) Pan(offset geom.Vector[float64]) Camera {
	return c.Translate(offset.Rotate(c.Angle).Divide(c.zoom()).Negate())
}

// MoveTo returns the camera with its center at the point.
func (c Camera) MoveTo(point geom.Point[float64]) Camera {
	return Camera{point, c.Zoom, c.Angle, c.PixelPerfect}
}

// MoveAt returns the camera with its center at the point of the world under the point of a screen
// of the size. On a PixelPerfect camera the point is taken to half a pixel.
func (c Camera) MoveAt(screen geom.Size[int], point geom.Point[float64]) Camera {
	return c.MoveTo(c.unrounded().WorldAt(screen, point))
}

// Clamp returns the camera moved the least that keeps the bounding box of its view of a screen of the
// size within the bounds, and centered on them along an axis where that box is the larger. On a
// PixelPerfect camera the box keeps within the bounds to half a pixel.
func (c Camera) Clamp(screen geom.Size[int], bounds geom.Box[float64]) Camera {
	view := c.unrounded().WorldView(screen).Bounds()

	return c.Translate(view.Clamp(bounds).Center().Subtract(view.Center()))
}

// Rotate returns the camera turned by the angle in radians about its center. The stored angle is
// normalized to [0, 2π).
func (c Camera) Rotate(angle float64) Camera {
	return Camera{c.Center, c.Zoom, geom.NormalizeAngle(c.Angle + angle), c.PixelPerfect}
}

// RotateAround returns the camera turned by the angle in radians about the pivot, which keeps its
// place on the screen. The stored angle is normalized to [0, 2π).
func (c Camera) RotateAround(pivot geom.Point[float64], angle float64) Camera {
	return c.Rotate(angle).MoveTo(c.Center.RotateAround(pivot, angle))
}

// RotateAt returns the camera turned by the angle in radians about the point of a screen of the
// size, which keeps the point of the world under it. The stored angle is normalized to [0, 2π). On
// a PixelPerfect camera the point is kept to half a pixel.
func (c Camera) RotateAt(screen geom.Size[int], point geom.Point[float64], angle float64) Camera {
	return c.RotateAround(c.unrounded().WorldAt(screen, point), angle)
}

// ZoomAround returns the camera zoomed by the factor about the pivot, which keeps its place on the
// screen. A factor of zero returns the camera.
func (c Camera) ZoomAround(pivot geom.Point[float64], factor float64) Camera {
	if factor == 0 {
		return c
	}

	return Camera{pivot.Add(c.Center.Subtract(pivot).Divide(factor)), c.zoom() * factor, c.Angle, c.PixelPerfect}
}

// ZoomAt returns the camera zoomed by the factor about the point of a screen of the size, which
// keeps the point of the world under it. A factor of zero returns the camera. On a PixelPerfect
// camera the point is kept to half a pixel.
func (c Camera) ZoomAt(screen geom.Size[int], point geom.Point[float64], factor float64) Camera {
	return c.ZoomAround(c.unrounded().WorldAt(screen, point), factor)
}

// unrounded returns the camera with PixelPerfect off, whose mapping the methods taking a screen keep
// to, since a move changes how the translation rounds.
func (c Camera) unrounded() Camera {
	return Camera{c.Center, c.Zoom, c.Angle, false}
}

// Lerp returns the camera the fraction t of the way to the given one: its center and zoom along a
// straight line, the zero zoom taken as one unless both are zero, its angle the shorter way
// round, normalized to [0, 2π), and PixelPerfect of this camera.
func (c Camera) Lerp(camera Camera, t float64) Camera {
	return Camera{c.Center.Lerp(camera.Center, t), c.lerpZoom(camera, t), geom.NormalizeAngle(geom.LerpAngle(c.Angle, camera.Angle, t)), c.PixelPerfect}
}

// lerpZoom returns the zoom of Lerp, kept zero between two zero zooms so a camera lerped to itself
// is itself.
func (c Camera) lerpZoom(camera Camera, t float64) float64 {
	if c.Zoom == 0 && camera.Zoom == 0 {
		return 0
	}

	return geom.Lerp(c.zoom(), camera.zoom(), t)
}

// Matrix returns the transform from the world onto a screen of the size.
func (c Camera) Matrix(screen geom.Size[int]) geom.Matrix[float32] {
	return c.matrix(screen).Cast[float32]()
}

// ScreenAt returns the point of a screen of the size at the point of the world, the mapping of
// Matrix computed in float64.
func (c Camera) ScreenAt(screen geom.Size[int], point geom.Point[float64]) geom.Point[float64] {
	return point.Transform(c.matrix(screen))
}

// WorldAt returns the point of the world at the point of a screen of the size, the inverse of
// ScreenAt.
func (c Camera) WorldAt(screen geom.Size[int], point geom.Point[float64]) geom.Point[float64] {
	return point.Transform(c.inverse(screen))
}

// WorldView returns the part of the world a screen of the size shows, turned by the angle.
func (c Camera) WorldView(screen geom.Size[int]) geom.Rectangle[float64] {
	return geom.RectangleFromSize(screen.Float()).Transform(c.inverse(screen))
}

// matrix returns the mapping of Matrix in float64, which WorldAt inverts without the rounding of
// float32.
func (c Camera) matrix(screen geom.Size[int]) geom.Matrix[float64] {
	zoom := c.zoom()
	m := geom.TRSMatrix(float64(screen.Width)/2, float64(screen.Height)/2, -c.Angle, zoom, zoom).Translate(-c.Center.X, -c.Center.Y)
	if c.PixelPerfect {
		m.C, m.F = math.Round(m.C), math.Round(m.F)
	}

	return m
}

// inverse returns the inverse of matrix put together from the parts of the camera rather than
// through a determinant, which underflows to zero at a tiny zoom where Inverse would panic.
func (c Camera) inverse(screen geom.Size[int]) geom.Matrix[float64] {
	m := c.matrix(screen)
	zoom := 1 / c.zoom()

	return geom.TRSMatrix(0, 0, c.Angle, zoom, zoom).Translate(-m.C, -m.F)
}

// zoom returns the zoom the camera draws at: its Zoom, or one for the zero zoom.
func (c Camera) zoom() float64 {
	if c.Zoom == 0 {
		return 1
	}

	return c.Zoom
}
