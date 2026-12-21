package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/text"
	"github.com/gravitton/engine/ui"
)

// dimming is the color laid over the menu beneath the popup.
var dimming = draw.NRGBA(0, 0, 0, 160)

// theme is how the game looks: the styles of the kinds of widget, and those of its own variants.
type theme struct {
	ui.Theme
	// title is the style of the name of a screen.
	title ui.LabelStyle
	// dim is the style of the panel that dims the screen beneath the popup.
	dim ui.PanelStyle
	// icons are the pictures of the buttons.
	icons icons
}

// newTheme returns dark rounded panels and controls with text in the font, the dimming of the popup
// and the icons of the buttons, their backgrounds and icons drawn once into textures of their own.
func newTheme(textures *engine.Textures, font text.Font) *theme {
	accent := draw.RGB(120, 150, 230)

	return &theme{
		Theme: ui.FlatTheme(textures, ui.FlatThemeOptions{
			Font:       font,
			Text:       draw.RGB(230, 232, 240),
			Disabled:   draw.RGB(110, 116, 136),
			Background: draw.NRGBA(22, 26, 40, 232),
			Surface:    draw.RGB(52, 60, 84),
			Field:      draw.RGB(18, 20, 32),
			Border:     draw.RGB(72, 82, 112),
			Accent:     accent,
			Width:      1,
			Radius:     6,
		}),
		title: ui.LabelStyle{Font: font, Tint: accent},
		dim:   ui.PanelStyle{Background: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: dimming})},
		icons: newIcons(textures),
	}
}
