package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ ui.Widget    = (*ui.Column)(nil)
	_ ui.Arranger  = (*ui.Column)(nil)
	_ ui.Container = (*ui.Column)(nil)
)

func TestColumn_Measure(t *testing.T) {
	t.Run("the height of the children and the spacing between them, and the widest", func(t *testing.T) {
		column := &ui.Column{Children: []ui.Widget{&block{size: geom.Sz(20.0, 10)}, &block{size: geom.Sz(30.0, 5)}}, Spacing: 4}
		g, root := start(t, centered(column))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, column).Size(), geom.Sz(30.0, 19))
	})
	t.Run("leaves out a nil child and its spacing", func(t *testing.T) {
		column := &ui.Column{Children: []ui.Widget{nil, &block{size: geom.Sz(20.0, 10)}, nil, &block{size: geom.Sz(30.0, 5)}}, Spacing: 4}
		g, root := start(t, centered(column))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, column).Size(), geom.Sz(30.0, 19))
	})
}

func TestColumn_Arrange(t *testing.T) {
	t.Run("gives each child its height one under another from the top, the spacing between", func(t *testing.T) {
		first, second := &block{size: geom.Sz(30.0, 10)}, &block{size: geom.Sz(30.0, 5)}
		column := &ui.Column{Children: []ui.Widget{first, nil, second}, Spacing: 4}
		g, root := start(t, centered(column))

		g.Step(1)
		top := boundsOf(t, g, root, column).Min
		assert.Equal(t, boundsOf(t, g, root, first), geom.BoxFromMin(top, geom.Sz(30.0, 10)))
		assert.Equal(t, boundsOf(t, g, root, second), geom.BoxFromMin(top.AddXY(0, 14), geom.Sz(30.0, 5)))
	})
	cases := []struct {
		name   string
		align  ui.Align
		bounds geom.Box[float64]
	}{
		{"centers each child across it by default", ui.AlignCenter, geom.BoxFromMin(geom.Pt(10.0, 0), geom.Sz(20.0, 10))},
		{"puts each child at the left", ui.AlignStart, geom.BoxFromMin(geom.Pt(0.0, 0), geom.Sz(20.0, 10))},
		{"puts each child at the right", ui.AlignEnd, geom.BoxFromMin(geom.Pt(20.0, 0), geom.Sz(20.0, 10))},
		{"stretches each child across it", ui.AlignFill, geom.BoxFromMin(geom.Pt(0.0, 0), geom.Sz(40.0, 10))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			narrow := &block{size: geom.Sz(20.0, 10)}
			column := &ui.Column{Children: []ui.Widget{narrow, &block{size: geom.Sz(40.0, 10)}}, Align: c.align}
			g, root := start(t, centered(column))

			g.Step(1)
			top := boundsOf(t, g, root, column).Min
			assert.Equal(t, boundsOf(t, g, root, narrow), c.bounds.Translate(top.Vector()))
		})
	}
	t.Run("puts the corner of each child on whole points", func(t *testing.T) {
		narrow := &block{size: geom.Sz(21.0, 10)}
		column := &ui.Column{Children: []ui.Widget{narrow, &block{size: geom.Sz(40.0, 10)}}}
		g, root := start(t, centered(column))

		g.Step(1)
		corner := boundsOf(t, g, root, narrow).Min
		assert.Equal(t, corner, corner.Round())
	})
}

func TestColumn_VisitChildren(t *testing.T) {
	first, second := &block{size: geom.SzU(4.0)}, &block{size: geom.SzU(8.0)}

	assert.Equal(t, childrenOf(&ui.Column{Children: []ui.Widget{first, nil, second}}), []ui.Widget{first, second})
}
