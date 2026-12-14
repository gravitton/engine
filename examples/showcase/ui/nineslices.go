package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

// samples are the pictures the nine-slice page stretches: a box of rounded corners and a thick
// border, as a nine-slice and as the same sprite stretched whole.
type samples struct {
	nineSlice ui.NineSlice
	stretched ui.NineSlice
}

// newSamples returns the samples, drawn once into a texture of their own.
func newSamples(textures *engine.Textures) samples {
	nineSlice := ui.FlatBox(textures, ui.FlatBoxOptions{Fill: draw.RGB(70, 96, 180), Border: draw.RGB(236, 200, 90), Width: 3, Radius: 8})

	return samples{nineSlice: nineSlice, stretched: ui.NineSlice{Sprite: nineSlice.Sprite}}
}

// nineSlices returns the page of the nine-slice: one source stretched over two sizes, its corners
// kept as a nine-slice and distorted as a sprite stretched whole.
func (s *showcase) nineSlices(samples samples) ui.Widget {
	wide, tall := geom.Sz(240.0, 96), geom.Sz(90.0, 150)

	return &ui.Column{
		Children: []ui.Widget{
			s.caption("One source of 17 by 17 texels: a nine-slice keeps its corners, a stretched sprite does not."),
			&ui.Row{
				Children: []ui.Widget{
					s.card("source", &ui.Image{NineSlice: samples.stretched}),
					s.card("nine-slice", &ui.Image{NineSlice: samples.nineSlice, Size: wide}),
					s.card("stretched", &ui.Image{NineSlice: samples.stretched, Size: wide}),
					s.card("nine-slice", &ui.Image{NineSlice: samples.nineSlice, Size: tall}),
					s.card("stretched", &ui.Image{NineSlice: samples.stretched, Size: tall}),
				},
				Spacing: spacing,
				Align:   ui.AlignStart,
			},
		},
		Spacing: spacing,
		Align:   ui.AlignStart,
	}
}
