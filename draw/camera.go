package draw

import (
	"math"

	geom "github.com/gravitton/geometry"
)

// Camera maps the world onto the screen: its center to the middle of the screen, zoomed and turned
// about it. A method that turns the camera stores its angle normalized to [0, 2π). The zero value
// maps the world origin to the middle of the screen, one point of the screen per unit.
type Camera struct {
	// Center is the point of the world at the middle of the screen.
	Center geom.Point[float64]
	// Zoom is how many points of the screen a unit of the world covers, one when zero.
	Zoom float64
	// Angle is how far the camera is turned, in radians by increasing angle, so the world turns the
	// other way on the screen.
	Angle float64
	// PixelPerfect rounds the translation of the mapping to whole points, so whole units land on
	// whole points at a whole zoom, unturned, and on whole pixels where a point is a whole number
	// of them. A method that changes the camera about a point or a view of the screen then holds it
	// to half a point.
	PixelPerfect bool
}

// CameraFitting returns the unturned camera centered on the bounds, at the largest zoom that shows
// them whole on a screen of the size, and at the zoom of one for bounds or a screen with no area.
// A size smaller than the screen drawn on leaves an even margin around them.
func CameraFitting(screen geom.Size[int], bounds geom.Box[float64]) Camera {
	zoom := bounds.Size().FitFactor(screen.Float())
	if zoom <= 0 {
		zoom = 1
	}

	return Camera{Center: bounds.Center(), Zoom: zoom}
}

// CameraFittingWhole returns the camera of CameraFitting at the largest whole zoom that shows the
// bounds whole, one where none does, and pixel perfect, so a world drawn at its pixel size keeps
// every texel a square of whole points.
func CameraFittingWhole(screen geom.Size[int], bounds geom.Box[float64]) Camera {
	fitting := CameraFitting(screen, bounds)

	return Camera{
		Center:       fitting.Center,
		Zoom:         max(1, math.Floor(fitting.Zoom)),
		PixelPerfect: true,
	}
}

// Translate returns the camera with its center moved by the vector.
func (c Camera) Translate(vector geom.Vector[float64]) Camera {
	return Camera{
		Center:       c.Center.Add(vector),
		Zoom:         c.Zoom,
		Angle:        c.Angle,
		PixelPerfect: c.PixelPerfect,
	}
}

// Pan returns the camera with the world moved on the screen by the offset in points.
func (c Camera) Pan(offset geom.Vector[float64]) Camera {
	return c.Translate(offset.Rotate(c.Angle).Divide(c.zoom()).Negate())
}

// MoveTo returns the camera with its center at the point.
func (c Camera) MoveTo(point geom.Point[float64]) Camera {
	return Camera{
		Center:       point,
		Zoom:         c.Zoom,
		Angle:        c.Angle,
		PixelPerfect: c.PixelPerfect,
	}
}

// MoveAt returns the camera with its center at the point of the world under the point of a screen
// of the size.
func (c Camera) MoveAt(screen geom.Size[int], point geom.Point[float64]) Camera {
	return c.MoveTo(c.unrounded().WorldAt(screen, point))
}

// Clamp returns the camera moved the least that keeps the bounding box of its view of a screen of
// the size within the bounds, and centered on them along an axis where that box is the larger.
func (c Camera) Clamp(screen geom.Size[int], bounds geom.Box[float64]) Camera {
	view := c.unrounded().WorldView(screen).Bounds()

	return c.Translate(view.Clamp(bounds).Center().Subtract(view.Center()))
}

// Rotate returns the camera turned by the angle in radians about its center.
func (c Camera) Rotate(angle float64) Camera {
	return Camera{
		Center:       c.Center,
		Zoom:         c.Zoom,
		Angle:        geom.NormalizeAngle(c.Angle + angle),
		PixelPerfect: c.PixelPerfect,
	}
}

// RotateAround returns the camera turned by the angle in radians about the pivot, which keeps its
// place on the screen.
func (c Camera) RotateAround(pivot geom.Point[float64], angle float64) Camera {
	return c.Rotate(angle).MoveTo(c.Center.RotateAround(pivot, angle))
}

// RotateAt returns the camera turned by the angle in radians about the point of a screen of the
// size, which keeps the point of the world under it.
func (c Camera) RotateAt(screen geom.Size[int], point geom.Point[float64], angle float64) Camera {
	return c.RotateAround(c.unrounded().WorldAt(screen, point), angle)
}

// ZoomAround returns the camera zoomed by the factor about the pivot, which keeps its place on the
// screen. A factor of zero or one returns the camera.
func (c Camera) ZoomAround(pivot geom.Point[float64], factor float64) Camera {
	if factor == 0 || factor == 1 {
		return c
	}

	return Camera{
		Center:       pivot.Add(c.Center.Subtract(pivot).Divide(factor)),
		Zoom:         c.zoom() * factor,
		Angle:        c.Angle,
		PixelPerfect: c.PixelPerfect,
	}
}

// ZoomAt returns the camera zoomed by the factor about the point of a screen of the size, which
// keeps the point of the world under it. A factor of zero or one returns the camera.
func (c Camera) ZoomAt(screen geom.Size[int], point geom.Point[float64], factor float64) Camera {
	return c.ZoomAround(c.unrounded().WorldAt(screen, point), factor)
}

// unrounded returns the camera with PixelPerfect off, whose mapping the methods taking a screen
// keep to, since a move changes how the translation rounds.
func (c Camera) unrounded() Camera {
	return Camera{Center: c.Center, Zoom: c.Zoom, Angle: c.Angle}
}

// Lerp returns the camera the fraction t of the way to the given one: its center and zoom along a
// straight line, the zero zoom taken as one unless both are zero, its angle the shorter way
// round, and PixelPerfect of this camera.
func (c Camera) Lerp(camera Camera, t float64) Camera {
	return Camera{
		Center:       c.Center.Lerp(camera.Center, t),
		Zoom:         c.lerpZoom(camera, t),
		Angle:        geom.NormalizeAngle(geom.LerpAngle(c.Angle, camera.Angle, t)),
		PixelPerfect: c.PixelPerfect,
	}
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
func (c Camera) Matrix(screen geom.Size[int]) geom.Matrix[float64] {
	zoom := c.zoom()
	m := geom.TRSMatrix(float64(screen.Width)/2, float64(screen.Height)/2, -c.Angle, zoom, zoom).Translate(-c.Center.X, -c.Center.Y)
	if c.PixelPerfect {
		m.C, m.F = math.Round(m.C), math.Round(m.F)
	}

	return m
}

// ScreenAt returns the point of a screen of the size at the point of the world, the mapping of
// Matrix.
func (c Camera) ScreenAt(screen geom.Size[int], point geom.Point[float64]) geom.Point[float64] {
	return point.Transform(c.Matrix(screen))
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

// inverse returns the inverse of Matrix put together from the parts of the camera rather than
// through a determinant, which underflows to zero at a tiny zoom where Inverse would panic.
func (c Camera) inverse(screen geom.Size[int]) geom.Matrix[float64] {
	m := c.Matrix(screen)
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
