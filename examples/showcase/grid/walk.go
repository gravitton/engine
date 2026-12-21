package main

import (
	"math"

	"github.com/gravitton/engine/clock"

	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

// walk is the scout on its way: the path it follows, from the cell it set out from to the goal, and
// how far along it it is, in steps, at this tick and at the one before.
type walk struct {
	path  []grid.Index
	along clock.Interpolated[float64]
}

// advance moves the scout a tick along the path, stopping at its end.
func (w *walk) advance() {
	w.along.Set(min(w.along.Current()+1.0/stepTicks, float64(len(w.path)-1)))
}

// follow puts the scout on the route, which starts at the cell it steps towards, keeping the step
// it is part way through. The scout does not move between this tick and the one before.
func (w *walk) follow(route []grid.Index) {
	from, to := w.step()
	if from != to {
		route = append([]grid.Index{from}, route...)
	}
	w.path = route
	along := w.along.Current()
	w.along.Reset(along - math.Floor(along))
}

// step returns the cell the scout last left and the one it steps towards, the same cell where it
// stands still.
func (w *walk) step() (from, to grid.Index) {
	along := w.along.Current()

	return w.path[int(math.Floor(along))], w.path[int(math.Ceil(along))]
}

// cell returns the cell the scout stands in: the nearer of the two of its step.
func (w *walk) cell() grid.Index {
	return w.path[int(math.Round(w.along.Current()))]
}

// position returns where the scout is between the centers of the cells of the grid, between where
// its last two ticks left it.
func (w *walk) position(g *grid.Grid[terrain], alpha float64) geom.Point[float64] {
	along := w.along.At(alpha, geom.Lerp)
	from, to := w.path[int(math.Floor(along))], w.path[int(math.Ceil(along))]

	return g.Cell(from).Center().Lerp(g.Cell(to).Center(), along-math.Floor(along))
}

// ahead returns the cells of the path the scout has yet to reach, between where its last two ticks
// left it.
func (w *walk) ahead(alpha float64) []grid.Index {
	return w.path[int(math.Floor(w.along.At(alpha, geom.Lerp)))+1:]
}
