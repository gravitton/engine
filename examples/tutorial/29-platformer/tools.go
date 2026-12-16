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
	box := ui.FlatBox(services.Textures, ui.FlatBoxOptions{Fill: draw.RGB(12, 12, 22), Border: blue, Width: 1})
	t := &tools{
		console: &debug.Console{Theme: ui.Theme{
			Label: ui.LabelStyle{Font: font, Tint: white},
			Panel: ui.PanelStyle{Background: box, Padding: geom.PadU(6.0)},
		}},
		overlay: &debug.Overlay{Font: font, Tint: muted},
	}
	services.Watchers.Add(t.overlay)

	return t
}
