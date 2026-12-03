// Hexmap is a map of hexagons in the world, seen through a camera a right drag pans and the wheel
// zooms about the cursor. A unit stands on a cell, the cells it reaches for its budget of moves
// shaded, each terrain costing its own to enter and water none can; the cheapest route from it to
// the cell under the cursor is drawn, orange as far as the unit reaches and white beyond, and a
// left click within reach moves it to the cell it went down on.
package main

import (
	"log/slog"
	"math"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

const (
	cellWidth  = 48
	budget     = 6
	unitRadius = 12
	edgeWidth  = 1
	routeWidth = 4
	zoomStep   = 1.25
	margin     = 8
	help       = "Left click moves within reach, right drag pans, wheel zooms"
)

const (
	orderLand int32 = iota
	orderReach
	orderEdge
	orderBeyond
	orderRoute
	orderUnit
	orderText
)

var (
	config     = engine.Config{Title: "Hex map"}
	start      = grid.Index{X: 1, Y: 3}
	background = draw.RGB(24, 24, 40)
	orange     = draw.RGB(240, 130, 60)
	white      = draw.RGB(240, 240, 240)
	edge       = draw.RGB(24, 24, 40)
	shade      = white.WithAlpha(0.3)
)

// landMap is the map, a row of runes per row of cells: a forest, hills and water, and grass where
// nothing else is.
var landMap = []string{
	"..ff.....hh..",
	".fff..~...h..",
	"..f..~~......",
	".....~...ff..",
	".hh.~....fff.",
	"..h.~.~~..f..",
	"....~~..~....",
}

func main() {
	if err := engine.Run(config, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	land := grid.NewHexFlatTop[terrain](geom.Sz(len(landMap[0]), len(landMap)), grid.HexFlatTopCellScale(cellWidth))
	for y, row := range landMap {
		for x, r := range row {
			cell := land.Cell(grid.Index{X: x, Y: y})
			switch r {
			case 'f':
				cell.Set(forest)
			case 'h':
				cell.Set(hills)
			case '~':
				cell.Set(water)
			}
		}
	}

	s := &scene{font: text.BasicFont(services.Textures), land: land}
	s.camera.Reset(draw.Camera{Center: land.Bounds().Center()})
	s.moveTo(start)

	return s, nil
}

// scene is the map: its font and terrain; the camera, the cell of the unit and the cells it
// reaches; the route to the cell under the cursor, found anew every tick; and the path the frames
// reuse.
type scene struct {
	font   text.Font
	land   *grid.Grid[terrain]
	camera engine.Interpolated[draw.Camera]
	unit   grid.Index
	reach  grid.Field
	route  []grid.Index
	path   draw.Path
}

func (s *scene) Tick(context *engine.Context) {
	screen, mouse := context.Screen, context.Input.Mouse
	camera := s.camera.Current()

	if mouse.Buttons.HeldBefore().Contains(input.MouseButtonRight) {
		camera = camera.Pan(mouse.Delta)
	}
	s.camera.Set(camera.ZoomAt(screen, mouse.Cursor, math.Pow(zoomStep, mouse.Wheel.Y)))

	if mouse.Buttons.Pressed.Contains(input.MouseButtonLeft) {
		if clicked := s.indexAt(screen, mouse.PressedAt); s.reach.Contains(clicked) {
			s.moveTo(clicked)
		}
	}
	s.route = s.land.Path(s.unit, s.indexAt(screen, mouse.Cursor), nil, s.stepCost)
}

func (s *scene) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(background)
	world := screen.View(s.camera.At(alpha, draw.Camera.Lerp))

	for _, t := range terrains() {
		s.drawTerrain(world, t)
	}
	s.drawReach(world)
	s.drawEdges(world)
	s.drawRoute(world)
	s.drawUnit(world)
	s.drawHelp(screen)
}

// indexAt returns the index of the cell under the point of a screen of the size.
func (s *scene) indexAt(screen geom.Size[int], point geom.Point[float64]) grid.Index {
	return s.land.IndexAt(s.camera.Current().WorldAt(screen, point))
}

// moveTo puts the unit on the cell of the index and finds the cells it reaches from there.
func (s *scene) moveTo(index grid.Index) {
	s.unit = index
	s.reach = s.land.Reachable(index, budget, nil, s.stepCost)
}

// stepCost returns what a step onto the next cell costs: the cost of its terrain.
func (s *scene) stepCost(_, next grid.Cell[terrain]) float64 {
	return next.Value().cost()
}

// drawTerrain fills the cells of the terrain in its color.
func (s *scene) drawTerrain(world engine.View, t terrain) {
	s.path.Reset()
	for cell := range s.land.All() {
		if *cell.Value() == t {
			s.path.RegularPolygon(cell.Polygon())
		}
	}
	world.Fill(&s.path, geom.IdentityMatrix[float64](), draw.Style{Order: orderLand, Tint: t.color()})
}

// drawReach shades the cells the unit reaches.
func (s *scene) drawReach(world engine.View) {
	s.path.Reset()
	for index := range s.reach.All() {
		s.path.RegularPolygon(s.land.Cell(index).Polygon())
	}
	world.Fill(&s.path, geom.IdentityMatrix[float64](), draw.Style{Order: orderReach, Tint: shade})
}

// drawEdges strokes the outline of every cell.
func (s *scene) drawEdges(world engine.View) {
	s.path.Reset()
	for cell := range s.land.All() {
		s.path.RegularPolygon(cell.Polygon())
	}
	world.Stroke(&s.path, draw.Stroke{Width: edgeWidth}, geom.IdentityMatrix[float64](), draw.Style{Order: orderEdge, Tint: edge})
}

// drawRoute strokes the route through the centers of its cells, orange as far as the unit reaches
// and white from there on.
func (s *scene) drawRoute(world engine.View) {
	reached := s.reached()
	s.drawSteps(world, s.route[:reached], orderRoute, orange)
	if reached < len(s.route) {
		s.drawSteps(world, s.route[reached-1:], orderBeyond, white)
	}
}

// reached returns how many cells of the route, from its start, the unit reaches.
func (s *scene) reached() int {
	for i, index := range s.route {
		if !s.reach.Contains(index) {
			return i
		}
	}

	return len(s.route)
}

// drawSteps strokes a line through the centers of the cells.
func (s *scene) drawSteps(world engine.View, steps []grid.Index, order int32, tint draw.Color) {
	s.path.Reset()
	for _, index := range steps {
		s.path.Point(s.land.Cell(index).Center())
	}
	stroke := draw.Stroke{Width: routeWidth, Join: draw.JoinRound, Cap: draw.CapRound}
	world.Stroke(&s.path, stroke, geom.IdentityMatrix[float64](), draw.Style{Order: order, Tint: tint})
}

// drawUnit fills a circle on the cell of the unit.
func (s *scene) drawUnit(world engine.View) {
	s.path.Reset()
	s.path.Circle(geom.Circ(s.land.Cell(s.unit).Center(), unitRadius))
	world.Fill(&s.path, geom.IdentityMatrix[float64](), draw.Style{Order: orderUnit, Tint: orange})
}

// drawHelp draws a line of help in the bottom left corner.
func (s *scene) drawHelp(screen *engine.Screen) {
	bottom := float64(screen.Size().Height) - margin - s.font.LineHeight()
	s.font.Draw(screen, help, geom.TranslationMatrix[float64](margin, bottom), draw.Style{Order: orderText, Tint: white})
}

// terrain is what covers a cell of the map.
type terrain uint8

const (
	grass terrain = iota
	forest
	hills
	water
)

// terrains returns every terrain.
func terrains() [4]terrain {
	return [4]terrain{grass, forest, hills, water}
}

// cost returns what a step onto the terrain costs, and +Inf for water, which no step enters.
func (t terrain) cost() float64 {
	switch t {
	case forest:
		return 2
	case hills:
		return 3
	case water:
		return math.Inf(1)
	default:
		return 1
	}
}

// color returns the color the terrain is filled with.
func (t terrain) color() draw.Color {
	switch t {
	case forest:
		return draw.RGB(40, 110, 60)
	case hills:
		return draw.RGB(150, 120, 80)
	case water:
		return draw.RGB(50, 100, 180)
	default:
		return draw.RGB(110, 170, 80)
	}
}
