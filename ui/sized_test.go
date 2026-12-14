package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ ui.Widget   = (*ui.Sized)(nil)
	_ ui.Arranger = (*ui.Sized)(nil)
)

func TestSized_Measure(t *testing.T) {
	cases := []struct {
		name  string
		sized *ui.Sized
		size  geom.Size[float64]
	}{
		{"its size without a child", &ui.Sized{Size: geom.Sz(40.0, 20)}, geom.Sz(40.0, 20)},
		{"its size around a smaller child", &ui.Sized{Child: &block{size: geom.Sz(10.0, 10)}, Size: geom.Sz(40.0, 20)}, geom.Sz(40.0, 20)},
		{"the child's size on each axis it passes the size", &ui.Sized{Child: &block{size: geom.Sz(60.0, 10)}, Size: geom.Sz(40.0, 20)}, geom.Sz(60.0, 20)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g, root := start(t, centered(c.sized))

			g.Step(1)
			assert.Equal(t, boundsOf(t, g, root, c.sized).Size(), c.size)
		})
	}
}

func TestSized_Arrange(t *testing.T) {
	child := &block{size: geom.Sz(10.0, 10)}
	sized := &ui.Sized{Child: child, Size: geom.Sz(40.0, 20)}
	g, root := start(t, centered(sized))

	g.Step(1)
	assert.Equal(t, boundsOf(t, g, root, child), boundsOf(t, g, root, sized))
}
