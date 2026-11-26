package render_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/internal/render"
	geom "github.com/gravitton/geometry"
)

func TestPaths_Copy(t *testing.T) {
	t.Run("returns the path as it is", func(t *testing.T) {
		var paths render.Paths

		assert.Equal(t, paths.Copy(&corner), corner)
	})
	t.Run("keeps a copy the path no longer writes", func(t *testing.T) {
		var paths render.Paths
		path := pathOf(func(path *draw.Path) {
			path.PointXY(1, 1)
			path.PointXY(2, 1)
		})
		kept := paths.Copy(&path)
		path.Reset()
		path.PointXY(9, 9)

		assert.Equal(t, kept, pathOf(func(path *draw.Path) {
			path.PointXY(1, 1)
			path.PointXY(2, 1)
		}))
	})
	t.Run("keeps every copy of a frame its own", func(t *testing.T) {
		var paths render.Paths
		first := paths.Copy(&segment)
		second := paths.Copy(&square)

		assert.Equal(t, first, segment)
		assert.Equal(t, second, square)
	})
}

func TestPaths_Reset(t *testing.T) {
	t.Run("gives the paths back, a copy after it writing over the first", func(t *testing.T) {
		var paths render.Paths
		first := paths.Copy(&segment)
		paths.Reset()
		paths.Copy(&corner)

		assert.NotEqual(t, first, segment)
	})
	t.Run("allocates nothing copying as many paths as before", func(t *testing.T) {
		var paths render.Paths
		frame := func() {
			paths.Reset()
			paths.Copy(&square)
			paths.Copy(&corner)
		}
		frame()

		assert.Allocates(t, frame, 0)
	})
}

func BenchmarkPaths_Copy(b *testing.B) {
	var paths render.Paths
	hexagon := pathOf(func(path *draw.Path) {
		path.RegularPolygon(geom.RegPol(geom.Pt(0.0, 0.0), geom.Sz(8.0, 8.0), 6, 0, 0))
	})
	for b.Loop() {
		paths.Reset()
		for range 100 {
			paths.Copy(&hexagon)
		}
	}
}
