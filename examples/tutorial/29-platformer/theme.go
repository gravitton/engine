package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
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
	box := func(fill, border draw.Color) ui.NineSlice {
		return ui.FlatBox(textures, ui.FlatBoxOptions{Fill: fill, Border: border, Width: 1, Radius: 6})
	}
	boxes := ui.States[ui.NineSlice]{
		Normal:   box(draw.RGB(58, 52, 70), draw.RGB(92, 82, 104)),
		Hovered:  box(draw.RGB(150, 96, 48), draw.RGB(255, 190, 110)),
		Pressed:  box(draw.RGB(110, 70, 36), draw.RGB(255, 190, 110)),
		Disabled: box(draw.RGB(40, 38, 48), draw.RGB(54, 50, 62)),
	}
	texts := ui.States[draw.Color]{
		Normal:   white,
		Hovered:  draw.RGB(255, 255, 255),
		Pressed:  warm,
		Disabled: draw.RGB(116, 112, 128),
	}

	return &theme{
		Theme: ui.Theme{
			Label: ui.LabelStyle{Font: font, Tint: white},
			Panel: ui.PanelStyle{
				Background: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: draw.NRGBA(26, 24, 36, 236), Border: draw.RGB(92, 82, 104), Width: 2, Radius: 10}),
				Padding:    geom.PadU(16.0),
			},
			Focus:  ui.FocusStyle{Outline: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: draw.Transparent(), Border: ember, Width: 2, Radius: 8}), Offset: 3},
			Button: ui.ButtonStyle{Font: font, Padding: geom.PadXY(16.0, 8), Background: boxes, Text: texts},
			Checkbox: ui.CheckboxStyle{
				Font:    font,
				Size:    20,
				Spacing: 10,
				Box:     boxes,
				Mark:    ui.States[ui.NineSlice]{Normal: box(ember, ember), Hovered: box(ember, ember), Pressed: box(ember, ember), Disabled: boxes.Disabled},
				Text:    texts,
			},
			Slider: ui.SliderStyle{
				Track:     box(draw.RGB(40, 38, 48), draw.RGB(92, 82, 104)),
				Fill:      box(ember, ember),
				Thumb:     ui.States[ui.NineSlice]{Normal: box(white, ember), Hovered: box(ember, white), Pressed: box(ember, white), Disabled: boxes.Disabled},
				Thickness: 6,
				ThumbSize: 20,
			},
		},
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
