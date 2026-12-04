package main

import (
	"image"
	"image/draw"
	"math"
	"slices"
)

// face is the top face of the tiles of a sheet, the size of a cell of its layout: the file it is
// drawn into, its size in pixels, and its corners, clockwise from the top left.
type face struct {
	name    string
	width   int
	height  int
	corners []point
}

// faces returns the faces of the four layouts: a square, a diamond, and flat-top and pointy-top
// hexagons.
func faces() []face {
	const w = 64.0
	return []face{
		{name: "square.png", width: 64, height: 64, corners: []point{pt(0, 0), pt(w, 0), pt(w, 64), pt(0, 64)}},
		{name: "diamond.png", width: 64, height: 32, corners: []point{pt(w/2, 0), pt(w, 16), pt(w/2, 32), pt(0, 16)}},
		{name: "hexagon-flat.png", width: 64, height: 55, corners: []point{pt(w/4, 0), pt(3*w/4, 0), pt(w, 27.5), pt(3*w/4, 55), pt(w/4, 55), pt(0, 27.5)}},
		{name: "hexagon-pointy.png", width: 64, height: 74, corners: []point{pt(w/2, 0), pt(w, 18.5), pt(w, 55.5), pt(w/2, 74), pt(0, 55.5), pt(0, 18.5)}},
	}
}

// sheet draws the row of tiles of the face: grass, forest and mountains.
func (f face) sheet() *image.NRGBA {
	width, height := f.width, head+f.height+depth
	img := image.NewNRGBA(image.Rect(0, 0, 3*width, height))
	for i, terrain := range []func(c *canvas, top []point){f.grass, f.forest, f.mountains} {
		c := newCanvas(width, height)
		top := f.top()
		f.side(c, top)
		terrain(c, top)
		draw.Draw(img, image.Rect(i*width, 0, (i+1)*width, height), c.image(), image.Point{}, draw.Src)
	}

	return img
}

// top returns the corners of the face where it lies in a tile, below the room for what stands on
// it.
func (f face) top() []point {
	top := make([]point, len(f.corners))
	for i, corner := range f.corners {
		top[i] = corner.add(0, head)
	}

	return top
}

// side paints the side of the block under the top face: every edge facing down drawn down by
// depth, the edges facing the viewer lighter than those slanting away, outlined in ink.
func (f face) side(c *canvas, top []point) {
	front, slant := gray(84), gray(64)
	var edges [][2]point
	for i, a := range top {
		b := top[(i+1)%len(top)]
		if b.x >= a.x {
			continue
		}
		edges = append(edges, [2]point{a, b})
		shade := slant
		if math.Abs(a.y-b.y) < 0.5 {
			shade = front
		}
		c.fillPolygon([]point{a, b, b.add(0, depth), a.add(0, depth)}, func(p point) tone {
			return shade.scaled(1 - 0.15*(p.y-math.Max(a.y, b.y))/depth)
		})
	}
	for _, e := range edges {
		c.strokeLine([]point{e[0].add(0, depth), e[1].add(0, depth)}, 2.4, ink)
		c.strokeLine([]point{e[0], e[0].add(0, depth)}, 1.6, ink)
		c.strokeLine([]point{e[1], e[1].add(0, depth)}, 1.6, ink)
	}
}

// ground paints the top face in the tones the paint returns, outlined in ink.
func (f face) ground(c *canvas, top []point, paint func(p point) tone) {
	c.fillPolygon(top, paint)
	c.strokePolygon(top, 2.4, ink)
}

// spots returns points of the face on a jittered lattice of the spacing, each at least the margin
// inside it, back to front.
func (f face) spots(top []point, spacing, margin float64, seed int) []point {
	var spots []point
	min, max := bounds(top)
	for row := 0; min.y+float64(row)*spacing*0.8 < max.y; row++ {
		for col := 0; min.x+float64(col)*spacing < max.x; col++ {
			p := pt(min.x+(float64(col)+0.5*float64(row%2)+0.3+0.4*noise(col, row, seed))*spacing,
				min.y+(float64(row)+0.4+0.4*noise(col, row, seed+1))*spacing*0.8)
			if inset(top, p, margin) {
				spots = append(spots, p)
			}
		}
	}
	slices.SortFunc(spots, func(a, b point) int {
		return int(math.Copysign(1, a.y-b.y))
	})

	return spots
}

// inset reports whether the point and the points around it at the margin lie in the polygon.
func inset(points []point, p point, margin float64) bool {
	for _, d := range []point{{0, 0}, {-margin, 0}, {margin, 0}, {0, -margin * 0.6}, {0, margin * 0.6}} {
		if !contains(points, p.add(d.x, d.y)) {
			return false
		}
	}

	return true
}
