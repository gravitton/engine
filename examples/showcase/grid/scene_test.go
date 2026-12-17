package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/geometry/geomtest"
)

// tick is the duration of a tick of the engine.
const tick = time.Second / 60

func TestNewScene(t *testing.T) {
	g := start(t)

	g.Step(1)
	t.Run("draws a tile for every cell of the map", func(t *testing.T) {
		assert.Equal(t, len(g.tiles()), 15*9)
	})
	t.Run("starts on squares of the square sheet", func(t *testing.T) {
		for _, tile := range g.tiles() {
			assert.Equal(t, tile.Sprite.Texture, sheets[0])
			assert.Equal(t, tile.Transform.B, 0)
			assert.Equal(t, tile.Transform.D, 0)
		}
	})
	t.Run("sets the scout out for the goal", func(t *testing.T) {
		assert.NotEmpty(t, g.CommandsOfOrder(orderPath))
	})
	t.Run("draws the legend below the map, naming every call", func(t *testing.T) {
		assert.Equal(t, slices.Collect(g.scene.font.Texts(g.Annotations(), g.Commands())), []string{legend})
		for _, center := range g.centers() {
			assert.Less(t, center.Y, float32(config.WindowSize().Height-60))
		}
	})
}

func TestScene_Tick(t *testing.T) {
	t.Run("switches to diamonds with 2", func(t *testing.T) {
		g := start(t)
		g.Press(input.KeyDigit2)

		assert.Equal(t, g.tiles()[0].Sprite.Texture, sheets[1])
	})
	t.Run("switches to flat-top hexagons with 3", func(t *testing.T) {
		g := start(t)
		g.Press(input.KeyDigit3)

		assert.Equal(t, g.tiles()[0].Sprite.Texture, sheets[2])
	})
	t.Run("switches to pointy-top hexagons with 4", func(t *testing.T) {
		g := start(t)
		g.Press(input.KeyDigit4)

		assert.Equal(t, g.tiles()[0].Sprite.Texture, sheets[3])
	})
	t.Run("switches back to squares with 1", func(t *testing.T) {
		g := start(t)
		g.Press(input.KeyDigit3)
		g.Press(input.KeyDigit1)

		assert.Equal(t, g.tiles()[0].Sprite.Texture, sheets[0])
	})
	for _, key := range []input.Key{input.KeyDigit1, input.KeyDigit2, input.KeyDigit3, input.KeyDigit4} {
		t.Run(fmt.Sprintf("fits the map inside the margin of every screen with %v", key), func(t *testing.T) {
			for _, screen := range []geom.Size[int]{config.Size, geom.Sz(640, 360), geom.Sz(400, 800)} {
				g := start(t)
				g.Input.Screen = screen
				g.Press(key)

				for _, center := range g.centers() {
					assert.Greater(t, center.X, margin, screen.String()+": ")
					assert.Less(t, center.X, float32(screen.Width-margin), screen.String()+": ")
					assert.Greater(t, center.Y, margin, screen.String()+": ")
					assert.Less(t, center.Y, float32(screen.Height-margin), screen.String()+": ")
				}
			}
		})
	}
	t.Run("frames the map at the zoom of one on a screen with no room inside the margin", func(t *testing.T) {
		g := start(t)
		g.Input.Screen = geom.Sz(2*margin, 300)

		g.Step(1)
		geomtest.AssertNumber(t, g.spacing(), cellWidth)
	})
	t.Run("frames the map on the screen it enters on", func(t *testing.T) {
		g := start(t)
		g.Input.Screen = geom.Sz(400, 800)
		g.Step(1)
		framed := g.center(0, 0)

		g.Press(input.KeyDigit1)
		assert.Equal(t, g.center(0, 0), framed)
	})
	t.Run("keeps the camera on a screen that changes", func(t *testing.T) {
		g := start(t)
		g.Step(1)
		spacing := g.spacing()
		g.Input.Screen = geom.Sz(400, 800)

		g.Step(1)
		geomtest.AssertNumber(t, g.spacing(), spacing)
	})
	t.Run("zooms about the cursor with the wheel", func(t *testing.T) {
		g := start(t)
		g.Step(1)
		spacing := g.spacing()
		cursor := g.center(3, 3)
		g.Input.Cursor = cursor.Float()
		g.Input.Wheel = geom.Vec(0.0, 1.0)
		g.Step(1)
		g.Input.Wheel = geom.Vector[float64]{}

		g.Step(1)
		geomtest.AssertNumber(t, g.spacing(), spacing*zoomStep)
		geomtest.AssertPoint(t, g.center(3, 3), cursor)
	})
	t.Run("zooms in no further than maxZoom and out no further than minZoom", func(t *testing.T) {
		for _, scroll := range []float64{100, -100} {
			g := start(t)
			g.Step(1)
			spacing := g.spacing()
			g.Input.Wheel = geom.Vec(0.0, scroll)
			g.Step(1)
			g.Input.Wheel = geom.Vector[float64]{}

			g.Step(1)
			if scroll > 0 {
				geomtest.AssertNumber(t, g.spacing(), spacing*maxZoom)
			} else {
				geomtest.AssertNumber(t, g.spacing(), spacing*minZoom)
			}
		}
	})
	t.Run("pans with the right mouse button dragged", func(t *testing.T) {
		g := start(t)
		g.Input.Cursor = geom.Pt(300.0, 200.0)
		g.Step(1)
		before := g.center(0, 0)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonRight)
		g.Step(1)
		g.Input.Cursor = geom.Pt(340.0, 225.0)
		g.Step(1)
		g.Input.MouseButtons = input.Set[input.MouseButton]{}

		g.Step(1)
		geomtest.AssertPoint(t, g.center(0, 0), before.Add(geom.Vec[float32](40, 25)))
	})
	t.Run("frames the map again with the key of the layout shown", func(t *testing.T) {
		g := start(t)
		g.Step(1)
		framed := g.center(0, 0)
		g.Input.Wheel = geom.Vec(0.0, 2.0)
		g.Step(1)
		g.Input.Wheel = geom.Vector[float64]{}

		g.Press(input.KeyDigit1)
		assert.Equal(t, g.center(0, 0), framed)
	})
	t.Run("sets the goal on the cell clicked through a zoomed and panned camera", func(t *testing.T) {
		g := start(t)
		g.Step(1)
		g.Input.Cursor = geom.Pt(500.0, 300.0)
		g.Input.Wheel = geom.Vec(0.0, 1.0)
		g.Step(1)
		g.Input.Wheel = geom.Vector[float64]{}
		g.Input.MouseButtons = input.SetOf(input.MouseButtonRight)
		g.Step(1)
		g.Input.Cursor = geom.Pt(470.0, 320.0)
		g.Step(1)
		g.Input.MouseButtons = input.Set[input.MouseButton]{}
		g.Step(1)
		target := g.center(0, 8)

		g.Click(input.MouseButtonLeft, target.Float())
		geomtest.AssertPoint(t, enginetest.Center(g.goal()), target)
	})
	t.Run("steps only across the sides of a square to start with", func(t *testing.T) {
		g := start(t)

		g.Step(1)
		assert.False(t, g.hasDiagonalStep())
	})
	t.Run("steps across the corners of a square too with M", func(t *testing.T) {
		g := start(t)

		g.Press(input.KeyM)
		assert.True(t, g.hasDiagonalStep())
	})
	t.Run("steps only across the sides of a square again with M pressed twice", func(t *testing.T) {
		g := start(t)
		g.Press(input.KeyM)

		g.Press(input.KeyM)
		assert.False(t, g.hasDiagonalStep())
	})
	t.Run("walks the same path on hexagons with M", func(t *testing.T) {
		g := start(t)
		g.Press(input.KeyDigit3)
		g.Press(input.KeyM)
		unchanged := start(t)
		unchanged.Press(input.KeyDigit3)

		unchanged.Step(2)
		assert.Equal(t, g.CommandsOfOrder(orderPath), unchanged.CommandsOfOrder(orderPath))
	})
	t.Run("walks the scout to the goal", func(t *testing.T) {
		g := start(t)

		g.Step(40 * stepTicks)
		assert.Equal(t, enginetest.Center(g.scout()), enginetest.Center(g.goal()))
		assert.Empty(t, g.CommandsOfOrder(orderPath))
	})
	t.Run("steps the scout to the next cell in stepTicks ticks", func(t *testing.T) {
		g := start(t)
		g.Step(1)
		first := enginetest.Center(g.scout())

		g.Step(stepTicks)
		next := enginetest.Center(g.scout())
		assert.NotEqual(t, next, first)
		assert.True(t, g.isCenter(next))
	})
	t.Run("sets the goal on the cell clicked", func(t *testing.T) {
		g := start(t)
		g.Step(1)
		target := g.center(0, 8)

		g.Click(input.MouseButtonLeft, target.Float())
		assert.Equal(t, enginetest.Center(g.goal()), target)
	})
	t.Run("sets the goal on the cell the button went down on, though the cursor left it in the frame of the press", func(t *testing.T) {
		g := start(t)
		g.Step(1)
		target, left := g.center(0, 8), g.center(1, 8)
		g.Input.Cursor = target.Float()
		g.Step(1)

		g.Input.Cursor = left.Float()
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Step(1)
		assert.Equal(t, enginetest.Center(g.goal()), target)
	})
	t.Run("walks the scout to the goal clicked part way through a step", func(t *testing.T) {
		g := start(t)
		g.Step(stepTicks / 2)
		target := g.center(0, 8)
		g.Click(input.MouseButtonLeft, target.Float())

		g.Step(40 * stepTicks)
		assert.Equal(t, enginetest.Center(g.scout()), target)
	})
	t.Run("ignores a click on a wall", func(t *testing.T) {
		g := start(t)
		g.Step(1)
		goal := enginetest.Center(g.goal())

		g.Click(input.MouseButtonLeft, g.center(2, 1).Float())
		assert.Equal(t, enginetest.Center(g.goal()), goal)
	})
	t.Run("ignores a click outside the map", func(t *testing.T) {
		g := start(t)
		g.Step(1)
		goal := enginetest.Center(g.goal())

		g.Click(input.MouseButtonLeft, geom.Pt(1.0, 1.0))
		assert.Equal(t, enginetest.Center(g.goal()), goal)
	})
}

