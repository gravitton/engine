package ui_test

import (
	"slices"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var _ ui.Widget = (*ui.Label)(nil)

func TestLabel_Measure(t *testing.T) {
	label := &ui.Label{Text: "Hello"}
	g, root := start(t, centered(label))

	g.Step(1)
	assert.Equal(t, boundsOf(t, g, root, label).Size(), root.Theme.Label.Font.Measure("Hello"))
}

func TestLabel_Draw(t *testing.T) {
	t.Run("draws the text in the tint of the theme", func(t *testing.T) {
		g, root := start(t, centered(&ui.Label{Text: "Hello"}))

		g.Step(1)
		assert.Equal(t, slices.Collect(root.Theme.Label.Font.Texts(g.Commands())), []string{"Hello"})
		assert.Contains(t, tints(g.Commands()), labelText)
	})
	t.Run("draws the text in the tint of its own style", func(t *testing.T) {
		tint := draw.RGB(1, 2, 3)
		label := &ui.Label{Text: "Hello"}
		g, root := start(t, centered(label))
		label.Style = &ui.LabelStyle{Font: root.Theme.Label.Font, Tint: tint}

		g.Step(1)
		assert.Contains(t, tints(g.Commands()), tint)
		assert.NotContains(t, tints(g.Commands()), labelText)
	})
	t.Run("centers the text in the bounds on whole points", func(t *testing.T) {
		g, _ := start(t, centered(&ui.Label{Text: "Hi"}))

		g.Step(1)
		for _, command := range g.Commands() {
			size := command.Sprite.Region.Size().Float()
			corner := geom.Pt(float64(command.Transform.C)-size.Width/2, float64(command.Transform.F)-size.Height/2)
			assert.Equal(t, corner, corner.Round())
		}
	})
}

// tints returns the tints of the commands, in the order recorded.
func tints(commands []draw.Command) []draw.Color {
	tints := make([]draw.Color, len(commands))
	for i, command := range commands {
		tints[i] = command.Style.Tint
	}

	return tints
}
