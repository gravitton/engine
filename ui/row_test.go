package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ ui.Widget    = (*ui.Row)(nil)
	_ ui.Arranger  = (*ui.Row)(nil)
	_ ui.Container = (*ui.Row)(nil)
)

func TestRow_Measure(t *testing.T) {
	t.Run("the width of the children and the spacing between them, and the tallest", func(t *testing.T) {
		line := &ui.Row{Children: []ui.Widget{&block{size: geom.Sz(10.0, 20)}, &block{size: geom.Sz(5.0, 30)}}, Spacing: 4}
		g, root := start(t, centered(line))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, line).Size(), geom.Sz(19.0, 30))
	})
	t.Run("leaves out a nil child and its spacing", func(t *testing.T) {
		line := &ui.Row{Children: []ui.Widget{nil, &block{size: geom.Sz(10.0, 20)}, nil, &block{size: geom.Sz(5.0, 30)}}, Spacing: 4}
		g, root := start(t, centered(line))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, line).Size(), geom.Sz(19.0, 30))
	})
}

func TestRow_Arrange(t *testing.T) {
	t.Run("gives each child its width one beside another from the left, the spacing between", func(t *testing.T) {
		first, second := &block{size: geom.Sz(10.0, 30)}, &block{size: geom.Sz(5.0, 30)}
		line := &ui.Row{Children: []ui.Widget{first, nil, second}, Spacing: 4}
		g, root := start(t, centered(line))

		g.Step(1)
		left := boundsOf(t, g, root, line).Min
		assert.Equal(t, boundsOf(t, g, root, first), geom.BoxFromMin(left, geom.Sz(10.0, 30)))
		assert.Equal(t, boundsOf(t, g, root, second), geom.BoxFromMin(left.AddXY(14, 0), geom.Sz(5.0, 30)))
	})
	cases := []struct {
		name   string
		align  ui.Align
		bounds geom.Box[float64]
	}{
		{"centers each child down it by default", ui.AlignCenter, geom.BoxFromMin(geom.Pt(0.0, 10), geom.Sz(10.0, 20))},
		{"puts each child at the top", ui.AlignStart, geom.BoxFromMin(geom.Pt(0.0, 0), geom.Sz(10.0, 20))},
		{"puts each child at the bottom", ui.AlignEnd, geom.BoxFromMin(geom.Pt(0.0, 20), geom.Sz(10.0, 20))},
		{"stretches each child down it", ui.AlignFill, geom.BoxFromMin(geom.Pt(0.0, 0), geom.Sz(10.0, 40))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			short := &block{size: geom.Sz(10.0, 20)}
			line := &ui.Row{Children: []ui.Widget{short, &block{size: geom.Sz(10.0, 40)}}, Align: c.align}
			g, root := start(t, centered(line))

			g.Step(1)
			left := boundsOf(t, g, root, line).Min
			assert.Equal(t, boundsOf(t, g, root, short), c.bounds.Translate(left.Vector()))
		})
	}
	t.Run("puts the corner of each child on whole points", func(t *testing.T) {
		short := &block{size: geom.Sz(10.0, 21)}
		line := &ui.Row{Children: []ui.Widget{short, &block{size: geom.Sz(10.0, 40)}}}
		g, root := start(t, centered(line))

		g.Step(1)
		corner := boundsOf(t, g, root, short).Min
		assert.Equal(t, corner, corner.Round())
	})
}

func TestRow_VisitChildren(t *testing.T) {
	first, second := &block{size: geom.SzU(4.0)}, &block{size: geom.SzU(8.0)}

	assert.Equal(t, childrenOf(&ui.Row{Children: []ui.Widget{first, nil, second}}), []ui.Widget{first, second})
}