func TestScene_Draw(t *testing.T) {
	t.Run("darkens the cells the scout does not see", func(t *testing.T) {
		g := start(t)

		g.Step(1)
		assert.Equal(t, g.tile(4, 4).Style.Tint, draw.Color{})
		assert.NotEqual(t, g.tile(14, 8).Style.Tint, draw.Color{})
	})
	t.Run("lights what the scout sees as it walks", func(t *testing.T) {
		g := start(t)

		g.Step(40 * stepTicks)
		assert.Equal(t, g.tile(14, 2).Style.Tint, draw.Color{})
	})
	t.Run("draws every cell from the tile of its terrain", func(t *testing.T) {
		g := start(t)

		g.Step(1)
		width := tileSheet(sheets[0]).Cell.Width
		counts := map[terrain]int{}
		for _, tile := range g.tiles() {
			counts[terrain(tile.Sprite.Region.Min.X/width)]++
		}
		assert.Equal(t, counts[rough], strings.Count(strings.Join(heroMap, ""), "~"))
		assert.Equal(t, counts[wall], strings.Count(strings.Join(heroMap, ""), "#"))
	})
	t.Run("draws the tiles back to front, on every layout", func(t *testing.T) {
		g := start(t)
		g.Step(1)

		for _, key := range layoutKeys {
			g.Press(key)
			drawn := g.tiles()
			for i := 1; i < len(drawn); i++ {
				assert.GreaterOrEqual(t, bottom(drawn[i]), bottom(drawn[i-1])-1e-3, key.String()+": ")
			}
		}
	})
	t.Run("draws the path from the scout to the goal", func(t *testing.T) {
		g := start(t)

		g.Step(1)
		path := g.CommandsOfOrder(orderPath)
		assert.Length(t, path, 1)
		assert.Equal(t, g.Shape(path[0]).Stroke, draw.Stroke{Width: pathWidth, Join: draw.JoinRound})
		points := g.screenPoints(path[0])
		geomtest.AssertPoint(t, points[0], enginetest.Center(g.scout()))
		geomtest.AssertPoint(t, points[len(points)-1], enginetest.Center(g.goal()))
	})
	reference := playFor(t, tick, 3*stepTicks)
	for _, frame := range []time.Duration{tick / 2, 2 * tick, 3 * tick} {
		t.Run(fmt.Sprintf("draws the same at frames of %v", frame), func(t *testing.T) {
			assert.Equal(t, playFor(t, frame, int(3*stepTicks*tick/frame)), reference)
		})
	}
}

