package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/debug"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/text"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

// tools are the debug tools over the play, each on the key it takes by default: the console of its
// commands on the backquote, and the overlay of its frames and its bodies on F3.
type tools struct {
	console *debug.Console
	overlay *debug.Overlay
}

// newTools returns the tools drawn in the font, the frames watched by the overlay.
func newTools(services engine.Services, font text.Font) *tools {
	theme := ui.FlatTheme(services.Textures, ui.FlatThemeOptions{
		Font:       font,
		Text:       white,
		Background: draw.RGB(12, 12, 22),
		Border:     blue,
		Accent:     blue,
		Width:      1,
	})
	theme.Panel.Padding = geom.PadU(6.0)
	t := &tools{
		console: &debug.Console{Theme: theme},
		overlay: &debug.Overlay{Font: font, Tint: muted},
	}
	services.Watchers.Add(t.overlay)

	return t
}
