package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	"github.com/gravitton/engine/ui"
)

// theme is how the menus look: the styles of the kinds of widget, and those of their own variants.
type theme struct {
	ui.Theme
	// title is the style of the name of a menu.
	title ui.LabelStyle
	// dim is the style of the panel that dims the play beneath the pause.
	dim ui.PanelStyle
}

// newTheme returns dark rounded panels and controls with text in the font and the dimming of the
// pause, their backgrounds drawn once into textures of their own.
func newTheme(textures *engine.Textures, font text.Font) *theme {
	return &theme{
		Theme: ui.FlatTheme(textures, ui.FlatThemeOptions{
			Font:       font,
			Text:       white,
			Disabled:   draw.RGB(116, 112, 128),
			Background: draw.NRGBA(26, 24, 36, 236),
			Surface:    draw.RGB(58, 52, 70),
			Field:      draw.RGB(40, 38, 48),
			Border:     draw.RGB(92, 82, 104),
			Accent:     ember,
			Width:      1,
			Radius:     6,
		}),
		title: ui.LabelStyle{Font: font, Tint: ember},
		dim:   ui.PanelStyle{Background: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: draw.NRGBA(0, 0, 0, 160)})},
	}
}

// backBindings returns the bindings of a menu left by Escape or the east button of a gamepad.
func backBindings() *input.Bindings {
	var bindings input.Bindings
	bindings.BindKeys(back, input.KeyEscape)
	bindings.BindGamepad(back, input.GamepadButtonEast)

	return &bindings
}