// playFor runs the map for the given number of frames of the given duration, and returns the
// sprites of the last.
func playFor(t *testing.T, frame time.Duration, frames int) []draw.Command {
	t.Helper()
	g := start(t)
	g.Input.Elapsed = frame

	g.Step(frames)

	return g.Commands()
}

// game is the map run by a headless driver on the screen of the example, and its scene.
type game struct {
	*enginetest.Game
	scene *scene
}

// tiles returns the tiles of the last frame, row by row.
func (g *game) tiles() []draw.Command {
	return g.CommandsOfOrder(orderTile)
}

// tile returns the tile of the cell at the column and row in the last frame, drawn on squares with
// the whole map in view, row by row.
func (g *game) tile(x, y int) draw.Command {
	return g.tiles()[y*15+x]
}

// center returns the center on the screen of the cell at the column and row, through the camera.
func (g *game) center(x, y int) geom.Point[float32] {
	return g.screenAt(g.scene.grid().Cell(geom.Pt(x, y)).Center())
}

// centers returns the centers on the screen of every cell of the grid shown, through the camera.
func (g *game) centers() []geom.Point[float32] {
	var centers []geom.Point[float32]
	for cell := range g.scene.grid().All() {
		centers = append(centers, g.screenAt(cell.Center()))
	}

	return centers
}

