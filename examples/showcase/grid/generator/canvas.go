package main

import (
	"image"
	"image/color"
	"math"
)

// samples is how many samples a pixel of a canvas is painted at along each axis, averaged so the
// edges of what is painted are smooth.
const samples = 4

// point is a point of a canvas, in pixels.
type point struct {
	x, y float64
}

// pt returns the point at the coordinates.
func pt(x, y float64) point {
	return point{x, y}
}

// add returns the point moved by the offsets.
func (p point) add(dx, dy float64) point {
	return point{p.x + dx, p.y + dy}
}

// tone is a color of straight alpha, its components from zero to one.
type tone struct {
	r, g, b, a float64
}

// rgb returns the opaque tone of the components from 0 to 255.
func rgb(r, g, b float64) tone {
	return tone{r / 255, g / 255, b / 255, 1}
}

// gray returns the opaque gray of the level from 0 to 255.
func gray(level float64) tone {
	return rgb(level, level, level)
}

// ink is the color of every outline.
var ink = rgb(28, 28, 30)

// alpha returns the tone at the opacity.
func (t tone) alpha(opacity float64) tone {
	t.a *= opacity

	return t
}

// mix returns the tone the share of the way to the other.
func (t tone) mix(other tone, share float64) tone {
	lerp := func(a, b float64) float64 {
		return a + (b-a)*share
	}

	return tone{lerp(t.r, other.r), lerp(t.g, other.g), lerp(t.b, other.b), lerp(t.a, other.a)}
}

// scaled returns the tone with its color scaled by the factor.
func (t tone) scaled(factor float64) tone {
	return tone{math.Min(t.r*factor, 1), math.Min(t.g*factor, 1), math.Min(t.b*factor, 1), t.a}
}

// canvas is a picture painted at samples of its pixels, premultiplied.
type canvas struct {
	width, height int
	samples       []tone
}

// newCanvas returns the transparent canvas of the size in pixels.
func newCanvas(width, height int) *canvas {
	return &canvas{width: width, height: height, samples: make([]tone, width*height*samples*samples)}
}

// paint paints the tone over the sample at the column and row of samples.
func (c *canvas) paint(sx, sy int, t tone) {
	if sx < 0 || sy < 0 || sx >= c.width*samples || sy >= c.height*samples {
		return
	}

	under := &c.samples[sy*c.width*samples+sx]
	under.r = t.r*t.a + under.r*(1-t.a)
	under.g = t.g*t.a + under.g*(1-t.a)
	under.b = t.b*t.a + under.b*(1-t.a)
	under.a = t.a + under.a*(1-t.a)
}

// fill paints every sample inside the box whose center the inside reports, in the tone the paint
// returns at it.
func (c *canvas) fill(min, max point, inside func(p point) bool, paint func(p point) tone) {
	for sy := int(math.Floor(min.y * samples)); sy <= int(math.Ceil(max.y*samples)); sy++ {
		for sx := int(math.Floor(min.x * samples)); sx <= int(math.Ceil(max.x*samples)); sx++ {
			p := pt((float64(sx)+0.5)/samples, (float64(sy)+0.5)/samples)
			if inside(p) {
				c.paint(sx, sy, paint(p))
			}
		}
	}
}

// fillPolygon paints the polygon of the points in the tone the paint returns at each sample.
func (c *canvas) fillPolygon(points []point, paint func(p point) tone) {
	min, max := bounds(points)
	c.fill(min, max, func(p point) bool {
		return contains(points, p)
	}, paint)
}

// fillEllipse paints the ellipse of the center and radii in the tone.
func (c *canvas) fillEllipse(center point, rx, ry float64, t tone) {
	c.fill(center.add(-rx, -ry), center.add(rx, ry), func(p point) bool {
		return math.Pow((p.x-center.x)/rx, 2)+math.Pow((p.y-center.y)/ry, 2) <= 1
	}, constant(t))
}

// fillEllipseWithin paints the part of the ellipse of the center and radii within the polygon of
// the points in the tone.
func (c *canvas) fillEllipseWithin(points []point, center point, rx, ry float64, t tone) {
	c.fill(center.add(-rx, -ry), center.add(rx, ry), func(p point) bool {
		return math.Pow((p.x-center.x)/rx, 2)+math.Pow((p.y-center.y)/ry, 2) <= 1 && contains(points, p)
	}, constant(t))
}

