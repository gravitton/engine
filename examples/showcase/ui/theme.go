package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/text"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

// palette is the colors a theme is made of.
type palette struct {
	name       string
	background draw.Color
	surface    draw.Color
	card       draw.Color
	edge       draw.Color
	accent     draw.Color
	text       draw.Color
	muted      draw.Color
}

var palettes = []palette{
	{
		name:       "Night",
		background: draw.RGB(14, 16, 26),
		surface:    draw.NRGBA(24, 28, 44, 236),
		card:       draw.RGB(32, 37, 58),
		edge:       draw.RGB(62, 70, 100),
		accent:     draw.RGB(92, 132, 236),
		text:       draw.RGB(230, 232, 240),
		muted:      draw.RGB(140, 148, 172),
	},
	{
		name:       "Paper",
		background: draw.RGB(214, 206, 190),
		surface:    draw.NRGBA(246, 242, 232, 240),
		card:       draw.RGB(232, 226, 212),
		edge:       draw.RGB(176, 166, 146),
		accent:     draw.RGB(196, 96, 52),
		text:       draw.RGB(48, 42, 36),
		muted:      draw.RGB(120, 110, 96),
	},
	{
		name:       "Moss",
		background: draw.RGB(16, 26, 20),
		surface:    draw.NRGBA(26, 40, 32, 236),
		card:       draw.RGB(36, 54, 42),
		edge:       draw.RGB(70, 98, 78),
		accent:     draw.RGB(132, 196, 96),
		text:       draw.RGB(226, 236, 226),
		muted:      draw.RGB(138, 160, 142),
	},
}

// theme is how the showcase looks in one palette: the styles of the kinds of widget, and those of
// its own variants beside them.
type theme struct {
	ui.Theme
	palette palette
	// title is the style of the title of the showcase.
	title ui.LabelStyle
	// muted is the style of a caption.
	muted ui.LabelStyle
	// card is the style of a panel inside the page.
	card ui.PanelStyle
	// chip is the style of a small box the layouts place.
	chip ui.PanelStyle
	// tall is the style of a chip taller than the others.
	tall ui.PanelStyle
	// selected is the style of the button of the tab or the palette shown.
	selected ui.ButtonStyle
	// kenney is the style of a panel of the Kenney sheet, tinted by the palette.
	kenney ui.PanelStyle
	// icon is the style of an icon of the Kenney sheet, tinted by the palette and read texel by
	// texel.
	icon ui.ImageStyle
}

