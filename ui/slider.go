package ui

import (
	"math"

	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

// Slider is a value between a least and a most, a thumb along a track set by pressing and dragging
// it with the left button: along a horizontal slider from the left, up a vertical one from the
// bottom.
type Slider struct {
	// Value is the value of the slider, set by its presses and drags while it is not disabled.
	Value float64
	// Min is the value at the start of the track.
	Min float64
	// Max is the value at the end of the track.
	Max float64
	// Step is what the value is a whole number of from Min; zero leaves it continuous.
	Step float64
	// Axis is the axis the track lies along.
	Axis geom.Axis
	// Length is the length of the slider along its axis, in points.
	Length float64
	// Disabled is whether the slider ignores the pointer, leaving its events to the handlers
	// holding it, drawn in a state of its own.
	Disabled bool
	// OnChange is called with the press or the drag that changed the value; nil calls nothing.
	OnChange func(event *Event)
	// Style replaces the slider style of the theme where it is not nil.
	Style *SliderStyle
}

// Measure returns the length along the axis and the size of the thumb across it.
//
//engine:simulation
func (s *Slider) Measure(layout *Layout, _ geom.Size[float64]) geom.Size[float64] {
	return s.Axis.Size(s.Length, s.style(layout.Theme()).ThumbSize)
}

// Draw records the track along the bounds, the fill from its start to the value, and the thumb at
// the value as it looks in the state or disabled.
func (s *Slider) Draw(painter *Painter, bounds geom.Box[float64], state State) {
	if s.Disabled {
		state |= StateDisabled
	}

	style := s.style(painter.Theme())
	thumb := s.thumbAt(bounds, style.ThumbSize)
	track := geom.BoxFromCenter(bounds.Center(), s.Axis.Size(s.Axis.Along(bounds.Size()), style.Thickness))
	fill := geom.BoxFromMinMax(track.Min, geom.Pt(thumb.X, track.Max.Y))
	if s.Axis == geom.AxisVertical {
		fill = geom.BoxFromMinMax(geom.Pt(track.Min.X, thumb.Y), track.Max)
	}

	painter.NineSlice(style.Track, track, painter.Style(draw.Color{}))
	painter.NineSlice(style.Fill, fill, painter.Style(draw.Color{}))
	painter.NineSlice(style.Thumb.In(state), geom.BoxFromCenter(thumb, geom.SzU(style.ThumbSize)), painter.Style(draw.Color{}))
}

// Handle sets the value from where a press or a drag of the left button is, and steps it by the
// arrow keys of its axis pressed while it has the focus, the right and the up arrow toward Max,
// calls OnChange where that changed it, and stops every event of the left button and those keys,
// while the slider is not disabled; a disabled slider leaves its events to the handlers holding it.
//
//engine:simulation
func (s *Slider) Handle(event *Event) {
	if s.Disabled {
		return
	}

	if event.Kind == EventKey {
		s.pressKey(event)
		return
	}

	if event.Button != input.MouseButtonLeft {
		return
	}

	event.Stop()

	if event.Kind == EventPress || event.Kind == EventDrag {
		s.change(event, s.valueAt(event.Bounds, event.Cursor, s.style(event.Theme()).ThumbSize))
	}
}

// IsFocusable reports whether the slider takes the focus: while it is not disabled.
func (s *Slider) IsFocusable() bool {
	return !s.Disabled
}

// pressKey steps the value by the arrow key of the event, toward Max by the right and the up arrow,
// a step or a twentieth of the range without one, and stops the key; any other key it leaves.
//
//engine:simulation
func (s *Slider) pressKey(event *Event) {
	toward, away := input.KeyArrowRight, input.KeyArrowLeft
	if s.Axis == geom.AxisVertical {
		toward, away = input.KeyArrowUp, input.KeyArrowDown
	}

	if event.Key != toward && event.Key != away {
		return
	}

	event.Stop()

	step := s.Step
	if step <= 0 {
		step = (s.Max - s.Min) / 20
	}
	if event.Key == away {
		step = -step
	}

	s.change(event, min(max(s.Value+step, s.Min), s.Max))
}

// change sets the value and calls OnChange with the event, where the value is a new one.
//
//engine:simulation
func (s *Slider) change(event *Event, value float64) {
	if value == s.Value {
		return
	}

	s.Value = value

	if s.OnChange != nil {
		s.OnChange(event)
	}
}

// style returns the style of the slider, its own or the theme's.
//
//engine:simulation
func (s *Slider) style(theme *Theme) *SliderStyle {
	if s.Style != nil {
		return s.Style
	}

	return &theme.Slider
}

// thumbAt returns where the center of the thumb of the side is at the value, the thumb kept within
// the bounds.
func (s *Slider) thumbAt(bounds geom.Box[float64], thumb float64) geom.Point[float64] {
	travel := max(s.Axis.Along(bounds.Size())-thumb, 0)
	offset := float64(s.fraction()*travel) + thumb/2

	if s.Axis == geom.AxisVertical {
		return geom.Pt(bounds.Center().X, bounds.Max.Y-offset)
	}

	return geom.Pt(bounds.Min.X+offset, bounds.Center().Y)
}

// fraction returns how far the value lies from Min to Max, kept between nothing and the whole, and
// nothing where they are equal or the value is NaN.
func (s *Slider) fraction() float64 {
	if s.Max == s.Min || math.IsNaN(s.Value) {
		return 0
	}

	return min(max((s.Value-s.Min)/(s.Max-s.Min), 0), 1)
}

// valueAt returns the value of the thumb of the side centered at the point, kept between Min and
// Max and a whole number of steps from Min.
//
//engine:simulation
func (s *Slider) valueAt(bounds geom.Box[float64], point geom.Point[float64], thumb float64) float64 {
	travel := s.Axis.Along(bounds.Size()) - thumb
	if travel <= 0 {
		return s.Min
	}

	offset := point.X - bounds.Min.X - thumb/2
	if s.Axis == geom.AxisVertical {
		offset = bounds.Max.Y - point.Y - thumb/2
	}

	value := s.Min + float64(min(max(offset/travel, 0), 1)*(s.Max-s.Min))
	if s.Step > 0 {
		value = min(s.Min+float64(math.Round((value-s.Min)/s.Step)*s.Step), s.Max)
	}

	return value
}
