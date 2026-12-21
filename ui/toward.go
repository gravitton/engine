//engine:simulation

package ui

import (
	"math"

	geom "github.com/gravitton/geometry"
)

// Toward returns the index of the point ahead of from in the direction, a unit vector, whose
// distance along the direction plus twice its distance across it is least, the first where several
// tie, and -1 and false where no point lies ahead.
func Toward(from geom.Point[float64], points []geom.Point[float64], direction geom.Vector[float64]) (int, bool) {
	nearest, cost := -1, math.Inf(1)
	for i, point := range points {
		offset := point.Subtract(from)
		along := offset.Dot(direction)
		if along <= 0 {
			continue
		}

		if each := along + float64(2*math.Abs(offset.Cross(direction))); each < cost {
			nearest, cost = i, each
		}
	}

	return nearest, nearest >= 0
}
