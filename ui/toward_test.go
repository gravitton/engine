package ui_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

func TestToward(t *testing.T) {
	right := geom.Vec(1.0, 0)
	for _, row := range []struct {
		name   string
		points []geom.Point[float64]
		index  int
	}{
		{"finds the point ahead that way", []geom.Point[float64]{geom.Pt(-5.0, 0), geom.Pt(4.0, 0)}, 1},
		{"weighs the distance across one and a half the distance along", []geom.Point[float64]{geom.Pt(2.0, 4), geom.Pt(7.0, 0)}, 1},
		{"finds the point straight ahead on a lattice of squares", []geom.Point[float64]{geom.Pt(1.0, 1), geom.Pt(1.0, 0), geom.Pt(2.0, 0)}, 1},
		{"finds a neighbour on a lattice of hexes, before the hex two rows ahead", []geom.Point[float64]{geom.Pt(math.Sqrt(3), 0), geom.Pt(math.Sqrt(3)/2, 0.5), geom.Pt(math.Sqrt(3)/2, -0.5)}, 1},
		{"takes the first of points that tie", []geom.Point[float64]{geom.Pt(3.0, 1), geom.Pt(3.0, -1)}, 0},
		{"finds nothing where no point lies ahead", []geom.Point[float64]{geom.Pt(0.0, 4), geom.Pt(-2.0, 0)}, -1},
		{"finds nothing among no points", nil, -1},
		{"finds nothing of a point straight across", []geom.Point[float64]{geom.Pt(0.0, 3)}, -1},
	} {
		t.Run(row.name, func(t *testing.T) {
			assert.Equal(t, ui.Toward(geom.Pt(0.0, 0), row.points, right), row.index)
		})
	}
}

func ExampleToward() {
	cells := []geom.Point[float64]{geom.Pt(0.0, 0), geom.Pt(40.0, 0), geom.Pt(0.0, 40)}
	below := ui.Toward(cells[0], cells, geom.Vec(0.0, 1))
	fmt.Println(below)
	// Output: 2
}
