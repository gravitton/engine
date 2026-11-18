package main

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestNewMap(t *testing.T) {
	g := start(t)

	g.Step(1)
	t.Run("draws a tile for every cell of the map", func(t *testing.T) {
		assert.Equal(t, len(g.tiles()), 15*9)
	})
	t.Run("starts on squares of the square sheet", func(t *testing.T) {
		for _, tile := range g.tiles() {
			assert.Equal(t, tile.Sprite.Texture, square)
			assert.Equal(t, tile.Transform.B, 0)
			assert.Equal(t, tile.Transform.D, 0)
		}
	})
	t.Run("sets the scout out for the goal", func(t *testing.T) {
		assert.NotEmpty(t, g.CommandsOfOrder(orderPath))
	})
}

func TestTilemap_Tick(t *testing.T) {
	t.Run("switches to diamonds with 2", func(t *testing.T) {
		g := start(t)
		g.Press(input.KeyDigit2)

		tile := g.tiles()[0]
		assert.Equal(t, tile.Sprite.Texture, square)
		assert.NotEqual(t, tile.Transform.B, 0)
		assert.NotEqual(t, tile.Transform.D, 0)
	})
	t.Run("switches to flat-top hexagons with 3", func(t *testing.T) {
		g := start(t)
		g.Press(input.KeyDigit3)

		tile := g.tiles()[0]
		assert.Equal(t, tile.Sprite.Texture, hexagon)
		assert.Equal(t, tile.Transform.B, 0)
	})
	t.Run("switches to pointy-top hexagons with 4", func(t *testing.T) {
		g := start(t)
		g.Press(input.KeyDigit4)

		tile := g.tiles()[0]
		assert.Equal(t, tile.Sprite.Texture, hexagon)
		assert.EqualDelta(t, tile.Transform.A, 0, 1e-6)
		assert.NotEqual(t, tile.Transform.B, 0)
	})
	t.Run("switches back to squares with 1", func(t *testing.T) {
		g := start(t)
		g.Press(input.KeyDigit3)
		g.Press(input.KeyDigit1)

		tile := g.tiles()[0]
		assert.Equal(t, tile.Sprite.Texture, square)
		assert.Equal(t, tile.Transform.B, 0)
	})
	for _, key := range []input.Key{input.KeyDigit1, input.KeyDigit2, input.KeyDigit3, input.KeyDigit4} {
		t.Run(fmt.Sprintf("fits the map inside the margin of every screen with %v", key), func(t *testing.T) {
			for _, screen := range []geom.Size[int]{config.Size, geom.Sz(640, 360), geom.Sz(400, 800)} {
				g := start(t)
				g.Input.Screen = screen
				g.Press(key)

				for _, tile := range g.tiles() {
					center := enginetest.Center(tile)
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
		assertNear(t, g.spacing(), cellWidth)
	})
	t.Run("frames the map before the first tick", func(t *testing.T) {
		g := start(t)
		g.Input.Elapsed = 0
		g.Step(1)
		framed := enginetest.Center(g.tile(0, 0))
		g.Input.Elapsed = tick

		g.Step(1)
		assert.Equal(t, enginetest.Center(g.tile(0, 0)), framed)
	})
	t.Run("keeps the camera on a screen that changes", func(t *testing.T) {
		g := start(t)
		g.Step(1)
		spacing := g.spacing()
		g.Input.Screen = geom.Sz(400, 800)

		g.Step(1)
		assertNear(t, g.spacing(), spacing)
	})
	t.Run("zooms about the cursor with the wheel", func(t *testing.T) {
		g := start(t)
		g.Step(1)
		spacing := g.spacing()
		cursor := enginetest.Center(g.tile(3, 3))
		g.Input.Cursor = cursor.Float()
		g.Input.Wheel = geom.Vec(0.0, 1.0)
		g.Step(1)
		g.Input.Wheel = geom.Vector[float64]{}

		g.Step(1)
		assertNear(t, g.spacing(), spacing*zoomStep)
		assert.Less(t, enginetest.Center(g.tile(3, 3)).DistanceTo(cursor), 1e-2)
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
				assertNear(t, g.spacing(), spacing*maxZoom)
			} else {
				assertNear(t, g.spacing(), spacing*minZoom)
			}
		}
	})
	t.Run("pans with the right mouse button dragged", func(t *testing.T) {
		g := start(t)
		g.Input.Cursor = geom.Pt(300.0, 200.0)
		g.Step(1)
		before := enginetest.Center(g.tile(0, 0))
		g.Input.MouseButtons = input.SetOf(input.MouseButtonRight)
		g.Step(1)
		g.Input.Cursor = geom.Pt(340.0, 225.0)
		g.Step(1)
		g.Input.MouseButtons = input.Set[input.MouseButton]{}

		g.Step(1)
		assert.Less(t, enginetest.Center(g.tile(0, 0)).DistanceTo(before.Add(geom.Vec[float32](40, 25))), 1e-2)
	})
	t.Run("turns a quarter turn in turnTicks with Q or E held", func(t *testing.T) {
		for key, way := range map[input.Key]float32{input.KeyQ: -1, input.KeyE: 1} {
			g := start(t)
			g.Step(1)
			across := g.across()
			g.Input.Keys = input.SetOf(key)
			g.Step(turnTicks)
			g.Input.Keys = input.Set[input.Key]{}

			g.Step(1)
			turned := g.across()
			assert.EqualDelta(t, turned.X, 0, 1e-2, key.String()+": ")
			assertNear(t, float64(turned.Y*way), -float64(across.X))
		}
	})
	t.Run("turns not at all with Q and E held", func(t *testing.T) {
		g := start(t)
		g.Step(1)
		across := g.across()
		g.Input.Keys = input.SetOf(input.KeyQ, input.KeyE)

		g.Step(10)
		assert.Equal(t, g.across(), across)
	})
	t.Run("frames the map again with the key of the layout shown", func(t *testing.T) {
		g := start(t)
		g.Step(1)
		framed := enginetest.Center(g.tile(0, 0))
		g.Input.Wheel = geom.Vec(0.0, 2.0)
		g.Step(1)
		g.Input.Wheel = geom.Vector[float64]{}

		g.Press(input.KeyDigit1)
		assert.Equal(t, enginetest.Center(g.tile(0, 0)), framed)
	})
	t.Run("sets the goal on the cell clicked through a turned, zoomed and panned camera", func(t *testing.T) {
		g := start(t)
		g.Input.Keys = input.SetOf(input.KeyE)
		g.Step(20)
		g.Input.Keys = input.Set[input.Key]{}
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
		target := enginetest.Center(g.tile(0, 8))

		g.Click(input.MouseButtonLeft, target.Float())
		assert.Less(t, enginetest.Center(g.goal()).DistanceTo(target), 1e-2)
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
		target := enginetest.Center(g.tile(0, 8))

		g.Click(input.MouseButtonLeft, target.Float())
		assert.Equal(t, enginetest.Center(g.goal()), target)
	})
	t.Run("walks the scout to the goal clicked part way through a step", func(t *testing.T) {
		g := start(t)
		g.Step(stepTicks / 2)
		target := enginetest.Center(g.tile(0, 8))
		g.Click(input.MouseButtonLeft, target.Float())

		g.Step(40 * stepTicks)
		assert.Equal(t, enginetest.Center(g.scout()), target)
	})
	t.Run("ignores a click on a wall", func(t *testing.T) {
		g := start(t)
		g.Step(1)
		goal := enginetest.Center(g.goal())

		g.Click(input.MouseButtonLeft, enginetest.Center(g.tile(2, 1)).Float())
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

func TestTilemap_Draw(t *testing.T) {
	t.Run("darkens the cells the scout does not see", func(t *testing.T) {
		g := start(t)

		g.Step(1)
		assert.Equal(t, g.tile(4, 4).Style.Tint, draw.Tint{})
		assert.NotEqual(t, g.tile(14, 8).Style.Tint, draw.Tint{})
	})
	t.Run("lights what the scout sees as it walks", func(t *testing.T) {
		g := start(t)

		g.Step(40 * stepTicks)
		assert.Equal(t, g.tile(14, 2).Style.Tint, draw.Tint{})
	})
	t.Run("draws the path from the scout to the goal", func(t *testing.T) {
		g := start(t)

		g.Step(1)
		path := g.CommandsOfOrder(orderPath)
		from, _ := ends(path[0])
		_, to := ends(path[len(path)-1])
		assert.Less(t, from.DistanceTo(enginetest.Center(g.scout())), 1e-3)
		assert.Less(t, to.DistanceTo(enginetest.Center(g.goal())), 1e-3)
	})
	reference := playFor(t, tick, 3*stepTicks)
	for _, frame := range []time.Duration{tick / 2, 2 * tick, 3 * tick} {
		t.Run(fmt.Sprintf("draws the same at frames of %v", frame), func(t *testing.T) {
			assert.Equal(t, playFor(t, frame, int(3*stepTicks*tick/frame)), reference)
		})
	}
}

// playFor runs the map for the given number of frames of the given duration, E held throughout, and
// returns the sprites of the last.
func playFor(t *testing.T, frame time.Duration, frames int) []draw.Command {
	t.Helper()
	g := start(t)
	g.Input.Elapsed = frame
	g.Input.Keys = input.SetOf(input.KeyE)

	g.Step(frames)

	return g.Commands()
}

// tick is the duration of a tick of the engine.
const tick = time.Second / 60

// game is the map run by a headless driver on the screen of the example.
type game struct {
	*enginetest.Game
}

// start returns the game of a map of the sheets, its frames a tick long.
func start(t *testing.T) *game {
	t.Helper()

	return &game{enginetest.Start(t, config, func(engine.Services) (engine.Scene, error) {
		return newTilemap(square, hexagon), nil
	})}
}

// tiles returns the tiles of the last frame, row by row.
func (g *game) tiles() []draw.Command {
	return g.CommandsOfOrder(orderTile)
}

// tile returns the tile of the cell at the column and row in the last frame.
func (g *game) tile(x, y int) draw.Command {
	return g.tiles()[y*15+x]
}

// scout returns the scout of the last frame.
func (g *game) scout() draw.Command {
	return g.CommandsOfOrder(orderScout)[0]
}

// goal returns the goal of the last frame.
func (g *game) goal() draw.Command {
	return g.CommandsOfOrder(orderGoal)[0]
}

// isCenter reports whether the point is the center of a tile of the last frame.
func (g *game) isCenter(point geom.Point[float32]) bool {
	for _, tile := range g.tiles() {
		if enginetest.Center(tile) == point {
			return true
		}
	}

	return false
}

// hasDiagonalStep reports whether a line of the path of the last frame crosses the corner of a
// square rather than its side, on an unturned camera.
func (g *game) hasDiagonalStep() bool {
	for _, line := range g.CommandsOfOrder(orderPath) {
		from, to := ends(line)
		step := to.Subtract(from)
		if math.Abs(float64(step.X)) > 1e-2 && math.Abs(float64(step.Y)) > 1e-2 {
			return true
		}
	}

	return false
}

// spacing returns the distance on the screen between the centers of the first two cells of the top
// row in the last frame.
func (g *game) spacing() float64 {
	return float64(enginetest.Center(g.tile(0, 0)).DistanceTo(enginetest.Center(g.tile(1, 0))))
}

// across returns the vector on the screen from the center of the first cell of the top row to the
// second in the last frame.
func (g *game) across() geom.Vector[float32] {
	return enginetest.Center(g.tile(1, 0)).Subtract(enginetest.Center(g.tile(0, 0)))
}

// assertNear asserts that actual is expected to a thousandth of it.
func assertNear(t *testing.T, actual, expected float64) {
	t.Helper()
	assert.EqualDelta(t, actual, expected, math.Abs(expected)/1000)
}

// ends returns the ends of the line of the path the command draws.
func ends(command draw.Command) (from, to geom.Point[float32]) {
	half := geom.Vec(command.Transform.A, command.Transform.D).Divide(2)

	return enginetest.Center(command).Add(half.Negate()), enginetest.Center(command).Add(half)
}

// The sheets of the example: four tiles of a square, and four of a flat-top hexagon.
var (
	square  = draw.Texture{ID: 1, Size: geom.Sz(64, 16)}
	hexagon = draw.Texture{ID: 2, Size: geom.Sz(64, 14)}
)
