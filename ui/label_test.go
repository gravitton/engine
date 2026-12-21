package ui_test

import (
	"math"
	"slices"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ ui.Widget          = (*ui.Label)(nil)
	_ engine.Snapshotter = (*ui.Label)(nil)
)

func TestLabel_Measure(t *testing.T) {
	cases := []struct {
		name  string
		label *ui.Label
		lines []string
	}{
		{"the size of the text", &ui.Label{Text: "Hello"}, []string{"Hello"}},
		{"the widest of its lines", &ui.Label{Text: "Hi\nHello"}, []string{"Hello", "Hi"}},
		{"no line after a trailing newline", &ui.Label{Text: "Hi\n"}, []string{"Hi"}},
		{"an empty line between two newlines", &ui.Label{Text: "Hi\n\nHi"}, []string{"Hi", "", "Hi"}},
		{"nothing for no text", &ui.Label{}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g, root := start(t, centered(c.label))

			g.Step(1)
			font := root.Theme.Label.Font
			want := geom.Size[float64]{}
			for _, line := range c.lines {
				want = geom.Sz(max(want.Width, font.Measure(line).Width), want.Height+font.LineHeight())
			}
			assert.Equal(t, boundsOf(t, g, root, c.label).Size(), want)
		})
	}
	t.Run("the lines it breaks the text into at the width offered", func(t *testing.T) {
		label := &ui.Label{Text: "one two three four", Wrap: true}
		g, root := start(t, centered(&ui.Sized{Child: label, Size: geom.Sz(60.0, 0)}))

		g.Step(1)
		font := root.Theme.Label.Font
		assert.Equal(t, boundsOf(t, g, root, label).Size(), geom.Sz(60.0, 3*font.LineHeight()))
	})
}

func TestLabel_Draw(t *testing.T) {
	t.Run("draws the text in the tint of the theme", func(t *testing.T) {
		g, root := start(t, centered(&ui.Label{Text: "Hello"}))

		g.Step(1)
		assert.Equal(t, slices.Collect(root.Theme.Label.Font.Texts(g.Annotations(), g.Commands())), []string{"Hello"})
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
	t.Run("breaks the text into lines at its spaces, a word wider than the width alone", func(t *testing.T) {
		label := &ui.Label{Text: "one two  extraordinarily x", Align: ui.AlignStart, Wrap: true}
		g, root := start(t, centered(&ui.Sized{Child: label, Size: geom.Sz(60.0, 0)}))

		g.Step(1)
		assert.Equal(t, slices.Collect(root.Theme.Label.Font.Texts(g.Annotations(), g.Commands())), []string{"one two", "extraordinarily", "x"})
	})
	t.Run("places each line across the bounds by the alignment", func(t *testing.T) {
		left := func(align ui.Align) (float32, float64) {
			label := &ui.Label{Text: "Hello\nHi", Align: align}
			g, root := start(t, centered(label))

			g.Step(1)
			font := root.Theme.Label.Font
			commands := g.Commands()

			return commands[len(commands)-2].Transform.C, font.Measure("Hello").Width - font.Measure("Hi").Width
		}

		start, free := left(ui.AlignStart)
		center, _ := left(ui.AlignCenter)
		end, _ := left(ui.AlignEnd)
		assert.Equal(t, float64(center-start), math.Round(free/2))
		assert.Equal(t, float64(end-start), free)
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

func TestLabel_Snapshot(t *testing.T) {
	label := &ui.Label{Text: "one"}
	capture := captureOf(label)

	label.Text = "two"
	restore(t, capture, label)
	assert.Equal(t, label.Text, "one")
}

// tints returns the tints of the commands, in the order recorded.
func tints(commands []draw.Command) []draw.Color {
	tints := make([]draw.Color, len(commands))
	for i, command := range commands {
		tints[i] = command.Style.Tint
	}

	return tints
}
