package ui

import (
	"math"

	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
)

// Theme is how each kind of widget looks where it has no style of its own, which FlatTheme derives
// from a font and a few colors. The zero theme draws no background and no text, since it has no
// font to draw with.
type Theme struct {
	// Label is the style of a label.
	Label LabelStyle
	// Panel is the style of a panel.
	Panel PanelStyle
	// Image is the style of an image.
	Image ImageStyle
	// Button is the style of a button.
	Button ButtonStyle
	// Checkbox is the style of a checkbox.
	Checkbox CheckboxStyle
	// Slider is the style of a slider.
	Slider SliderStyle
	// ProgressBar is the style of a progress bar.
	ProgressBar ProgressBarStyle
	// TextField is the style of a text field.
	TextField TextFieldStyle
	// Scroll is the style of a scroll.
	Scroll ScrollStyle
	// Focus is how the widget with the focus is marked.
	Focus FocusStyle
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

// ImageStyle is how an image looks.
type ImageStyle struct {
	// Tint multiplies the colors of the picture; the zero tint leaves them.
	Tint draw.Color
	// Filter is how the picture reads its texels where it is stretched: smooth by default, or each
	// texel whole for pixel art.
	Filter draw.Filter
}

// ButtonStyle is how a button looks, its background and its text in each state it is drawn in.
type ButtonStyle struct {
	// Font is the font of the text.
	Font text.Font
	// Padding is the space kept between the edges of the button and what it shows.
	Padding geom.Padding[float64]
	// IconSize is the side of the icon, in points.
	IconSize float64
	// Spacing is the space between the icon and the text.
	Spacing float64
	// Background is drawn over the bounds of the button; its normal insets are the least size of
	// the button.
	Background States[NineSlice]
	// Text is the color of the text, and the tint of the icon.
	Text States[draw.Color]
}

// CheckboxStyle is how a checkbox looks, its box, its mark and its text in each state the pointer
// leaves it in and disabled.
type CheckboxStyle struct {
	// Font is the font of the text.
	Font text.Font
	// Size is the side of the box, in points.
	Size float64
	// Spacing is the space between the box and the text.
	Spacing float64
	// Box is drawn over the box.
	Box States[NineSlice]
	// Mark is drawn over the box while the checkbox is checked.
	Mark States[NineSlice]
	// Text is the color of the text.
	Text States[draw.Color]
}

// SliderStyle is how a slider looks, its thumb in each state the pointer leaves it in and disabled.
type SliderStyle struct {
	// Track is drawn along the whole slider.
	Track NineSlice
	// Fill is drawn along the track from its start to the thumb.
	Fill NineSlice
	// Thumb is drawn over the thumb, which sits at the value.
	Thumb States[NineSlice]
	// Thickness is the thickness of the track across the slider, in points.
	Thickness float64
	// ThumbSize is the side of the thumb, and the thickness of the slider, in points.
	ThumbSize float64
}

// ProgressBarStyle is how a progress bar looks.
type ProgressBarStyle struct {
	// Track is drawn over the whole bar.
	Track NineSlice
	// Fill is drawn over the part of the bar the value fills.
	Fill NineSlice
	// Thickness is the thickness of the bar across its axis, in points.
	Thickness float64
}

// TextFieldStyle is how a text field or a text area looks, its background and its text in each
// state the pointer and the focus leave it in and disabled.
type TextFieldStyle struct {
	// Font is the font of the text.
	Font text.Font
	// Padding is the space kept between the edges of the field and its text.
	Padding geom.Padding[float64]
	// Background is drawn over the bounds of the field.
	Background States[NineSlice]
	// Text is the color of the text.
	Text States[draw.Color]
	// Caret is the color of the caret, drawn while the field has the focus.
	Caret draw.Color
}

// nearest returns the index of the byte of the rune of the line whose start lies nearest the
// offset, the length of the line for its end and for any offset past it.
//
//engine:simulation
func (s *TextFieldStyle) nearest(line string, offset float64) int {
	width := s.Font.Measure(line).Width
	if offset >= width {
		return len(line)
	}

	best, distance := 0, math.Abs(offset)
	for at := range line {
		if gap := math.Abs(offset - s.Font.Measure(line[:at]).Width); gap < distance {
			best, distance = at, gap
		}
	}

	if width-offset < distance {
		best = len(line)
	}

	return best
}

// ScrollStyle is how a scroll looks and how far its wheel moves it.
type ScrollStyle struct {
	// Bar is drawn along the edge the scroll keeps for it, while the child is longer than the
	// scroll.
	Bar NineSlice
	// Thumb is drawn over the part of the bar the scroll shows of the child.
	Thumb NineSlice
	// Width is the width of the bar, in points, kept beside the child whether it is drawn or not.
	Width float64
	// Step is how far a notch of the wheel scrolls, in points.
	Step float64
}

// FocusStyle is how the widget with the focus is marked: an outline drawn around it, above every
// widget.
type FocusStyle struct {
	// Outline is drawn over the bounds of the widget grown by the offset.
	Outline NineSlice
	// Offset is how far the outline lies outside the bounds of the widget, in points.
	Offset float64
}
