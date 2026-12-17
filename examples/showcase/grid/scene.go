package main

import (
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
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
	// orderTile is the order of the tiles of the cells, drawn back to front.
	orderTile int32 = iota
	// orderPath is the order of the line of the path.
	orderPath
	// orderGoal is the order of the goal.
	orderGoal
	// orderScout is the order of the scout.
	orderScout
	// orderLegend is the order of the legend.
	orderLegend
)

// legendMargin is how far the legend lies from the bottom-left corner of the screen, in points.
const legendMargin = 12

// legend names the call each part of the lab shows, and the input.
const legend = `Grid.Path         the scout's cheapest way to the goal a click sets
Grid.FieldOfView  what the scout sees, the rest darkened
Grid.DrawOrder    the tiles back to front, each forest and peak over the cells behind
1 to 4 switch the layout, M the neighbors, the right button dragged pans, the wheel zooms`

// layoutKeys are the keys that switch to each layout, in the order of the layouts.
var layoutKeys = []input.Key{input.KeyDigit1, input.KeyDigit2, input.KeyDigit3, input.KeyDigit4}

var (
	background = draw.RGB(24, 24, 40)
	dim        = draw.RGB(110, 110, 140)
	muted      = draw.RGB(150, 150, 180)
	yellow     = draw.RGB(250, 200, 80)
	blue       = draw.RGB(90, 170, 250)
	orange     = draw.RGB(250, 130, 60)
)

// scene is the map on one grid of each layout, seen through a camera: a scout walking the cheapest
// path to the goal among the forests and peaks and lighting the cells it sees. A left click sets
// the goal on a cell a path reaches, the keys 1 to 4 switch the layout, keeping the scout and the
// goal on their cells, M switches the squares and diamonds between four neighbors and eight, and
// the camera is panned by the right mouse button dragged and zoomed by the wheel.
type scene struct {
	font     text.Font
	marker   draw.Texture
	layouts  []layout
	current  int
	movement grid.Movement
	goal     grid.Index
	walk     walk
	seen     grid.Region
	view     view
	line     draw.Path
}

// newScene returns the map with the scout setting out for the goal, on square cells of four
// neighbors, each layout drawn from its sheet of the tiles of the terrains, in the order of the
// layouts: squares, diamonds, and flat-top and pointy-top hexagons. The scout and the goal are the
// marker, tinted, and the legend is drawn in the font.
func newScene(font text.Font, sheets [4]draw.Texture, marker draw.Texture) *scene {
	size := geom.Sz(len(heroMap[0]), len(heroMap))
	s := &scene{font: font, marker: marker, layouts: []layout{
		{build: func(movement grid.Movement) *grid.Grid[terrain] {
			return grid.NewRect[terrain](size, grid.RectCellScale(cellWidth), moving(movement))
		}, sheet: tileSheet(sheets[0])},
		{build: func(movement grid.Movement) *grid.Grid[terrain] {
			return grid.NewIsometric[terrain](size, grid.IsometricPixelCellScale(cellWidth), moving(movement))
		}, sheet: tileSheet(sheets[1])},
		{build: func(grid.Movement) *grid.Grid[terrain] {
			return grid.NewHexFlatTop[terrain](size, grid.HexFlatTopCellScale(cellWidth))
		}, sheet: tileSheet(sheets[2])},
		{build: func(grid.Movement) *grid.Grid[terrain] {
			return grid.NewHexPointyTop[terrain](size, grid.HexPointyTopCellScale(cellWidth))
		}, sheet: tileSheet(sheets[3])},
	}}
	scout, goal := s.build()
	s.walk.path = []grid.Index{scout}
	s.route(goal)
	s.look()

	return s
}

// Enter frames the map on the screen.
func (s *scene) Enter(context *engine.Context) error {
	s.view.frame(s.grid().Bounds(), context.Screen, s.legendHeight())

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
			s.view.frame(s.grid().Bounds(), context.Screen, s.legendHeight())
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
	if mouse.Pressed.Contains(input.MouseButtonLeft) {
		s.route(s.grid().IndexAt(s.view.camera.Current().WorldAt(context.Screen, mouse.PressedAt)))
	}

	cell := s.walk.cell()
	s.walk.advance()
	if s.walk.cell() != cell {
		s.look()
	}
}

