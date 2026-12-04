package main

import "math"

// trees is about how many conifers stand on a face of forest.
const trees = 6

var (
	grassLight  = rgb(146, 160, 112)
	grassDark   = rgb(124, 140, 94)
	floorLight  = rgb(118, 132, 88)
	floorDark   = rgb(96, 110, 74)
	needleLight = rgb(122, 140, 104)
	needle      = rgb(92, 110, 84)
	needleDark  = rgb(66, 82, 66)
	shadow      = rgb(52, 60, 70).alpha(0.45)
	stoneLight  = rgb(190, 190, 194)
	stone       = rgb(146, 146, 152)
	stoneDark   = rgb(104, 104, 114)
	gravel      = rgb(132, 132, 128)
)

// grass paints a face of lush plains: a soft green, lighter in patches, with a few specks and
// tufts in ink.
func (f face) grass(c *canvas, top []point) {
	f.ground(c, top, func(p point) tone {
		return grassDark.mix(grassLight, 0.25+0.75*smooth(p, 14, 1))
	})
	for i, spot := range f.spots(top, 14, 6, 2) {
		switch {
		case noise(i, 0, 3) < 0.35:
			c.fillEllipse(spot, 0.9, 0.6, ink.alpha(0.8))
			c.fillEllipse(spot.add(2.2, 0.4), 0.7, 0.5, ink.alpha(0.8))
		case noise(i, 0, 3) < 0.6:
			c.strokeLine([]point{spot.add(-1.5, 0.5), spot.add(-0.4, -1.4), spot.add(0.6, 0.4), spot.add(1.6, -1)}, 0.7, ink.alpha(0.7))
		}
	}
}

// forest paints a face of about as many conifers as trees, whatever its size, back to front on a
// dark floor, each with its shadow.
func (f face) forest(c *canvas, top []point) {
	f.ground(c, top, func(p point) tone {
		return floorDark.mix(floorLight, smooth(p, 10, 4))
	})
	spacing := math.Sqrt(area(top) / trees)
	for i, spot := range f.spots(top, spacing, 6, 5) {
		conifer(c, top, spot, 22+8*noise(i, 0, 6), 13+3*noise(i, 0, 7))
	}
}

// conifer paints a conifer standing on the point of the top face, as tall and as wide as given:
// three tiers of needles, lit from the left, outlined in ink, on a short trunk, with its shadow
// behind it on the face.
func conifer(c *canvas, top []point, foot point, height, width float64) {
	c.fillEllipseWithin(top, foot.add(width*0.35, 0), width*0.7, width*0.28, shadow)
	c.fillPolygon([]point{foot.add(-0.8, -height*0.2), foot.add(0.8, -height*0.2), foot.add(0.8, 0), foot.add(-0.8, 0)}, constant(ink))

	tip := foot.add(0, -height)
	half, canopy := width/2, height*0.88
	outline := []point{tip}
	for tier := 1.0; tier <= 3; tier++ {
		y := -height + canopy*tier/3
		outline = append(outline, foot.add(half*tier/3, y))
		if tier < 3 {
			outline = append(outline, foot.add(half*tier/3*0.55, y-0.4))
		}
	}
	for i := len(outline) - 1; i > 0; i-- {
		p := outline[i]
		outline = append(outline, pt(2*foot.x-p.x, p.y))
	}

	c.fillPolygon(outline, func(p point) tone {
		switch side := (p.x - foot.x) / half; {
		case side < -0.25:
			return needleLight
		case side > 0.3:
			return needleDark
		default:
			return needle
		}
	})
	c.strokePolygon(outline, 1.5, ink)
}

// mountains paints a face of low rocky mountains on gravel: a large ridge at the back and two
// smaller ones in front of it, left and right, each shrunk until its feet lie on the face.
func (f face) mountains(c *canvas, top []point) {
	f.ground(c, top, func(p point) tone {
		return gravel.scaled(0.92 + 0.12*smooth(p, 8, 8))
	})
	min, max := bounds(top)
	span, tall := max.x-min.x, max.y-min.y
	ranges := []struct {
		x, y, width float64
	}{
		{0.52, 0.45, 0.7},
		{0.3, 0.68, 0.5},
		{0.7, 0.76, 0.46},
	}
	for i, r := range ranges {
		foot := pt(min.x+span*r.x, min.y+tall*r.y)
		width := span * r.width
		for width > span/6 && (!contains(top, foot.add(-width/2, 0)) || !contains(top, foot.add(width/2, 0))) {
			width *= 0.9
		}
		ridge(c, foot, width, width*(0.62+0.18*noise(i, 0, 11)), i)
	}
}

// ridge paints a ridge whose foot is the point, as wide and as tall as given: its outline rising to
// a peak and a lower shoulder, its lit flank left of the peak and its shadowed flank right of it,
// a crack or two in ink.
func ridge(c *canvas, foot point, width, height float64, seed int) {
	left, right := foot.add(-width/2, 0), foot.add(width/2, 0)
	peak := foot.add((noise(seed, 1, 12)-0.5)*width*0.3, -height)
	shoulder := foot.add(width*(0.15+0.2*noise(seed, 2, 12)), -height*(0.55+0.15*noise(seed, 3, 12)))
	notch := peak.mix(shoulder, 0.5).add(0, height*0.12)
	outline := []point{left, left.mix(peak, 0.45).add(-width*0.04, -height*0.02), peak, notch, shoulder, shoulder.mix(right, 0.5).add(width*0.03, 0), right}

	c.fillPolygon(outline, func(p point) tone {
		across := (p.x - peak.x) - (p.y-peak.y)*0.35
		depthBelow := (p.y - peak.y) / height
		switch {
		case across < -width*0.08:
			return stoneLight.mix(stone, depthBelow*0.6)
		case across < width*0.12:
			return stone.mix(stoneDark, depthBelow*0.4)
		default:
			return stoneDark
		}
	})
	c.strokeLine([]point{peak, peak.add(width*0.05, height*0.35), peak.add(width*0.14, height*0.55)}, 1, ink.alpha(0.8))
	c.strokeLine([]point{shoulder, shoulder.add(-width*0.08, height*0.25)}, 0.9, ink.alpha(0.7))
	c.strokeLine(outline, 1.5, ink)
}

// mix returns the point the share of the way to the other.
func (p point) mix(other point, share float64) point {
	return pt(p.x+(other.x-p.x)*share, p.y+(other.y-p.y)*share)
}
