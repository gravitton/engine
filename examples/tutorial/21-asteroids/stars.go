package main

import (
	"math"
	"math/rand/v2"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

const (
	starSeed = 7
	starTile = 512
	starSize = 2
)

// starLayers are the layers of the starfield, the deepest first: how far each moves with the
// camera, a share of the world's movement, how many stars a tile of it holds and their tint.
var starLayers = [...]struct {
	depth float64
	count int
	tint  draw.Color
}{
	{0.15, 40, draw.RGB(54, 58, 78)},
	{0.35, 24, draw.RGB(92, 98, 124)},
	{0.6, 12, draw.RGB(150, 156, 184)},
}

// starfield is the background the ship is seen moving against: layers of stars behind the world,
// each moving less with the camera the deeper it is. A layer is one tile of stars repeated
// without end, so it needs no wrapping, and it follows the camera's center, which runs on past
// the edges of the world, so it never jumps. It is drawn, never ticked: its stars come from a seed
// of their own, not the random source of the simulation.
type starfield struct {
	layers [len(starLayers)][]geom.Point[float64]
	view   engine.View
}

// newStarfield returns the starfield of its own seed.
func newStarfield() starfield {
	rand := rand.New(rand.NewPCG(starSeed, starSeed))

	var s starfield
	for i, layer := range starLayers {
		s.layers[i] = make([]geom.Point[float64], layer.count)
		for j := range s.layers[i] {
			s.layers[i][j] = geom.Pt(rand.Float64()*starTile, rand.Float64()*starTile)
		}
	}

	return s
}

// draw draws the stars of every layer the camera shows, each layer through a camera of its own:
// moved by its depth of the camera's center, zoomed by its depth of the camera's zoom and turned
// alike. A star is a solid sprite of the same size on the screen at any zoom, so a frame of them
// is one draw.
func (s *starfield) draw(screen *engine.Screen, camera draw.Camera) {
	for i, layer := range starLayers {
		deep := draw.Camera{
			Center: geom.Pt(camera.Center.X*layer.depth, camera.Center.Y*layer.depth),
			Zoom:   1 + (camera.Zoom-1)*layer.depth,
			Angle:  camera.Angle,
		}
		s.view.Look(screen, deep)
		sight := deep.WorldView(screen.Size()).Bounds()
		size, style := starSize/deep.Zoom, draw.Style{Order: orderStar, Tint: layer.tint}

		for x := math.Floor(sight.Min.X / starTile); x*starTile <= sight.Max.X; x++ {
			for y := math.Floor(sight.Min.Y / starTile); y*starTile <= sight.Max.Y; y++ {
				for _, star := range s.layers[i] {
					s.view.Draw(draw.UnitSprite(), geom.TRSMatrix(star.X+x*starTile, star.Y+y*starTile, 0, size, size), style)
				}
			}
		}
	}
}
