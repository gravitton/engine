package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ ui.Widget    = (*ui.Grid)(nil)
	_ ui.Arranger  = (*ui.Grid)(nil)
	_ ui.Container = (*ui.Grid)(nil)
)

func TestGrid_Measure(t *testing.T) {
	cases := []struct {
		name string
		grid *ui.Grid
		size geom.Size[float64]
	}{
		{"the widest of each column and the tallest of each row, the spacing between", &ui.Grid{Children: cells(), Columns: 2, Spacing: 5}, geom.Sz(55.0, 65)},
		{"one column for less than one", &ui.Grid{Children: cells(), Spacing: 5}, geom.Sz(30.0, 85)},
		{"no more columns than children", &ui.Grid{Children: cells(), Columns: 9, Spacing: 5}, geom.Sz(105.0, 30)},
		{"nothing without children", &ui.Grid{Columns: 2, Spacing: 5}, geom.Size[float64]{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g, root := start(t, centered(c.grid))

			g.Step(1)
			assert.Equal(t, boundsOf(t, g, root, c.grid).Size(), c.size)
		})
	}
}

func TestGrid_Arrange(t *testing.T) {
	t.Run("places each child in its cell, row by row", func(t *testing.T) {
		children := cells()
		grid := &ui.Grid{Children: children, Columns: 2, Spacing: 5}
		g, root := start(t, centered(grid))

		g.Step(1)
		corner := boundsOf(t, g, root, grid).Min
		assert.Equal(t, boundsOf(t, g, root, children[0]), geom.BoxFromMin(corner.AddXY(0, 10), geom.Sz(20.0, 10)))
		assert.Equal(t, boundsOf(t, g, root, children[1]), geom.BoxFromMin(corner.AddXY(25, 0), geom.Sz(30.0, 30)))
		assert.Equal(t, boundsOf(t, g, root, children[3]), geom.BoxFromMin(corner.AddXY(28, 35), geom.Sz(25.0, 20)))
		assert.Equal(t, boundsOf(t, g, root, children[4]), geom.BoxFromMin(corner.AddXY(5, 60), geom.Sz(10.0, 5)))
	})
	t.Run("stretches each child over its cell", func(t *testing.T) {
		children := cells()
		grid := &ui.Grid{Children: children, Columns: 2, Spacing: 5, Align: ui.AlignFill}
		g, root := start(t, centered(grid))

		g.Step(1)
		corner := boundsOf(t, g, root, grid).Min
		assert.Equal(t, boundsOf(t, g, root, children[0]), geom.BoxFromMin(corner, geom.Sz(20.0, 30)))
	})
	t.Run("lays out a grid within a cell of another", func(t *testing.T) {
		inner := &block{size: geom.Sz(7.0, 7)}
		nested := &ui.Grid{Children: []ui.Widget{&block{size: geom.Sz(3.0, 3)}, inner}, Columns: 2, Spacing: 1}
		grid := &ui.Grid{Children: []ui.Widget{nested, &block{size: geom.Sz(20.0, 9)}}, Columns: 2, Spacing: 5, Align: ui.AlignStart}
		g, root := start(t, centered(grid))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, grid).Size(), geom.Sz(36.0, 9))
		assert.Equal(t, boundsOf(t, g, root, inner).Min, boundsOf(t, g, root, grid).Min.AddXY(4, 0))
	})
}

func TestGrid_VisitChildren(t *testing.T) {
	first, second := &block{size: geom.SzU(4.0)}, &block{size: geom.SzU(8.0)}

	assert.Equal(t, childrenOf(&ui.Grid{Children: []ui.Widget{first, nil, second}}), []ui.Widget{first, second})
}

// cells returns five blocks of sizes of their own, the third of them nil.
func cells() []ui.Widget {
	return []ui.Widget{
		&block{size: geom.Sz(20.0, 10)},
		&block{size: geom.Sz(30.0, 30)},
		nil,
		&block{size: geom.Sz(25.0, 20)},
		&block{size: geom.Sz(10.0, 5)},
	}
}
