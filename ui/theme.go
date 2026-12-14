package ui

import (
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
)

// Theme is how each kind of widget looks where it has no style of its own. The zero theme draws no
// background and no text.
type Theme struct {
	// Label is the style of a label.
	Label LabelStyle
	// Panel is the style of a panel.
	Panel PanelStyle
	// Button is the style of a button.
	Button ButtonStyle
}

// LabelStyle is how a label looks.
type LabelStyle struct {
	// Font is the font of the text.
	Font text.Font
	// Tint is the color of the text.
	Tint draw.Color
}

// PanelStyle is how a panel looks.
type PanelStyle struct {
	// Background is drawn over the bounds of the panel.
	Background NineSlice
	// Tint multiplies the colors of the background.
	Tint draw.Color
	// Padding is the space kept between the edges of the panel and its child.
	Padding geom.Padding[float64]
}

// ButtonStyle is how a button looks, in each state it is drawn in.
type ButtonStyle struct {
	// Font is the font of the text.
	Font text.Font
	// Padding is the space kept between the edges of the button and its text.
	Padding geom.Padding[float64]
	// Background is drawn over the bounds of the button; its normal insets are the least size of
	// the button.
	Background States[NineSlice]
	// Text is the color of the text.
	Text States[draw.Color]
}
