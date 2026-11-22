package main

import (
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

const (
	// stepTicks is how many ticks the scout takes to step from a cell to the next.
	stepTicks = 12
	// sightRadius is how many steps away the scout sees.
	sightRadius = 6
	// cellWidth is the width of a cell in units of the world.
	cellWidth = 32
)

// pathWidth is the width of the line of the path in units of the world, a tenth of a cell.
const pathWidth = cellWidth / 10

// markerScale is the size of the scout and the goal against a cell.
const markerScale = 0.6

// The orders the map draws in, from the bottom.
const (
	// orderTile is the order of the tiles of the cells.
	orderTile int32 = iota
	// orderPath is the order of the line of the path.
	orderPath
	// orderGoal is the order of the goal.
	orderGoal
	// orderScout is the order of the scout.
	orderScout
)

// layoutKeys are the keys that switch to each layout, in the order of the layouts.
var layoutKeys = []input.Key{input.KeyDigit1, input.KeyDigit2, input.KeyDigit3, input.KeyDigit4}

var (
	background = draw.RGB(24, 24, 40)
	dim        = draw.RGB(110, 110, 140)
	yellow     = draw.RGB(250, 200, 80)
	blue       = draw.RGB(90, 170, 250)
	orange     = draw.RGB(250, 130, 60)
	unit       = draw.SolidSprite(geom.SzU(1))
)

// scene is the map on one grid of each layout, seen through a camera: a scout walking the cheapest
// path to the goal and lighting the cells it sees. A left click sets the goal on a cell a path
// reaches, the keys 1 to 4 switch the layout, keeping the scout and the goal on their cells, M
// switches the squares and diamonds between four neighbors and eight, and the camera is panned by
// the right mouse button dragged, zoomed by the wheel and turned by Q and E.
type scene struct {
	layouts  []layout
	current  int
	movement grid.Movement
	goal     grid.Index
	walk     walk
	seen     grid.Region
	view     view
}

// newScene returns the map with the scout setting out for the goal, on square cells of four neighbors,
// its squares and diamonds drawn from the square sheet and its hexagons from the hexagon one: each a
// row of the ground, rough ground, wall and marker tiles.
func newScene(square, hexagon draw.Texture) *scene {
	size := geom.Sz(len(heroMap[0]), len(heroMap))
	s := &scene{layouts: []layout{
		{build: func(movement grid.Movement) *grid.Grid[terrain] {
			return grid.NewRect[terrain](size, grid.RectCellScale(cellWidth), moving(movement))
		}, sheet: square, turn: geom.IdentityMatrix[float64]()},
		{build: func(movement grid.Movement) *grid.Grid[terrain] {
			return grid.NewIsometric[terrain](size, grid.IsometricPixelCellScale(cellWidth), moving(movement))
		}, sheet: square, turn: geom.ScaleMatrix(math.Sqrt2/2, math.Sqrt2/2).Rotate(math.Pi / 4)},
		{build: func(grid.Movement) *grid.Grid[terrain] {
			return grid.NewHexFlatTop[terrain](size, grid.HexFlatTopCellScale(cellWidth))
		}, sheet: hexagon, turn: geom.IdentityMatrix[float64]()},
		{build: func(grid.Movement) *grid.Grid[terrain] {
			return grid.NewHexPointyTop[terrain](size, grid.HexPointyTopCellScale(cellWidth))
		}, sheet: hexagon, turn: geom.RotationMatrix[float64](math.Pi / 2)},
	}}
	scout, goal := s.build()
	s.walk.path = []grid.Index{scout}
	s.route(goal)
	s.look()

	return s
}

// Enter frames the map on the screen.
func (s *scene) Enter(context *engine.Context) error {
	s.view.frame(s.grid().Bounds(), context.Screen)

	return nil
}

// Tick moves the camera, switches the layout for a key from 1 to 4 pressed and frames it, switches
// the movement for M, sets the goal for a left click, and moves the scout a tick on.
func (s *scene) Tick(context *engine.Context) {
	s.view.advance(context)

	keys := context.Input.Keys.Pressed
	for i, key := range layoutKeys {
		if keys.Contains(key) {
			s.current = i
			s.view.frame(s.grid().Bounds(), context.Screen)
			s.route(s.goal)
			s.look()
		}
	}
	if keys.Contains(input.KeyM) {
		s.movement = switched(s.movement)
		s.build()
		s.route(s.goal)
		s.look()
	}

	mouse := context.Input.Mouse
	if mouse.Buttons.Pressed.Contains(input.MouseButtonLeft) {
		s.route(s.grid().IndexAt(s.view.camera.Current().WorldAt(context.Screen, mouse.Cursor)))
	}

	cell := s.walk.cell()
	s.walk.advance()
	if s.walk.cell() != cell {
		s.look()
	}
}

// Draw clears the screen and draws through the camera the tiles of the cells, those the scout does
// not see darkened, the path ahead of it, the goal and the scout, the camera and the scout between
// where their last two ticks left them.
func (s *scene) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(background)
	layout := s.layouts[s.current]
	g := layout.grid
	world := screen.View(s.view.camera.At(alpha, draw.Camera.Lerp))

	for cell := range g.All() {
		tint := draw.Color{}
		if !s.seen.Contains(cell.Index()) {
			tint = dim
		}
		world.Sprite(cell.Value().sprite(layout.sheet), layout.tileMatrix(cell.Matrix()), draw.Style{Order: orderTile, Tint: tint})
	}

	scout := s.walk.position(g, alpha)
	from := scout
	for _, index := range s.walk.ahead(alpha) {
		to := g.Cell(index).Center()
		world.Sprite(unit, lineMatrix(geom.Seg(from, to)), draw.Style{Order: orderPath, Tint: yellow})
		from = to
	}

	marker := tile(layout.sheet, markerTile)
	goal := g.Cell(s.goal).Matrix()
	world.Sprite(marker, layout.tileMatrix(goal).Scale(markerScale, markerScale), draw.Style{Order: orderGoal, Tint: blue})
	standing := g.Cell(s.walk.cell()).Matrix()
	standing.C, standing.F = scout.X, scout.Y
	world.Sprite(marker, layout.tileMatrix(standing).Scale(markerScale, markerScale), draw.Style{Order: orderScout, Tint: orange})
}

