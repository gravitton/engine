package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/text"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

// dimming is the color laid over the menu beneath the popup.
var dimming = draw.NRGBA(0, 0, 0, 160)

// theme is how the game looks: the styles of the kinds of widget, and those of its own variants.
type theme struct {
	ui.Theme
	// dim is the style of the panel that dims the screen beneath the popup.
	dim ui.PanelStyle
}

// newTheme returns dark rounded panels and buttons with text in the font, and the dimming of the
// popup, their backgrounds drawn once into textures of their own.
func newTheme(textures *engine.Textures, font text.Font) *theme {
	return &theme{
		Theme: ui.Theme{
			Label: ui.LabelStyle{Font: font, Tint: draw.RGB(230, 232, 240)},
			Panel: ui.PanelStyle{
				Background: ui.FlatBox{Fill: draw.NRGBA(22, 26, 40, 232), Border: draw.RGB(60, 68, 96), Width: 2, Radius: 10}.NineSlice(textures),
				Padding:    geom.PadU(16.0),
			},
			Focus: ui.FocusStyle{Outline: ui.FlatBox{Fill: draw.Transparent(), Border: draw.RGB(120, 150, 230), Width: 2, Radius: 8}.NineSlice(textures), Offset: 3},
			Button: ui.ButtonStyle{
				Font:    font,
				Padding: geom.PadXY(16.0, 8),
				Background: ui.States[ui.NineSlice]{
					Normal:   ui.FlatBox{Fill: draw.RGB(52, 60, 84), Border: draw.RGB(72, 82, 112), Width: 1, Radius: 6}.NineSlice(textures),
					Hovered:  ui.FlatBox{Fill: draw.RGB(70, 98, 176), Border: draw.RGB(120, 150, 230), Width: 1, Radius: 6}.NineSlice(textures),
					Pressed:  ui.FlatBox{Fill: draw.RGB(44, 66, 130), Border: draw.RGB(120, 150, 230), Width: 1, Radius: 6}.NineSlice(textures),
					Disabled: ui.FlatBox{Fill: draw.RGB(36, 40, 54), Border: draw.RGB(48, 54, 70), Width: 1, Radius: 6}.NineSlice(textures),
				},
				Text: ui.States[draw.Color]{
					Normal:   draw.RGB(230, 232, 240),
					Hovered:  draw.RGB(255, 255, 255),
					Pressed:  draw.RGB(210, 220, 255),
					Disabled: draw.RGB(110, 116, 136),
				},
			},
		},
		dim: ui.PanelStyle{Background: ui.FlatBox{Fill: dimming}.NineSlice(textures)},
	}
}
