package main

import (
	"math"

	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

// heroMap is the map the libraries draw, a row of runes per row of cells: a wall, rough ground, the
// scout and the goal, and ground where nothing else is.
var heroMap = []string{
	"...............",
	"..#.....#......",
	"..#.....#....G.",
	"..#..~~.#......",
	"....S~~........",
	"..#..~~...##...",
	"..#.......#....",
	"..........#....",
	"...............",
}

// terrain is what covers a cell of the map, and the tile of a sheet that draws it.
type terrain uint8

const (
	ground terrain = iota
	rough
	wall
)

// markerTile is the tile of a sheet after those of the terrains, plain to be tinted, that draws the
// scout and the goal.
const markerTile = 3

// cost returns what a step onto the terrain costs, and +Inf for a wall, which no step enters.
func (t terrain) cost() float64 {
	switch t {
	case rough:
		return 5
	case wall:
		return math.Inf(1)
	default:
		return 1
	}
}

// sprite returns the tile of the terrain on the sheet.
func (t terrain) sprite(sheet draw.Texture) draw.Sprite {
	return tile(sheet, int(t))
}

// tile returns the sprite of the tile at the position on the sheet, a row of equal tiles.
func tile(sheet draw.Texture, position int) draw.Sprite {
	size := tileSize(sheet)

	return draw.Sprite{Texture: sheet, Region: geom.BoxFromMin(geom.Pt(position*size.Width, 0), size)}
}

// tileSize returns the size of a tile of the sheet, a row of the tiles of the terrains and the
// marker.
func tileSize(sheet draw.Texture) geom.Size[int] {
	return geom.Sz(sheet.Size.Width/(markerTile+1), sheet.Size.Height)
}

// paint covers the cells of the grid with the terrains of the map, and returns where the map puts
// the scout and the goal.
func paint(g *grid.Grid[terrain]) (scout, goal grid.Index) {
	for y, row := range heroMap {
		for x, r := range row {
			index := geom.Pt(x, y)
			switch r {
			case '#':
				g.Cell(index).Set(wall)
			case '~':
				g.Cell(index).Set(rough)
			case 'S':
				scout = index
			case 'G':
				goal = index
			}
		}
	}

	return scout, goal
}

// stepCost returns the cost of a step onto the next cell, the cost of its terrain.
func stepCost(_, next grid.Cell[terrain]) float64 {
	return next.Value().cost()
}

// blocksSight reports whether the cell hides what lies behind it: a wall.
func blocksSight(cell grid.Cell[terrain]) bool {
	return *cell.Value() == wall
}