// Draw clears the screen and draws through the camera the tiles of the cells in view, back to
// front so a forest or a peak covers the cells behind it and is covered by the tiles in front,
// those the scout does not see darkened; then over them the path ahead of the scout, the goal and
// the scout, the camera and the scout between where their last two ticks left them; and the legend.
func (s *scene) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(background)
	layout := s.layouts[s.current]
	g := layout.grid
	camera := s.view.camera.At(alpha, draw.Camera.Lerp)
	world := screen.View(camera)

	for cell := range g.DrawOrder(camera.WorldView(screen.Size()).Bounds()) {
		world.Draw(cell.Value().sprite(layout.sheet), s.tileMatrix(g, layout.sheet, cell.Center()), draw.Style{Order: orderTile, Tint: s.tint(cell.Index())})
	}

	scout := s.walk.position(g, alpha)
	s.drawPath(world, g, scout, alpha)

	marker := draw.Sprite{Texture: s.marker, Region: geom.BoxFromSize(s.marker.Size)}
	world.Draw(marker, s.markerMatrix(g, g.Cell(s.goal).Center()), draw.Style{Order: orderGoal, Tint: blue})
	world.Draw(marker, s.markerMatrix(g, scout), draw.Style{Order: orderScout, Tint: orange})
	s.drawLegend(screen)
}

// drawPath draws the line of the path from the scout at the point through the centers of the cells
// it has yet to reach, its corners rounded, and nothing once the scout stands on the goal.
func (s *scene) drawPath(world engine.View, g *grid.Grid[terrain], scout geom.Point[float64], alpha float64) {
	ahead := s.walk.ahead(alpha)
	if len(ahead) == 0 {
		return
	}

	s.line.Reset()
	s.line.Point(scout)
	for _, index := range ahead {
		s.line.Point(g.Cell(index).Center())
	}
	world.Stroke(&s.line, draw.Stroke{Width: pathWidth, Join: draw.JoinRound}, geom.IdentityMatrix[float64](), draw.Style{Order: orderPath, Tint: yellow})
}

// drawLegend draws the legend in the bottom-left corner of the screen, below the map.
func (s *scene) drawLegend(screen *engine.Screen) {
	top := float64(screen.Size().Height) - legendMargin - s.font.Measure(legend).Height
	s.font.Draw(screen, legend, geom.TopLeft, geom.TranslationMatrix(legendMargin, math.Round(top)), draw.Style{Order: orderLegend, Tint: muted})
}

// legendHeight returns the room the legend takes at the bottom of the screen, its margin included,
// in whole points.
func (s *scene) legendHeight() int {
	return int(math.Ceil(s.font.Measure(legend).Height)) + legendMargin
}

// tint returns the tint of the tile of the cell of the index: none where the scout sees it, and
// dim where it does not.
func (s *scene) tint(index grid.Index) draw.Color {
	if s.seen.Contains(index) {
		return draw.Color{}
	}

	return dim
}

// tileMatrix returns the transform of a tile of the sheet onto the cell of the grid at the center:
// its top face onto the box of the cell, what stands on it above the box and its side below.
func (s *scene) tileMatrix(g *grid.Grid[terrain], sheet draw.Sheet, center geom.Point[float64]) geom.Matrix[float64] {
	size := sheet.Cell.Float()
	face := geom.Sz(size.Width, size.Height-tileHead-tileDepth)
	scale := geom.Sz(g.CellWidth()/face.Width, g.CellHeight()/face.Height)
	lift := (size.Height/2 - tileHead - face.Height/2) * scale.Height

	return geom.TranslationMatrix(center.X, center.Y+lift).Scale(scale.Width, scale.Height)
}

// markerMatrix returns the transform of the marker onto the point, markerScale of a cell of the
// grid across.
func (s *scene) markerMatrix(g *grid.Grid[terrain], at geom.Point[float64]) geom.Matrix[float64] {
	size := s.marker.Size.Float()

	return geom.TranslationMatrix(at.X, at.Y).Scale(g.CellWidth()*markerScale/size.Width, g.CellHeight()*markerScale/size.Height)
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
// not take, the sheet of its tiles, and the grid built.
type layout struct {
	build func(grid.Movement) *grid.Grid[terrain]
	sheet draw.Sheet
	grid  *grid.Grid[terrain]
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
