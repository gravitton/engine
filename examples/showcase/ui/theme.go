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
// textures of their own: the flat theme of its colors, and the variants of the showcase.
func newTheme(textures *engine.Textures, font text.Font, palette palette, loaded sprites) *theme {
	flat := ui.FlatTheme(textures, ui.FlatThemeOptions{
		Font:       font,
		Text:       palette.text,
		Disabled:   palette.muted,
		Background: palette.surface,
		Surface:    palette.card,
		Field:      palette.background,
		Border:     palette.edge,
		Accent:     palette.accent,
		Width:      1,
		Radius:     6,
	})
	box := func(fill, border draw.Color) ui.NineSlice {
		return ui.FlatBox(textures, ui.FlatBoxOptions{Fill: fill, Border: border, Width: 1, Radius: 6})
	}
	selected := flat.Button
	selected.Background.Normal = box(palette.accent, palette.accent)
	selected.Background.Hovered = box(palette.accent, palette.text)
	chip := ui.FlatBox(textures, ui.FlatBoxOptions{Fill: palette.accent, Radius: 4})

	return &theme{
		Theme:    flat,
		palette:  palette,
		title:    ui.LabelStyle{Font: font, Tint: palette.accent},
		muted:    ui.LabelStyle{Font: font, Tint: palette.muted},
		card:     ui.PanelStyle{Background: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: palette.card, Radius: 8}), Padding: geom.PadU(12.0)},
		chip:     ui.PanelStyle{Background: chip, Padding: geom.PadXY(10.0, 4)},
		tall:     ui.PanelStyle{Background: chip, Padding: geom.PadXY(10.0, 16)},
		selected: selected,
		kenney:   ui.PanelStyle{Background: loaded.panel, Tint: palette.edge, Padding: geom.PadU(20.0)},
		icon:     ui.ImageStyle{Tint: palette.accent, Filter: draw.FilterNearest},
	}
}