// screenAt returns the point of the screen at the point of the world, through the camera.
func (g *game) screenAt(point geom.Point[float64]) geom.Point[float32] {
	return g.scene.view.camera.Current().ScreenAt(g.Input.Screen, point).Cast[float32]()
}

// scout returns the scout of the last frame.
func (g *game) scout() draw.Command {
	return g.CommandsOfOrder(orderScout)[0]
}

// goal returns the goal of the last frame.
func (g *game) goal() draw.Command {
	return g.CommandsOfOrder(orderGoal)[0]
}

// isCenter reports whether the point is the center of a cell of the grid shown, on the screen.
func (g *game) isCenter(point geom.Point[float32]) bool {
	for _, center := range g.centers() {
		if center.DistanceTo(point) < 1e-2 {
			return true
		}
	}

	return false
}

// hasDiagonalStep reports whether a step of the path of the last frame crosses the corner of a
// square rather than its side, on an unturned camera.
func (g *game) hasDiagonalStep() bool {
	points := g.screenPoints(g.CommandsOfOrder(orderPath)[0])
	for i := 1; i < len(points); i++ {
		step := points[i].Subtract(points[i-1])
		if math.Abs(float64(step.X)) > 1e-2 && math.Abs(float64(step.Y)) > 1e-2 {
			return true
		}
	}

	return false
}

// spacing returns the distance on the screen between the centers of the first two cells of the top
// row.
func (g *game) spacing() float32 {
	return float32(g.center(0, 0).DistanceTo(g.center(1, 0)))
}

// screenPoints returns the points of the line of the path the command draws, on the screen.
func (g *game) screenPoints(command draw.Command) []geom.Point[float32] {
	var points []geom.Point[float32]
	shape := g.Shape(command)
	for contour := range shape.Path.Contours() {
		for _, point := range contour.AppendPolyline(nil, 0) {
			points = append(points, point.Transform(command.Transform).Cast[float32]())
		}
	}

	return points
}

// bottom returns how low on the screen the bottom of the sprite the command draws lies.
func bottom(command draw.Command) float32 {
	return enginetest.Center(command).Y + command.Transform.E*float32(command.Sprite.Region.Height())/2
}

// start returns the game of a map of the sheets, its frames a tick long.
func start(t *testing.T) *game {
	t.Helper()

	g := &game{}
	g.Game = enginetest.Start(t, config, func(services engine.Services) (engine.Scene, error) {
		g.scene = newScene(text.BasicFont(services.Textures), sheets, marker)
		return g.scene, nil
	})

	return g
}

// The sheets of the example: a row of three tiles for each layout, each a block of a face of a cell
// with room above it and its side below, and the marker.
var (
	sheets = [4]draw.Texture{
		{ID: 1, Size: geom.Sz(192, tileHead+64+tileDepth)},
		{ID: 2, Size: geom.Sz(192, tileHead+32+tileDepth)},
		{ID: 3, Size: geom.Sz(192, tileHead+55+tileDepth)},
		{ID: 4, Size: geom.Sz(192, tileHead+74+tileDepth)},
	}
	marker = draw.Texture{ID: 5, Size: geom.Sz(64, 64)}
)
