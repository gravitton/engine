package ui

import (
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
)

// FlatThemeOptions are the font, the colors and the corners a flat theme is derived from.
type FlatThemeOptions struct {
	// Font is the font of every text, and the measure of every size: the paddings, the boxes, the
	// thumbs and the bars follow its line height, all of no size for the zero font.
	Font text.Font
	// Text is the color of the text of labels and of controls at rest.
	Text draw.Color
	// Disabled is the color of the text of a control disabled.
	Disabled draw.Color
	// Background is the fill of a panel.
	Background draw.Color
	// Surface is the fill of a control at rest.
	Surface draw.Color
	// Field is the fill of a text field, and of the track of a slider and a progress bar.
	Field draw.Color
	// Border is the border of a panel and of a control at rest.
	Border draw.Color
	// Accent is the color of a control under the pointer or pressed, of the mark of a checkbox, of
	// what a slider or a progress bar fills, of the caret and of the focus.
	Accent draw.Color
	// Width is the width of the borders in points; zero, or less, draws none.
	Width int
	// Radius is the radius of the corners of the controls in points, twice it that of a panel and
	// two more that of the focus; zero, or less, keeps them all square.
	Radius int
	// Chamfer cuts the corners of the controls straight across, at 45°, this many points along each
	// edge, in place of the radius, twice as many those of a panel and one more those of the focus;
	// zero, or less, leaves the corners to the radius.
	Chamfer int
	// Corners are the corners of every box rounded or cut, the others kept square; the zero value
	// has them all.
	Corners draw.Corners
}

// FlatTheme returns a theme of flat boxes of the options, every box rasterized once into a texture
// of its own: a control at rest of its surface and border, under the pointer of its surface a half
// of the way to the accent, pressed a quarter of the way, and disabled halfway to the background,
// its text in the disabled color; the scroll bar, the focus and the mark of the accent. It panics
// with engine.ErrInTick asked from a tick, as the textures it creates do.
func FlatTheme(textures *engine.Textures, options FlatThemeOptions) Theme {
	options.Width, options.Radius, options.Chamfer = max(options.Width, 0), max(options.Radius, 0), max(options.Chamfer, 0)
	control := FlatBoxOptions{Width: options.Width, Radius: options.Radius, Chamfer: options.Chamfer, Corners: options.Corners}
	box := func(fill, border draw.Color) NineSlice {
		control.Fill, control.Border = fill, border

		return FlatBox(textures, control)
	}
	panel := control
	panel.Fill, panel.Border = options.Background, options.Border
	panel.Radius, panel.Chamfer = 2*options.Radius, 2*options.Chamfer
	focus := control
	focus.Fill, focus.Border, focus.Width = draw.Transparent(), options.Accent, max(options.Width, 1)+1
	if options.Radius > 0 {
		focus.Radius += 2
	}
	if options.Chamfer > 0 {
		focus.Chamfer++
	}
	line := options.Font.LineHeight()
	unit := math.Round(line / 2)
	accent := box(options.Accent, options.Accent)
	disabled := box(options.Surface.Lerp(options.Background, 0.5), options.Border.Lerp(options.Background, 0.5))
	controls := States[NineSlice]{
		Normal:   box(options.Surface, options.Border),
		Hovered:  box(options.Surface.Lerp(options.Accent, 0.5), options.Accent),
		Pressed:  box(options.Surface.Lerp(options.Accent, 0.25), options.Accent),
		Disabled: disabled,
	}
	texts := States[draw.Color]{Normal: options.Text, Hovered: options.Text, Pressed: options.Text, Disabled: options.Disabled}
	field := box(options.Field, options.Border)

	return Theme{
		Label: LabelStyle{Font: options.Font, Tint: options.Text},
		Panel: PanelStyle{
			Background: FlatBox(textures, panel),
			Padding:    geom.PadU(line),
		},
		Button: ButtonStyle{Font: options.Font, Padding: geom.PadXY(line, unit), IconSize: line, Spacing: unit, Background: controls, Text: texts},
		Checkbox: CheckboxStyle{
			Font:    options.Font,
			Size:    line,
			Spacing: unit,
			Box:     controls,
			Mark:    States[NineSlice]{Normal: accent, Hovered: accent, Pressed: accent, Disabled: disabled},
			Text:    texts,
		},
		Slider: SliderStyle{
			Track:     field,
			Fill:      accent,
			Thumb:     States[NineSlice]{Normal: box(options.Text, options.Accent), Hovered: accent, Pressed: accent, Disabled: disabled},
			Thickness: math.Round(line / 3),
			ThumbSize: line,
		},
		ProgressBar: ProgressBarStyle{Track: field, Fill: accent, Thickness: unit},
		TextField: TextFieldStyle{
			Font:       options.Font,
			Padding:    geom.PadXY(unit, math.Round(line/4)),
			Background: States[NineSlice]{Normal: field, Hovered: field, Pressed: field, Disabled: disabled},
			Text:       texts,
			Caret:      options.Accent,
		},
		Scroll: ScrollStyle{Bar: field, Thumb: controls.Normal, Width: unit, Step: 3 * line},
		Focus: FocusStyle{
			Outline: FlatBox(textures, focus),
			Offset:  float64(focus.Width),
		},
	}
}
