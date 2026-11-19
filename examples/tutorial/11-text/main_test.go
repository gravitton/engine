package main

import (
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

func TestSign(t *testing.T) {
	t.Run("centers the heading on the screen, within its side bearings", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Step(1)
		assert.EqualDelta(t, union(lineOf(g, 0, heading)).Center().X, 320, 3)
	})
	t.Run("draws every letter of the Czech line", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Step(1)
		assert.Length(t, g.Commands(), glyphs(heading)+glyphs(czech)+glyphs("Clicks: 0")+glyphs(help))
	})
	t.Run("counts each left click", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Step(1)
		before := countOf(g, "Clicks: 0")

		g.Click(input.MouseButtonLeft, geom.Pt(320.0, 180.0))
		after := countOf(g, "Clicks: 1")
		assert.Equal(t, after[0].Sprite, before[0].Sprite)
		assert.NotEqual(t, after[len(after)-1].Sprite, before[len(before)-1].Sprite)
	})
	t.Run("widens the count by a digit at the tenth click", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		for range 10 {
			g.Click(input.MouseButtonLeft, geom.Pt(320.0, 180.0))
		}
		assert.Length(t, countOf(g, "Clicks: 10"), glyphs("Clicks: 10"))
	})
	t.Run("draws the help in the corner in the basic font, thirteen pixels between its lines", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Step(1)
		commands := g.Commands()
		lines := commands[len(commands)-glyphs(help):]
		first, second := lines[0], lines[glyphs("Click to count")]
		geomtest.AssertPoint(t, bounds(first).Min, geom.Pt[float32](margin, margin))
		assert.Equal(t, enginetest.Center(second).Y-enginetest.Center(first).Y, float32(13))
	})
}

func lineOf(g *enginetest.Game, start int, line string) []draw.Command {
	return g.Commands()[start : start+glyphs(line)]
}

func countOf(g *enginetest.Game, count string) []draw.Command {
	return lineOf(g, glyphs(heading)+glyphs(czech), count)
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

	return geom.BoxFromSize(geom.Sz(float32(region.Width), float32(region.Height))).MoveTo(enginetest.Center(command))
}
