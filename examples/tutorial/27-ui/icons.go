package main

import (
	"image"
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

const (
	// iconSide is the side of an icon, in texels.
	iconSide = 32
	// iconSamples is how many samples across a texel its coverage is measured by.
	iconSamples = 4
)

// icons are the pictures of the buttons, white so a button tints them as its text.
type icons struct {
	play     ui.NineSlice
	settings ui.NineSlice
	quit     ui.NineSlice
	back     ui.NineSlice
}

// newIcons returns the icons drawn into textures of their own: a triangle to play, a gear for the
// settings, a power sign to quit and an arrow back.
func newIcons(textures *engine.Textures) icons {
	center := geom.Pt(16.0, 16)
	triangle := geom.Polygon[float64]{Points: []geom.Point[float64]{geom.Pt(10.0, 6), geom.Pt(27.0, 16), geom.Pt(10.0, 26)}}
	arrow := geom.Polygon[float64]{Points: []geom.Point[float64]{geom.Pt(4.0, 16), geom.Pt(15.0, 6), geom.Pt(15.0, 26)}}
	shaft := geom.BoxFromMinMax(geom.Pt(14.0, 13), geom.Pt(28.0, 19))
	bar := geom.BoxFromMinMax(geom.Pt(14.0, 3), geom.Pt(18.0, 16))

	gear := func(point geom.Point[float64]) bool {
		offset := point.Subtract(center)
		distance := offset.Length()
		tooth := math.Abs(math.Remainder(offset.Angle(), math.Pi/4)) < math.Pi/14

		return distance >= 4.5 && (distance < 10 || (tooth && distance < 14))
	}
	power := func(point geom.Point[float64]) bool {
		offset := point.Subtract(center)
		distance := offset.Length()
		gap := math.Abs(offset.Angle()+math.Pi/2) < math.Pi/5

		return bar.Contains(point) || (distance >= 8 && distance < 12 && !gap)
	}

	return icons{
		play:     iconOf(textures, triangle.Contains),
		settings: iconOf(textures, gear),
		quit:     iconOf(textures, power),
		back: iconOf(textures, func(point geom.Point[float64]) bool {
			return arrow.Contains(point) || shaft.Contains(point)
		}),
	}
}

// iconOf returns the white picture of the points inside, its edges antialiased by the share of the
// samples of each texel inside.
func iconOf(textures *engine.Textures, inside func(point geom.Point[float64]) bool) ui.NineSlice {
	picture := image.NewNRGBA(image.Rect(0, 0, iconSide, iconSide))

	for y := range iconSide {
		for x := range iconSide {
			count := 0
			for sample := range iconSamples * iconSamples {
				u := (float64(sample%iconSamples) + 0.5) / iconSamples
				v := (float64(sample/iconSamples) + 0.5) / iconSamples
				if inside(geom.Pt(float64(x)+u, float64(y)+v)) {
					count++
				}
			}

			coverage := float64(count) / (iconSamples * iconSamples)
			picture.SetNRGBA(x, y, draw.RGB(255, 255, 255).MultiplyAlpha(coverage).NRGBA())
		}
	}

	return ui.NineSlice{Sprite: textures.CreateFromImage(picture).Sprite()}
}
