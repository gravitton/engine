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
	box := func(fill, border draw.Color) ui.NineSlice {
		return ui.FlatBox(textures, ui.FlatBoxOptions{Fill: fill, Border: border, Width: 1, Radius: 6})
	}
	boxes := ui.States[ui.NineSlice]{
		Normal:   box(draw.RGB(52, 60, 84), draw.RGB(72, 82, 112)),
		Hovered:  box(draw.RGB(70, 98, 176), draw.RGB(120, 150, 230)),
		Pressed:  box(draw.RGB(44, 66, 130), draw.RGB(120, 150, 230)),
		Disabled: box(draw.RGB(36, 40, 54), draw.RGB(48, 54, 70)),
	}
	texts := ui.States[draw.Color]{
		Normal:   draw.RGB(230, 232, 240),
		Hovered:  draw.RGB(255, 255, 255),
		Pressed:  draw.RGB(210, 220, 255),
		Disabled: draw.RGB(110, 116, 136),
	}
	accent := draw.RGB(120, 150, 230)
	field := box(draw.RGB(18, 20, 32), draw.RGB(72, 82, 112))

	return &theme{
		Theme: ui.Theme{
			Label: ui.LabelStyle{Font: font, Tint: draw.RGB(230, 232, 240)},
			Panel: ui.PanelStyle{
				Background: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: draw.NRGBA(22, 26, 40, 232), Border: draw.RGB(60, 68, 96), Width: 2, Radius: 10}),
				Padding:    geom.PadU(16.0),
			},
			Focus:  ui.FocusStyle{Outline: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: draw.Transparent(), Border: draw.RGB(120, 150, 230), Width: 2, Radius: 8}), Offset: 3},
			Button: ui.ButtonStyle{Font: font, Padding: geom.PadXY(16.0, 8), IconSize: 20, Spacing: 10, Background: boxes, Text: texts},
			Checkbox: ui.CheckboxStyle{
				Font:    font,
				Size:    20,
				Spacing: 10,
				Box:     boxes,
				Mark:    ui.States[ui.NineSlice]{Normal: box(accent, accent), Hovered: box(accent, accent), Pressed: box(accent, accent), Disabled: boxes.Disabled},
				Text:    texts,
			},
			Slider: ui.SliderStyle{
				Track:     box(draw.RGB(36, 40, 54), draw.RGB(72, 82, 112)),
				Fill:      box(accent, accent),
				Thumb:     ui.States[ui.NineSlice]{Normal: box(texts.Normal, accent), Hovered: box(accent, texts.Hovered), Pressed: box(accent, texts.Hovered), Disabled: boxes.Disabled},
				Thickness: 6,
				ThumbSize: 20,
			},
			TextField: ui.TextFieldStyle{
				Font:       font,
				Padding:    geom.PadXY(10.0, 6),
				Background: ui.States[ui.NineSlice]{Normal: field, Hovered: field, Pressed: field, Disabled: boxes.Disabled},
				Text:       texts,
				Caret:      accent,
			},
		},
		title: ui.LabelStyle{Font: font, Tint: accent},
		dim:   ui.PanelStyle{Background: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: dimming})},
		icons: newIcons(textures),
	}
}
