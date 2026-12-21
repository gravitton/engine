package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ ui.Widget    = (*ui.Stack)(nil)
	_ ui.Arranger  = (*ui.Stack)(nil)
	_ ui.Container = (*ui.Stack)(nil)
)

func TestStack_Measure(t *testing.T) {
	t.Run("the largest size any child asks for", func(t *testing.T) {
		stack := &ui.Stack{Children: []ui.Widget{&block{size: geom.Sz(40.0, 10)}, nil, &block{size: geom.Sz(20.0, 30)}}}
		g, root := start(t, centered(stack))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, stack).Size(), geom.Sz(40.0, 30))
	})
	t.Run("nothing without children", func(t *testing.T) {
		stack := &ui.Stack{}
		g, root := start(t, centered(stack))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, stack).Size(), geom.Size[float64]{})
	})
}

func TestStack_Arrange(t *testing.T) {
	t.Run("gives the child shown the bounds of the stack", func(t *testing.T) {
		first, second := &probe{size: geom.Sz(40.0, 10)}, &probe{size: geom.Sz(20.0, 30)}
		stack := &ui.Stack{Children: []ui.Widget{first, second}, Index: 1}
		g, root := start(t, centered(stack))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, second), boundsOf(t, g, root, stack))
		_, laid := root.Bounds(first)
		assert.False(t, laid)
	})
	t.Run("hits the child shown alone", func(t *testing.T) {
		first, second := &probe{size: geom.Sz(40.0, 30)}, &probe{size: geom.Sz(40.0, 30)}
		stack := &ui.Stack{Children: []ui.Widget{first, second}}
		g, root := start(t, centered(stack))
		hovered := hovering(root)

		g.Input.Cursor = boundsOf(t, g, root, stack).Center()
		g.Step(1)
		assert.Equal[ui.Widget](t, *hovered, first)
		stack.Index = 1
		g.Step(1)
		assert.Equal[ui.Widget](t, *hovered, second)
	})
	cases := []struct {
		name  string
		index int
	}{
		{"shows none for a negative index", -1},
		{"shows none for an index past the children", 2},
		{"shows none for a nil child", 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			first := &probe{size: geom.Sz(40.0, 10)}
			stack := &ui.Stack{Children: []ui.Widget{first, nil}, Index: c.index}
			g, root := start(t, centered(stack))

			g.Step(1)
			_, laid := root.Bounds(first)
			assert.False(t, laid)
		})
	}
}

func TestStack_VisitChildren(t *testing.T) {
	first, second := &block{size: geom.SzU(4.0)}, &block{size: geom.SzU(8.0)}

	assert.Equal(t, childrenOf(&ui.Stack{Children: []ui.Widget{first, nil, second}}), []ui.Widget{first, second})
}