// grid returns the grid of the layout shown.
func (s *scene) grid() *grid.Grid[terrain] {
	return s.layouts[s.current].grid
}

// build builds the grid of every layout with the movement of the map and covers it with the
// terrains of the map, and returns where the map puts the scout and the goal.
func (s *scene) build() (scout, goal grid.Index) {
	for i := range s.layouts {
		s.layouts[i].grid = s.layouts[i].build(s.movement)
		scout, goal = paint(s.layouts[i].grid)
	}

	return scout, goal
}

// route sends the scout to the goal by the cheapest path from the cell it steps towards, and keeps
// its way where no path reaches the goal.
func (s *scene) route(goal grid.Index) {
	_, to := s.walk.step()
	path := s.grid().Path(to, goal, nil, stepCost)
	if path == nil {
		return
	}
	s.goal = goal
	s.walk.follow(path)
}

// look sets what the scout sees from the cell it stands in.
func (s *scene) look() {
	s.seen = s.grid().FieldOfView(s.walk.cell(), sightRadius, blocksSight)
}

// layout is the map on one grid: how its grid is built for a movement, which a hexagonal one does
// not take, the sheet of its tiles, the turn that lays a tile onto the box of a cell, and the grid
// built. A cell's matrix keeps the axes of its box, so the square tile is turned an eighth and
// shrunk into the diamond inscribed in it, and the flat-top hexagon a quarter for pointy-top.
type layout struct {
	build func(grid.Movement) *grid.Grid[terrain]
	sheet draw.Texture
	turn  geom.Matrix[float64]
	grid  *grid.Grid[terrain]
}

// tileMatrix returns the transform of a tile of the sheet onto the box the cell matrix maps the
// unit square onto.
func (l layout) tileMatrix(cell geom.Matrix[float64]) geom.Matrix[float64] {
	size := tileSize(l.sheet)

	return cell.Multiply(l.turn).Scale(1/float64(size.Width), 1/float64(size.Height))
}

// moving returns the options of a square grid of the movement.
func moving(movement grid.Movement) func(*grid.SquareOptions) {
	return func(options *grid.SquareOptions) {
		options.Movement = movement
	}
}

// switched returns the other movement: eight neighbors for four, and four for eight.
func switched(movement grid.Movement) grid.Movement {
	if movement == grid.MovementDiagonal {
		return grid.MovementCardinal
	}

	return grid.MovementDiagonal
}

// lineMatrix returns the transform of a solid pixel onto the line of the path along the segment.
func lineMatrix(segment geom.Segment[float64]) geom.Matrix[float64] {
	return geom.Rect(segment.Midpoint(), geom.Sz(segment.Length(), pathWidth), segment.Angle()).Matrix()
}
