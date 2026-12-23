package main

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/geometry/geomtest"
)

func TestScene(t *testing.T) {
	t.Run("draws the heading in the large font, the Czech line and the count in the small one and the help in the basic font", func(t *testing.T) {
		g, s := start(t)

		g.Step(1)
		assert.Equal(t, slices.Collect(s.title.Texts(g.Annotations(), g.Commands())), []string{heading})
		assert.Equal(t, slices.Collect(s.body.Texts(g.Annotations(), g.Commands())), []string{czech, "Clicks: 0"})
		assert.Equal(t, slices.Collect(s.basic.Texts(g.Annotations(), g.Commands())), []string{help})
	})
	t.Run("centers the heading on the screen, within its side bearings", func(t *testing.T) {
		g, _ := start(t)

		g.Step(1)
		assert.EqualDelta(t, union(g.Commands()[:glyphs(heading)]).Center().X, 320, 3)
	})
	t.Run("bakes its fonts again at the scale of the display, as large in points", func(t *testing.T) {
		g, s := start(t)

		g.Step(1)
		height, letter := s.title.LineHeight(), g.Commands()[0].Sprite.Region.Height()
		g.Input.Scale = 2
		g.Step(1)
		assert.Equal(t, s.title.LineHeight(), height)
		assert.EqualDelta(t, float64(g.Commands()[0].Sprite.Region.Height()), float64(2*letter), 2)
		assert.Equal(t, slices.Collect(s.title.Texts(g.Annotations(), g.Commands())), []string{heading})
	})
	t.Run("counts each left click", func(t *testing.T) {
		g, s := start(t)

		g.Click(input.MouseButtonLeft, geom.Pt(320.0, 180.0))
		assert.Equal(t, slices.Collect(s.body.Texts(g.Annotations(), g.Commands())), []string{czech, "Clicks: 1"})
	})
	t.Run("counts past nine", func(t *testing.T) {
		g, s := start(t)

		for range 10 {
			g.Click(input.MouseButtonLeft, geom.Pt(320.0, 180.0))
		}
		assert.Equal(t, slices.Collect(s.body.Texts(g.Annotations(), g.Commands())), []string{czech, "Clicks: 10"})
	})
	t.Run("draws the help in the corner, thirteen pixels between its lines", func(t *testing.T) {
		g, _ := start(t)

		g.Step(1)
		commands := g.Commands()
		lines := commands[len(commands)-glyphs(help):]
		first, second := lines[0], lines[glyphs("Click to count")]
		geomtest.AssertPoint(t, bounds(first).Min, geom.Pt[float32](margin, margin))
		assert.Equal(t, enginetest.Center(second).Y-enginetest.Center(first).Y, float32(13))
	})
}

func start(t *testing.T) (*enginetest.Game, *scene) {
	var s *scene
	g := enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		first, err := setup(services)
		s, _ = first.(*scene)

		return first, err
	})

	return g, s
}

func glyphs(line string) int {
	return utf8.RuneCountInString(strings.NewReplacer(" ", "", "\n", "").Replace(line))
}

func union(commands []draw.Command) geom.Box[float32] {
	box := bounds(commands[0])
	for _, command := range commands[1:] {
		box = box.Union(bounds(command))
	}

	return box
}

func bounds(command draw.Command) geom.Box[float32] {
	region := command.Sprite.Region.Size()

	return geom.BoxFromCenter(enginetest.Center(command), geom.Sz(float32(region.Width), float32(region.Height)))
}