// strokeEllipse paints the outline of the ellipse of the center and radii, as wide as the width.
func (c *canvas) strokeEllipse(center point, rx, ry, width float64, t tone) {
	c.fill(center.add(-rx-width, -ry-width), center.add(rx+width, ry+width), func(p point) bool {
		d := math.Hypot((p.x-center.x)/rx, (p.y-center.y)/ry)
		return math.Abs(d-1)*math.Min(rx, ry) <= width/2
	}, constant(t))
}

// strokeLine paints the line through the points, as wide as the width, its ends round.
func (c *canvas) strokeLine(points []point, width float64, t tone) {
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		min, max := bounds([]point{a, b})
		c.fill(min.add(-width, -width), max.add(width, width), func(p point) bool {
			return distance(p, a, b) <= width/2
		}, constant(t))
	}
}

// strokePolygon paints the outline of the polygon of the points, as wide as the width.
func (c *canvas) strokePolygon(points []point, width float64, t tone) {
	c.strokeLine(append(append([]point{}, points...), points[0]), width, t)
}

// image returns the canvas averaged from its samples into its pixels.
func (c *canvas) image() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, c.width, c.height))
	for y := range c.height {
		for x := range c.width {
			var sum tone
			for sy := range samples {
				for sx := range samples {
					s := c.samples[(y*samples+sy)*c.width*samples+x*samples+sx]
					sum = tone{sum.r + s.r, sum.g + s.g, sum.b + s.b, sum.a + s.a}
				}
			}
			if sum.a == 0 {
				continue
			}
			channel := func(v float64) uint8 {
				return uint8(math.Round(math.Min(v/sum.a, 1) * 255))
			}
			img.SetNRGBA(x, y, color.NRGBA{channel(sum.r), channel(sum.g), channel(sum.b), uint8(math.Round(sum.a / samples / samples * 255))})
		}
	}

	return img
}

// constant returns a paint of the tone everywhere.
func constant(t tone) func(point) tone {
	return func(point) tone {
		return t
	}
}

// bounds returns the corners of the box around the points.
func bounds(points []point) (point, point) {
	min, max := points[0], points[0]
	for _, p := range points[1:] {
		min = pt(math.Min(min.x, p.x), math.Min(min.y, p.y))
		max = pt(math.Max(max.x, p.x), math.Max(max.y, p.y))
	}

	return min, max
}

// area returns the area of the polygon of the points, by the shoelace formula.
func area(points []point) float64 {
	sum := 0.0
	for i, a := range points {
		b := points[(i+1)%len(points)]
		sum += a.x*b.y - b.x*a.y
	}

	return math.Abs(sum) / 2
}

// contains reports whether the point lies in the polygon of the points, by the even-odd rule.
func contains(points []point, p point) bool {
	in := false
	for i, j := 0, len(points)-1; i < len(points); j, i = i, i+1 {
		a, b := points[i], points[j]
		if (a.y > p.y) != (b.y > p.y) && p.x < (b.x-a.x)*(p.y-a.y)/(b.y-a.y)+a.x {
			in = !in
		}
	}

	return in
}

// distance returns the distance from the point to the segment between a and b.
func distance(p, a, b point) float64 {
	dx, dy := b.x-a.x, b.y-a.y
	t := 0.0
	if length := dx*dx + dy*dy; length > 0 {
		t = math.Max(0, math.Min(1, ((p.x-a.x)*dx+(p.y-a.y)*dy)/length))
	}

	return math.Hypot(p.x-a.x-t*dx, p.y-a.y-t*dy)
}

// noise returns a value in [0, 1) that is the same for the same coordinates and seed.
func noise(x, y, seed int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + uint32(seed)*2246822519
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16

	return float64(h) / float64(1<<32)
}

// smooth returns a value in [0, 1) varying smoothly across the point, between noise on a lattice
// of the scale.
func smooth(p point, scale float64, seed int) float64 {
	x, y := p.x/scale, p.y/scale
	gx, gy := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := ease(x-float64(gx)), ease(y-float64(gy))
	top := noise(gx, gy, seed) + (noise(gx+1, gy, seed)-noise(gx, gy, seed))*fx
	bottom := noise(gx, gy+1, seed) + (noise(gx+1, gy+1, seed)-noise(gx, gy+1, seed))*fx

	return top + (bottom-top)*fy
}

// ease returns the smoothstep of the fraction.
func ease(t float64) float64 {
	return t * t * (3 - 2*t)
}
