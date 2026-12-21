package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ ui.Widget    = (*ui.Sized)(nil)
	_ ui.Arranger  = (*ui.Sized)(nil)
	_ ui.Container = (*ui.Sized)(nil)
)

func TestGap(t *testing.T) {
	gap := ui.Gap(12)

	assert.Equal(t, gap.Size, geom.SzU(12.0))
	assert.Nil(t, gap.Child)
}

func TestSized_Measure(t *testing.T) {
	cases := []struct {
		name  string
		sized *ui.Sized
		size  geom.Size[float64]
	}{
		{"its size without a child", &ui.Sized{Size: geom.Sz(40.0, 20)}, geom.Sz(40.0, 20)},
		{"its size whatever the child asks for", &ui.Sized{Child: &block{size: geom.Sz(60.0, 10)}, Size: geom.Sz(40.0, 20)}, geom.Sz(40.0, 20)},
		{"the child's size on an axis of zero", &ui.Sized{Child: &block{size: geom.Sz(60.0, 10)}, Size: geom.Sz(40.0, 0)}, geom.Sz(40.0, 10)},
		{"nothing on an axis of zero without a child", &ui.Sized{Size: geom.Sz(0.0, 20)}, geom.Sz(0.0, 20)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g, root := start(t, centered(c.sized))

			g.Step(1)
			assert.Equal(t, boundsOf(t, g, root, c.sized).Size(), c.size)
		})
	}
	t.Run("offers the child its size on each axis where it is positive", func(t *testing.T) {
		child := &probe{size: geom.Sz(10.0, 10)}
		g, _ := start(t, centered(&ui.Sized{Child: child, Size: geom.Sz(40.0, 0)}))

		g.Step(1)
		assert.Equal(t, child.available, geom.Sz(40.0, 360))
	})
}

func TestSized_Arrange(t *testing.T) {
	child := &block{size: geom.Sz(10.0, 10)}
	sized := &ui.Sized{Child: child, Size: geom.Sz(40.0, 20)}
	g, root := start(t, centered(sized))

	g.Step(1)
	assert.Equal(t, boundsOf(t, g, root, child), boundsOf(t, g, root, sized))
}

func TestSized_VisitChildren(t *testing.T) {
	t.Run("passes the child", func(t *testing.T) {
		child := &block{size: geom.SzU(4.0)}

		assert.Equal(t, childrenOf(&ui.Sized{Child: child}), []ui.Widget{child})
	})
	t.Run("passes none for no child", func(t *testing.T) {
		assert.Empty(t, childrenOf(&ui.Sized{}))
	})
}
