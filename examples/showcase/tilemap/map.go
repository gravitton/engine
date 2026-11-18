package main

import (
	"image/color"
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

// tilemap is the map on one grid of each layout, seen through a camera: a scout walking the cheapest
// path to the goal and lighting the cells it sees. A left click sets the goal on a cell a path
// reaches, the keys 1 to 4 switch the layout, keeping the scout and the goal on their cells, M
// switches the squares and diamonds between four neighbors and eight, and the camera is panned by
// the right mouse button dragged, zoomed by the wheel and turned by Q and E.
type tilemap struct {
	layouts  []layout
	current  int
	movement grid.Movement
	goal     grid.Index
	walk     walk
	seen     grid.Region
	view     view
}

// newTilemap returns the map with the scout setting out for the goal, on square cells of four neighbors,
// its squares and diamonds drawn from the square sheet and its hexagons from the hexagon one: each a
// row of the ground, rough ground, wall and marker tiles.
func newTilemap(square, hexagon draw.Texture) *tilemap {
	size := geom.Sz(len(heroMap[0]), len(heroMap))
	m := &tilemap{layouts: []layout{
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
	scout, goal := m.build()
	m.walk.path = []grid.Index{scout}
	m.route(goal)
	m.look()

	return m
}

// Tick moves the camera, switches the layout for a key from 1 to 4 pressed and frames it, switches
// the movement for M, sets the goal for a left click, and moves the scout a tick on.
func (m *tilemap) Tick(context *engine.Context) {
	m.view.advance(m.grid().Bounds(), context)

	keys := context.Input.Keys.Pressed
	for i, key := range layoutKeys {
		if keys.Contains(key) {
			m.current = i
			m.view.frame(m.grid().Bounds(), context.Screen)
			m.route(m.goal)
			m.look()
		}
	}
	if keys.Contains(input.KeyM) {
		m.movement = switched(m.movement)
		m.build()
		m.route(m.goal)
		m.look()
	}

	mouse := context.Input.Mouse
	if mouse.Buttons.Pressed.Contains(input.MouseButtonLeft) {
		m.route(m.grid().IndexAt(m.view.camera.WorldAt(context.Screen, mouse.Cursor)))
	}

	cell := m.walk.cell()
	m.walk.advance()
	if m.walk.cell() != cell {
		m.look()
	}
}

// Draw clears the screen and draws through the camera the tiles of the cells, those the scout does
// not see darkened, the path ahead of it, the goal and the scout, the camera and the scout between
// where their last two ticks left them.
func (m *tilemap) Draw(canvas *engine.Canvas, alpha float64) {
	canvas.Clear(background)
	layout := m.layouts[m.current]
	g := layout.grid
	world := canvas.Viewport(m.view.at(g.Bounds(), canvas.Screen(), alpha))

	for cell := range g.All() {
		tint := draw.Tint{}
		if !m.seen.Contains(cell.Index()) {
			tint = unseen
		}
		world.Sprite(cell.Value().sprite(layout.sheet), layout.tileMatrix(cell.Matrix()), draw.Style{Order: orderTile, Tint: tint})
	}

	scout := m.walk.position(g, alpha)
	from := scout
	for _, index := range m.walk.ahead(alpha) {
		to := g.Cell(index).Center()
		world.Sprite(draw.Solid(geom.Sz(1, 1)), lineMatrix(geom.Seg(from, to)), draw.Style{Order: orderPath, Tint: pathTint})
		from = to
	}

	marker := tile(layout.sheet, markerTile)
	goal := g.Cell(m.goal).Matrix()
	world.Sprite(marker, layout.tileMatrix(goal).Scale(markerScale, markerScale), draw.Style{Order: orderGoal, Tint: goalTint})
	standing := g.Cell(m.walk.cell()).Matrix()
	standing.C, standing.F = scout.X, scout.Y
	world.Sprite(marker, layout.tileMatrix(standing).Scale(markerScale, markerScale), draw.Style{Order: orderScout, Tint: scoutTint})
}

// grid returns the grid of the layout shown.
func (m *tilemap) grid() *grid.Grid[terrain] {
	return m.layouts[m.current].grid
}

// build builds the grid of every layout with the movement of the map and covers it with the
// terrains of the map, and returns where the map puts the scout and the goal.
func (m *tilemap) build() (scout, goal grid.Index) {
	for i := range m.layouts {
		m.layouts[i].grid = m.layouts[i].build(m.movement)
		scout, goal = paint(m.layouts[i].grid)
	}

	return scout, goal
}

// route sends the scout to the goal by the cheapest path from the cell it steps towards, and keeps
// its way where no path reaches the goal.
func (m *tilemap) route(goal grid.Index) {
	_, to := m.walk.step()
	path := m.grid().Path(to, goal, nil, stepCost)
	if path == nil {
		return
	}
	m.goal = goal
	m.walk.follow(path)
}

// look sets what the scout sees from the cell it stands in.
func (m *tilemap) look() {
	m.seen = m.grid().FieldOfView(m.walk.cell(), sightRadius, blocksSight)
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
func (l layout) tileMatrix(cell geom.Matrix[float64]) geom.Matrix[float32] {
	size := tileSize(l.sheet)

	return cell.Multiply(l.turn).Cast[float32]().Scale(1/float64(size.Width), 1/float64(size.Height))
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
func lineMatrix(segment geom.Segment[float64]) geom.Matrix[float32] {
	middle := segment.Midpoint().Cast[float32]()

	return geom.TRSMatrix(middle.X, middle.Y, segment.Angle(), float32(segment.Length()), pathWidth)
}

// pathWidth is the width of the line of the path in units of the world, a tenth of a cell.
const pathWidth = cellWidth / 10

// markerScale is the size of the scout and the goal against a cell.
const markerScale = 0.6

// layoutKeys are the keys that switch to each layout, in the order of the layouts.
var layoutKeys = []input.Key{input.KeyDigit1, input.KeyDigit2, input.KeyDigit3, input.KeyDigit4}

var (
	background = color.NRGBA{R: 24, G: 24, B: 40, A: 255}
	unseen     = draw.TintNRGBA(110, 110, 140, 255)
	pathTint   = draw.TintNRGBA(250, 200, 80, 255)
	goalTint   = draw.TintNRGBA(90, 170, 250, 255)
	scoutTint  = draw.TintNRGBA(250, 130, 60, 255)
)
