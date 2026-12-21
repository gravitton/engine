package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/text"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

func TestFlatTheme(t *testing.T) {
	t.Run("gives every text the font, labels and controls at rest the text and those disabled theirs", func(t *testing.T) {
		theme, font := flatTheme(t)

		assert.Equal(t, theme.Label, ui.LabelStyle{Font: font, Tint: flatOptions.Text})
		assert.Equal(t, theme.Button.Font, font)
		assert.Equal(t, theme.TextField.Font, font)
		assert.Equal(t, theme.Button.Text.Normal, flatOptions.Text)
		assert.Equal(t, theme.Checkbox.Text.Disabled, flatOptions.Disabled)
		assert.Equal(t, theme.TextField.Caret, flatOptions.Accent)
	})
	t.Run("sizes the controls and the paddings by the line height of the font", func(t *testing.T) {
		theme, font := flatTheme(t)
		line := font.LineHeight()

		assert.Equal(t, theme.Checkbox.Size, line)
		assert.Equal(t, theme.Slider.ThumbSize, line)
		assert.Equal(t, theme.Panel.Padding, geom.PadU(line))
		assert.Equal(t, theme.Scroll.Step, 3*line)
	})
	t.Run("draws each state of a control in a box of its own", func(t *testing.T) {
		theme, _ := flatTheme(t)
		boxes := theme.Button.Background

		assert.NotEqual(t, boxes.Hovered.Sprite.Texture, boxes.Normal.Sprite.Texture)
		assert.NotEqual(t, boxes.Pressed.Sprite.Texture, boxes.Hovered.Sprite.Texture)
		assert.NotEqual(t, boxes.Disabled.Sprite.Texture, boxes.Normal.Sprite.Texture)
	})
	t.Run("keeps every corner square for no radius, or one less, the focus too", func(t *testing.T) {
		for _, radius := range []int{0, -4} {
			var theme ui.Theme
			startWith(t, func(textures *engine.Textures) {
				options := withFont(textures)
				options.Radius = radius
				theme = ui.FlatTheme(textures, options)
			})

			assert.Equal(t, theme.Focus.Outline.Insets, geom.PadU(2))
			assert.Equal(t, theme.Button.Background.Normal.Insets, geom.PadU(1))
		}
	})
	t.Run("fills a panel with the background", func(t *testing.T) {
		g, _ := start(t, func(textures *engine.Textures) ui.Widget {
			theme := ui.FlatTheme(textures, withFont(textures))

			return &ui.Anchor{Child: &ui.Panel{Style: &theme.Panel, Child: &block{size: geom.SzU(20.0)}}}
		})
		g.Step(1)

		center := g.Capture().Bounds().Size().Div(2)
		assert.Equal(t, g.Capture().RGBAAt(center.X, center.Y), opaque(flatOptions.Background))
	})
}

// flatTheme returns a flat theme of the test options and the font it is drawn in.
func flatTheme(t *testing.T) (ui.Theme, text.Font) {
	t.Helper()
	var theme ui.Theme
	var font text.Font
	startWith(t, func(textures *engine.Textures) {
		options := withFont(textures)
		theme, font = ui.FlatTheme(textures, options), options.Font
	})

	return theme, font
}

// withFont returns the test options of a flat theme in the basic font.
func withFont(textures *engine.Textures) ui.FlatThemeOptions {
	options := flatOptions
	options.Font = text.BasicFont(textures)

	return options
}

var flatOptions = ui.FlatThemeOptions{
	Text:       draw.RGB(230, 232, 240),
	Disabled:   draw.RGB(110, 116, 136),
	Background: draw.RGB(22, 26, 40),
	Surface:    draw.RGB(52, 60, 84),
	Field:      draw.RGB(18, 20, 32),
	Border:     draw.RGB(72, 82, 112),
	Accent:     draw.RGB(120, 150, 230),
	Width:      1,
	Radius:     6,
}