// newTheme returns the theme of the palette with text in the font, its backgrounds drawn once into
// textures of their own.
func newTheme(textures *engine.Textures, font text.Font, palette palette, loaded sprites) *theme {
	button := func(fill, border draw.Color) ui.NineSlice {
		return ui.FlatBox(textures, ui.FlatBoxOptions{Fill: fill, Border: border, Width: 1, Radius: 6})
	}
	normal := ui.States[ui.NineSlice]{
		Normal:   button(palette.card, palette.edge),
		Hovered:  button(palette.edge, palette.accent),
		Pressed:  button(palette.accent, palette.accent),
		Disabled: button(palette.surface, palette.card),
	}
	selected := normal
	selected.Normal = button(palette.accent, palette.accent)
	selected.Hovered = button(palette.accent, palette.text)
	text := ui.States[draw.Color]{Normal: palette.text, Hovered: palette.text, Pressed: palette.background, Disabled: palette.muted}
	chip := ui.FlatBox(textures, ui.FlatBoxOptions{Fill: palette.accent, Radius: 4})
	field := ui.FlatBox(textures, ui.FlatBoxOptions{Fill: palette.background, Border: palette.edge, Width: 1, Radius: 6})
	mark := ui.FlatBox(textures, ui.FlatBoxOptions{Fill: palette.accent, Border: palette.surface, Width: 4, Radius: 5})
	thumb := ui.FlatBox(textures, ui.FlatBoxOptions{Fill: palette.text, Border: palette.accent, Width: 2, Radius: 9})
	hovered := ui.FlatBox(textures, ui.FlatBoxOptions{Fill: palette.accent, Border: palette.text, Width: 2, Radius: 9})

	return &theme{
		Theme: ui.Theme{
			Label: ui.LabelStyle{Font: font, Tint: palette.text},
			Panel: ui.PanelStyle{
				Background: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: palette.surface, Border: palette.edge, Width: 2, Radius: 12}),
				Padding:    geom.PadU(18.0),
			},
			Button: ui.ButtonStyle{Font: font, Padding: geom.PadXY(14.0, 7), IconSize: 24, Spacing: 8, Background: normal, Text: text},
			Checkbox: ui.CheckboxStyle{
				Font:    font,
				Size:    18,
				Spacing: 8,
				Box:     normal,
				Mark:    ui.States[ui.NineSlice]{Normal: mark, Hovered: mark, Pressed: mark, Disabled: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: palette.edge, Radius: 3})},
				Text:    ui.States[draw.Color]{Normal: palette.text, Hovered: palette.text, Pressed: palette.text, Disabled: palette.muted},
			},
			Slider: ui.SliderStyle{
				Track:     ui.FlatBox(textures, ui.FlatBoxOptions{Fill: palette.card, Border: palette.edge, Width: 1, Radius: 3}),
				Fill:      ui.FlatBox(textures, ui.FlatBoxOptions{Fill: palette.accent, Radius: 3}),
				Thumb:     ui.States[ui.NineSlice]{Normal: thumb, Hovered: hovered, Pressed: hovered, Disabled: button(palette.card, palette.edge)},
				Thickness: 6,
				ThumbSize: 18,
			},
			ProgressBar: ui.ProgressBarStyle{
				Track:     ui.FlatBox(textures, ui.FlatBoxOptions{Fill: palette.card, Border: palette.edge, Width: 1, Radius: 4}),
				Fill:      ui.FlatBox(textures, ui.FlatBoxOptions{Fill: palette.accent, Radius: 4}),
				Thickness: 14,
			},
			TextField: ui.TextFieldStyle{
				Font:       font,
				Padding:    geom.PadXY(10.0, 6),
				Background: ui.States[ui.NineSlice]{Normal: field, Hovered: field, Pressed: field, Disabled: button(palette.surface, palette.card)},
				Text:       ui.States[draw.Color]{Normal: palette.text, Hovered: palette.text, Pressed: palette.text, Disabled: palette.muted},
				Caret:      palette.accent,
			},
			Scroll: ui.ScrollStyle{
				Bar:   ui.FlatBox(textures, ui.FlatBoxOptions{Fill: palette.card, Radius: 3}),
				Thumb: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: palette.edge, Radius: 3}),
				Width: 8,
				Step:  24,
			},
			Focus: ui.FocusStyle{Outline: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: draw.Transparent(), Border: palette.accent, Width: 2, Radius: 9}), Offset: 3},
		},
		palette:  palette,
		title:    ui.LabelStyle{Font: font, Tint: palette.accent},
		muted:    ui.LabelStyle{Font: font, Tint: palette.muted},
		card:     ui.PanelStyle{Background: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: palette.card, Radius: 8}), Padding: geom.PadU(12.0)},
		chip:     ui.PanelStyle{Background: chip, Padding: geom.PadXY(10.0, 4)},
		tall:     ui.PanelStyle{Background: chip, Padding: geom.PadXY(10.0, 16)},
		selected: ui.ButtonStyle{Font: font, Padding: geom.PadXY(14.0, 7), IconSize: 24, Spacing: 8, Background: selected, Text: text},
		kenney:   ui.PanelStyle{Background: loaded.panel, Tint: palette.edge, Padding: geom.PadU(20.0)},
		icon:     ui.ImageStyle{Tint: palette.accent, Filter: draw.FilterNearest},
	}
}
