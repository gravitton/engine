package ui_test

import (
	"fmt"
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
		found  bool
	}{
		{"finds the point ahead that way", []geom.Point[float64]{geom.Pt(-5.0, 0), geom.Pt(4.0, 0)}, 1, true},
		{"weighs the distance across twice the distance along", []geom.Point[float64]{geom.Pt(2.0, 3), geom.Pt(7.0, 0)}, 1, true},
		{"takes the first of points that tie", []geom.Point[float64]{geom.Pt(3.0, 1), geom.Pt(3.0, -1)}, 0, true},
		{"finds nothing where no point lies ahead", []geom.Point[float64]{geom.Pt(0.0, 4), geom.Pt(-2.0, 0)}, -1, false},
		{"finds nothing among no points", nil, -1, false},
		{"finds nothing of a point straight across", []geom.Point[float64]{geom.Pt(0.0, 3)}, -1, false},
	} {
		t.Run(row.name, func(t *testing.T) {
			index, found := ui.Toward(geom.Pt(0.0, 0), row.points, right)

			assert.Equal(t, index, row.index)
			assert.Equal(t, found, row.found)
		})
	}
}

func ExampleToward() {
	cells := []geom.Point[float64]{geom.Pt(0.0, 0), geom.Pt(40.0, 0), geom.Pt(0.0, 40)}
	below, _ := ui.Toward(cells[0], cells, geom.Vec(0.0, 1))
	fmt.Println(below)
	// Output: 2
}
