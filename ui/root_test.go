package ui_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/snapshot"
	"github.com/gravitton/engine/text"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var _ engine.Snapshotter = (*ui.Root)(nil)

func TestRoot_Tick(t *testing.T) {
	t.Run("lays out nothing without a child", func(t *testing.T) {
		g, root := start(t, func(*engine.Textures) ui.Widget {
			return nil
		})
		hovered := hovering(root)

		g.Click(input.MouseButtonLeft, geom.Pt(10.0, 10))
		assert.Nil(t, *hovered)
	})
	t.Run("enters the handler under the cursor and leaves it", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		g, root := start(t, centered(target))

		g.Input.Cursor = boundsOf(t, g, root, target).Center()
		g.Step(1)
		g.Input.Cursor = geom.Pt(1.0, 1)
		g.Step(1)
		assert.Equal(t, target.events, []string{"Enter None", "Leave None"})
	})
	t.Run("presses the handler under where the press went down, and releases and clicks it", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		g, root := start(t, centered(target))

		g.Click(input.MouseButtonRight, boundsOf(t, g, root, target).Center())
		assert.Equal(t, target.events, []string{"Enter None", "Press Right", "Release Right", "Click Right"})
	})
	t.Run("presses at where the button went down, though the cursor moved on in the same frame", func(t *testing.T) {
		first, second := &probe{size: geom.Sz(40.0, 20)}, &probe{size: geom.Sz(40.0, 20)}
		g, root := start(t, row(first, second))

		g.Step(1)
		g.Input.Cursor = boundsOf(t, g, root, first).Center()
		g.Step(1)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Input.Cursor = boundsOf(t, g, root, second).Center()
		g.Step(1)
		assert.Equal(t, first.events, []string{"Enter None", "Leave None", "Press Left"})
		assert.Equal(t, second.events, []string{"Enter None"})
	})
	t.Run("releases the handler pressed, and clicks none, where the button goes up over another", func(t *testing.T) {
		first, second := &probe{size: geom.Sz(40.0, 20)}, &probe{size: geom.Sz(40.0, 20)}
		g, root := start(t, row(first, second))

		g.Step(1)
		g.Drag(input.MouseButtonLeft, boundsOf(t, g, root, first).Center(), boundsOf(t, g, root, second).Center())
		assert.Equal(t, first.events, []string{"Enter None", "Press Left", "Leave None", "Drag Left", "Release Left"})
		assert.Equal(t, second.events, []string{"Enter None"})
	})
	t.Run("drags the handler pressed while the cursor moves with the button held, wherever it is", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		g, root := start(t, centered(target))

		g.Input.Cursor = boundsOf(t, g, root, target).Center()
		g.Step(1)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Step(1)
		g.Step(1)
		g.Input.Cursor = geom.Pt(1.0, 1)
		g.Step(1)
		assert.Equal(t, target.events, []string{"Enter None", "Press Left", "Leave None", "Drag Left"})
	})
	t.Run("releases the handler under the cursor where the button went down over none", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		g, root := start(t, centered(target))

		g.Step(1)
		g.Drag(input.MouseButtonLeft, geom.Pt(1.0, 1), boundsOf(t, g, root, target).Center())
		assert.Equal(t, target.events, []string{"Enter None", "Release Left"})
	})
	t.Run("drops the release of a handler no longer laid out", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		g, root := start(t, centered(target))

		g.Step(1)
		g.Input.Cursor = boundsOf(t, g, root, target).Center()
		g.Step(1)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Step(1)
		root.Child = nil
		g.Input.MouseButtons = input.Set[input.MouseButton]{}
		g.Step(1)
		assert.Equal(t, target.events, []string{"Enter None", "Press Left", "Leave None"})
	})
	t.Run("forgets a press whose button went up while the root did not tick", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		g, scene := startHost(t, centered(target))
		root := scene.root

		g.Input.Cursor = boundsOf(t, g, root, target).Center()
		g.Step(1)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Step(1)
		scene.paused = true
		g.Input.MouseButtons = input.Set[input.MouseButton]{}
		g.Step(1)
		scene.paused = false
		g.Step(2)
		assert.Equal(t, target.state, ui.StateHovered)
		assert.Equal(t, target.events, []string{"Enter None", "Press Left"})
	})
	t.Run("hands the events up the handlers holding the target until one stops them", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		var held []string
		holder := &ui.Listener{Child: target, OnEvent: func(event *ui.Event) {
			held = append(held, event.Kind.String())
		}}
		g, root := start(t, centered(holder))

		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, target).Center())
		target.stop = true
		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, target).Center())
		assert.Equal(t, held, []string{"Press", "Release", "Click"})
	})
	t.Run("hands an enter and a leave to their target alone", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		var held []string
		holder := &ui.Listener{Child: target, OnEvent: func(event *ui.Event) {
			held = append(held, event.Kind.String())
		}}
		g, root := start(t, centered(holder))

		g.Input.Cursor = boundsOf(t, g, root, target).Center()
		g.Step(1)
		g.Input.Cursor = geom.Pt(1.0, 1)
		g.Step(1)
		assert.Empty(t, held)
	})
	t.Run("hands the event its target, button and cursor", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		var events []ui.Event
		g, root := start(t, centered(target))
		root.Observe = func(event *ui.Event) {
			events = append(events, *event)
		}

		center := boundsOf(t, g, root, target).Center()
		g.Click(input.MouseButtonMiddle, center)
		assert.Length(t, events, 4)
		for _, event := range events[1:] {
			assert.Equal[ui.Widget](t, event.Target, target)
			assert.Equal(t, event.Button, input.MouseButtonMiddle)
			assert.Equal(t, event.Cursor, center)
		}
	})
	t.Run("hands the event the bounds of its target", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		var bounds []geom.Box[float64]
		g, root := start(t, centered(target))
		root.Observe = func(event *ui.Event) {
			bounds = append(bounds, event.Bounds)
		}

		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, target).Center())
		assert.Length(t, bounds, 4)
		for _, each := range bounds {
			assert.Equal(t, each, boundsOf(t, g, root, target))
		}
	})
	t.Run("observes every event once the handlers are done with it", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20), stop: true}
		var observed []string
		g, root := start(t, centered(target))
		root.Observe = func(event *ui.Event) {
			observed = append(observed, event.Kind.String()+" "+strconv.FormatBool(event.IsStopped()))
		}

		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, target).Center())
		g.Input.Cursor = geom.Pt(1.0, 1)
		g.Step(1)
		assert.Equal(t, observed, []string{"Enter true", "Press true", "Release true", "Click true", "Leave true"})
	})
	t.Run("gives no focus to a widget pressed, and takes it from the one with it", func(t *testing.T) {
		first, second := &ui.Button{Text: "One"}, &ui.Button{Text: "Two"}
		g, root := start(t, row(first, second))

		root.Focus(first)
		g.Step(1)
		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, second).Center())
		assert.Nil(t, root.Focused())
	})
	t.Run("takes the focus away by a press over a handler that takes none", func(t *testing.T) {
		button := &ui.Button{Text: "One"}
		panel := &ui.Panel{Child: &ui.Column{Children: []ui.Widget{button, &block{size: geom.Sz(40.0, 40)}}}}
		g, root := start(t, centered(panel))

		root.Focus(button)
		g.Step(1)
		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, panel).Max.AddXY(-2, -2))
		assert.Nil(t, root.Focused())
	})
	t.Run("tells the widgets the focus moved", func(t *testing.T) {
		first, second := &probeFocus{probe: probe{size: geom.Sz(40.0, 20)}}, &probeFocus{probe: probe{size: geom.Sz(40.0, 20)}}
		g, root := start(t, row(first, second))

		root.Focus(first)
		g.Step(1)
		root.Focus(second)
		g.Step(1)
		assert.Equal(t, first.events, []string{"Focus None", "Blur None"})
		assert.Equal(t, second.events, []string{"Focus None"})
	})
	t.Run("moves the focus by Tab in the order laid out, back with Shift, round the ends", func(t *testing.T) {
		buttons := []ui.Widget{&ui.Button{Text: "One"}, &ui.Button{Text: "Off", Disabled: true}, &ui.Button{Text: "Two"}}
		g, root := start(t, row(buttons...))

		g.Press(input.KeyTab)
		assert.Equal(t, root.Focused(), buttons[0])
		g.Press(input.KeyTab)
		assert.Equal(t, root.Focused(), buttons[2])
		g.Press(input.KeyTab)
		assert.Equal(t, root.Focused(), buttons[0])
		g.Input.Keys = input.SetOf(input.KeyShiftLeft)
		g.Press(input.KeyTab)
		assert.Equal(t, root.Focused(), buttons[2])
	})
	t.Run("gives the focus to no widget that is focusable but no handler", func(t *testing.T) {
		g, root := start(t, centered(&unhandled{block: block{size: geom.Sz(40.0, 20)}}))

		g.Press(input.KeyTab)
		assert.Nil(t, root.Focused())
	})
	t.Run("gives the focus to none by Tab where no widget takes it", func(t *testing.T) {
		g, root := start(t, row(&ui.Button{Text: "Off", Disabled: true}, &ui.Label{Text: "Text"}))

		g.Press(input.KeyTab)
		assert.Nil(t, root.Focused())
	})
	t.Run("gives no focus by the keys on an unfocusable root, nor hands them the keys", func(t *testing.T) {
		target := &probeFocus{probe: probe{size: geom.Sz(40.0, 20)}}
		g, root := start(t, centered(target))
		root.Unfocusable = true

		g.Press(input.KeyTab)
		g.Press(input.KeyArrowDown)
		assert.Nil(t, root.Focused())
		assert.Empty(t, target.events)
	})
	t.Run("gives no focus by Focus on an unfocusable root", func(t *testing.T) {
		button := &ui.Button{Text: "One"}
		g, root := start(t, centered(button))
		root.Unfocusable = true

		root.Focus(button)
		g.Step(1)
		assert.Nil(t, root.Focused())
		assert.True(t, root.Claim(input.State{}).IsEmpty())
	})
	t.Run("moves the focus back by Shift and Tab from none to the last", func(t *testing.T) {
		buttons := []ui.Widget{&ui.Button{Text: "One"}, &ui.Button{Text: "Two"}}
		g, root := start(t, row(buttons...))

		g.Input.Keys = input.SetOf(input.KeyShiftRight)
		g.Press(input.KeyTab)
		assert.Equal(t, root.Focused(), buttons[1])
	})
	t.Run("moves the focus by an arrow to the nearest widget that way", func(t *testing.T) {
		buttons := []ui.Widget{&ui.Button{Text: "A"}, &ui.Button{Text: "B"}, &ui.Button{Text: "C"}, &ui.Button{Text: "D"}}
		g, root := start(t, centered(&ui.Grid{Children: buttons, Columns: 2, Spacing: 10}))

		g.Press(input.KeyArrowRight)
		assert.Equal(t, root.Focused(), buttons[0])
		g.Press(input.KeyArrowRight)
		assert.Equal(t, root.Focused(), buttons[1])
		g.Press(input.KeyArrowDown)
		assert.Equal(t, root.Focused(), buttons[3])
		g.Press(input.KeyArrowLeft)
		assert.Equal(t, root.Focused(), buttons[2])
		g.Press(input.KeyArrowUp)
		assert.Equal(t, root.Focused(), buttons[0])
		g.Press(input.KeyArrowUp)
		assert.Equal(t, root.Focused(), buttons[0])
	})
	t.Run("moves the focus by the directional pad of any gamepad, as by the arrows", func(t *testing.T) {
		buttons := []ui.Widget{&ui.Button{Text: "A"}, &ui.Button{Text: "B"}, &ui.Button{Text: "C"}, &ui.Button{Text: "D"}}
		g, root := start(t, centered(&ui.Grid{Children: buttons, Columns: 2, Spacing: 10}))

		g.PressGamepadButton(2, input.GamepadButtonDpadRight)
		g.PressGamepadButton(2, input.GamepadButtonDpadRight)
		assert.Equal(t, root.Focused(), buttons[1])
		g.PressGamepadButton(0, input.GamepadButtonDpadDown)
		assert.Equal(t, root.Focused(), buttons[3])
		g.PressGamepadButton(0, input.GamepadButtonDpadLeft)
		g.PressGamepadButton(0, input.GamepadButtonDpadUp)
		assert.Equal(t, root.Focused(), buttons[0])
	})
	t.Run("moves the focus by the left stick of any gamepad, as by the arrows", func(t *testing.T) {
		buttons := []ui.Widget{&ui.Button{Text: "A"}, &ui.Button{Text: "B"}, &ui.Button{Text: "C"}}
		g, root := start(t, centered(&ui.Column{Children: buttons}))

		root.Focus(buttons[0])
		g.Step(1)
		pad := &g.Input.Gamepads[1]
		pad.Connected = true
		pad.Axes[input.GamepadAxisLeftY] = 0.9
		g.Step(1)
		pad.Axes[input.GamepadAxisLeftY] = 0
		g.Step(1)
		assert.Equal(t, root.Focused(), buttons[1])
	})
	t.Run("moves no focus by the right stick", func(t *testing.T) {
		buttons := []ui.Widget{&ui.Button{Text: "A"}, &ui.Button{Text: "B"}}
		g, root := start(t, centered(&ui.Column{Children: buttons}))

		root.Focus(buttons[0])
		g.Step(1)
		pad := &g.Input.Gamepads[0]
		pad.Connected = true
		pad.Axes[input.GamepadAxisRightY] = 0.9
		g.Step(2)
		assert.Equal(t, root.Focused(), buttons[0])
	})
	t.Run("repeats a push of the left stick held as the arrow it stands for", func(t *testing.T) {
		buttons := []ui.Widget{&ui.Button{Text: "A"}, &ui.Button{Text: "B"}, &ui.Button{Text: "C"}, &ui.Button{Text: "D"}}
		g, root := start(t, centered(&ui.Column{Children: buttons}))

		root.Focus(buttons[0])
		g.Step(1)
		pad := &g.Input.Gamepads[0]
		pad.Connected = true
		pad.Axes[input.GamepadAxisLeftY] = 0.9
		g.Step(28)
		pad.Axes[input.GamepadAxisLeftY] = 0
		g.Step(10)
		assert.Equal(t, root.Focused(), buttons[3])
	})
	t.Run("presses the widget with the focus by the south button of a gamepad, as by Enter", func(t *testing.T) {
		clicks := 0
		button := &ui.Button{Text: "Go", OnClick: func(*ui.Event) {
			clicks++
		}}
		g, root := start(t, centered(button))

		root.Focus(button)
		g.Step(1)
		g.PressGamepadButton(1, input.GamepadButtonSouth)
		g.PressGamepadButton(1, input.GamepadButtonEast)
		assert.Equal(t, clicks, 1)
	})
	t.Run("hands the keys to the widget with the focus and up the handlers holding it", func(t *testing.T) {
		target := &probeFocus{probe: probe{size: geom.Sz(40.0, 20)}}
		var keys []input.Key
		holder := &ui.Listener{Child: target, OnEvent: func(event *ui.Event) {
			keys = append(keys, event.Key)
		}}
		g, root := start(t, centered(holder))

		root.Focus(target)
		g.Step(1)
		g.Press(input.KeyA)
		assert.Equal(t, keys, []input.Key{input.KeyA})
	})
	t.Run("moves no focus by a key the widget with it stops", func(t *testing.T) {
		target := &probeFocus{probe: probe{size: geom.Sz(40.0, 20), stop: true}}
		g, root := start(t, row(target, &ui.Button{Text: "Two"}))

		root.Focus(target)
		g.Step(1)
		g.Press(input.KeyTab)
		assert.Equal[ui.Widget](t, root.Focused(), target)
	})
	t.Run("repeats a key held past a delay, and after every interval, as repeats", func(t *testing.T) {
		target := &probeFocus{probe: probe{size: geom.Sz(40.0, 20)}}
		var repeats []bool
		holder := &ui.Listener{Child: target, OnEvent: func(event *ui.Event) {
			repeats = append(repeats, event.Repeat)
		}}
		g, root := start(t, centered(holder))

		root.Focus(target)
		g.Step(1)
		g.Hold(input.KeyBackspace, 31)
		g.Step(10)
		assert.Equal(t, repeats, []bool{false, true, true, true})
	})
	t.Run("repeats no key let go before the delay", func(t *testing.T) {
		target := &probeFocus{probe: probe{size: geom.Sz(40.0, 20)}}
		var keys []input.Key
		holder := &ui.Listener{Child: target, OnEvent: func(event *ui.Event) {
			keys = append(keys, event.Key)
		}}
		g, root := start(t, centered(holder))

		root.Focus(target)
		g.Step(1)
		g.Hold(input.KeyBackspace, 24)
		g.Step(30)
		assert.Equal(t, keys, []input.Key{input.KeyBackspace})
	})
	t.Run("repeats the last key pressed, kept by a modifier pressed under it", func(t *testing.T) {
		target := &probeFocus{probe: probe{size: geom.Sz(40.0, 20)}}
		var keys []input.Key
		holder := &ui.Listener{Child: target, OnEvent: func(event *ui.Event) {
			keys = append(keys, event.Key)
		}}
		g, root := start(t, centered(holder))

		root.Focus(target)
		g.Step(1)
		g.Input.Keys = input.SetOf(input.KeyA)
		g.Step(5)
		g.Input.Keys = input.SetOf(input.KeyA, input.KeyB)
		g.Step(5)
		g.Input.Keys = input.SetOf(input.KeyA, input.KeyB, input.KeyShiftLeft)
		g.Step(20)
		g.Input.Keys = input.Set[input.Key]{}
		g.Step(1)
		assert.Equal(t, keys, []input.Key{input.KeyA, input.KeyB, input.KeyShiftLeft, input.KeyB})
	})
	t.Run("repeats a button of a gamepad held as the key it stands for", func(t *testing.T) {
		buttons := []ui.Widget{&ui.Button{Text: "A"}, &ui.Button{Text: "B"}, &ui.Button{Text: "C"}, &ui.Button{Text: "D"}}
		g, root := start(t, centered(&ui.Column{Children: buttons}))

		root.Focus(buttons[0])
		g.Step(1)
		pad := &g.Input.Gamepads[1]
		pad.Connected = true
		pad.Buttons = input.SetOf(input.GamepadButtonDpadDown)
		g.Step(28)
		pad.Buttons = input.Set[input.GamepadButton]{}
		g.Step(10)
		assert.Equal(t, root.Focused(), buttons[3])
	})
	t.Run("activates nothing by a key repeated", func(t *testing.T) {
		clicks := 0
		button := &ui.Button{Text: "Go", OnClick: func(*ui.Event) {
			clicks++
		}}
		g, root := start(t, centered(button))

		root.Focus(button)
		g.Step(1)
		g.Hold(input.KeyEnter, 40)
		assert.Equal(t, clicks, 1)
	})
	t.Run("repeats no key into a widget given the focus by the one it pressed", func(t *testing.T) {
		area := &ui.TextArea{Size: geom.Sz(100.0, 40)}
		var root *ui.Root
		button := &ui.Button{Text: "Go", OnClick: func(*ui.Event) {
			root.Focus(area)
		}}
		g, root := start(t, row(button, area))

		root.Focus(button)
		g.Step(1)
		g.Hold(input.KeyEnter, 40)
		assert.Equal[ui.Widget](t, root.Focused(), area)
		assert.Equal(t, area.Text, "")
	})
	t.Run("repeats no key held once a press moves the focus", func(t *testing.T) {
		field := &ui.TextField{Text: "abcdef", Width: 100}
		g, root := start(t, centered(field))

		root.Focus(field)
		g.Step(1)
		g.Input.Keys = input.SetOf(input.KeyEnd)
		g.Step(1)
		g.Input.Keys = input.SetOf(input.KeyBackspace)
		g.Step(10)
		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, field).Center())
		g.Step(30)
		assert.Equal(t, field.Text, "abcde")
	})
	t.Run("takes the focus from a widget no longer laid out", func(t *testing.T) {
		button := &ui.Button{Text: "One"}
		g, root := start(t, centered(button))

		root.Focus(button)
		g.Step(1)
		root.Child = nil
		g.Step(1)
		assert.Nil(t, root.Focused())
	})
	t.Run("takes the focus from a widget disabled, and the keyboard with it", func(t *testing.T) {
		button := &ui.Button{Text: "One"}
		g, root := start(t, centered(button))

		root.Focus(button)
		g.Step(1)
		button.Disabled = true
		g.Step(1)
		assert.Nil(t, root.Focused())
		assert.True(t, root.Claim(input.State{}).IsEmpty())
	})
	t.Run("allocates nothing to lay out, hand the events to and draw a tree of every kind", func(t *testing.T) {
		area := &ui.TextArea{Text: "One line\nand another wrapped past the width of the area", Size: geom.Sz(80.0, 30)}
		scroll := &ui.Scroll{Child: &ui.Label{Text: "A label wrapped in a scroll, longer than it", Wrap: true}, Size: geom.Sz(60.0, 20)}
		tree := &ui.Column{Children: []ui.Widget{
			&ui.Row{Children: []ui.Widget{&ui.Button{Text: "Go"}, &ui.Checkbox{Text: "On"}, &ui.Expanded{Child: &ui.Spacer{}}}},
			&ui.Grid{Children: []ui.Widget{&ui.Slider{Max: 1, Length: 40}, &ui.ProgressBar{Value: 0.5, Length: 40}}, Columns: 2},
			&ui.Stack{Children: []ui.Widget{&ui.Panel{Child: &ui.Label{Text: "Shown"}}, &ui.Label{Text: "Hidden"}}},
			&ui.Overlay{Children: []ui.Widget{&ui.Sized{Size: geom.Sz(40.0, 10)}, &ui.Anchor{Child: &ui.Label{Text: "Over"}}}},
			&ui.Listener{Child: scroll},
			&ui.TextField{Text: "Name", Width: 60},
			area,
		}}
		g, root := start(t, centered(tree))

		root.Focus(area)
		center := boundsOf(t, g, root, scroll).Center()
		g.Scroll(-1, center)
		g.Press(input.KeyArrowDown)
		assert.Allocates(t, func() {
			g.Scroll(-1, center)
			g.Press(input.KeyArrowDown)
		}, 0)
	})
	t.Run("allocates nothing to click a button", func(t *testing.T) {
		button := &ui.Button{Text: "Go"}
		g, root := start(t, centered(button))

		center := boundsOf(t, g, root, button).Center()
		g.Click(input.MouseButtonLeft, center)
		assert.Allocates(t, func() {
			g.Click(input.MouseButtonLeft, center)
		}, 0)
	})
	t.Run("allocates nothing to move the focus by an arrow", func(t *testing.T) {
		buttons := []ui.Widget{&ui.Button{Text: "A"}, &ui.Button{Text: "B"}}
		g, root := start(t, row(buttons...))

		root.Focus(buttons[0])
		g.Press(input.KeyArrowRight)
		g.Press(input.KeyArrowLeft)
		assert.Allocates(t, func() {
			g.Press(input.KeyArrowRight)
			g.Press(input.KeyArrowLeft)
		}, 0)
	})
}

func TestRoot_Arrange(t *testing.T) {
	t.Run("lays the tree out over the screen and hands out no event", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		root := &ui.Root{Child: &ui.Anchor{Child: target}}

		root.Arrange(geom.Sz(100, 60))
		bounds, laid := root.Bounds(target)
		assert.True(t, laid)
		assert.Equal(t, bounds, geom.Bx(geom.Pt(30.0, 20), geom.Pt(70.0, 40)))
		assert.Empty(t, target.events)
	})
	t.Run("lays out nothing in place of the child taken away", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		root := &ui.Root{Child: target}
		root.Arrange(geom.Sz(100, 60))

		root.Child = nil
		root.Arrange(geom.Sz(100, 60))
		_, laid := root.Bounds(target)
		assert.False(t, laid)
	})
}

func TestRoot_Claim(t *testing.T) {
	t.Run("claims the mouse over a handler", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		g, root := start(t, centered(target))

		g.Step(1)
		state := input.State{Mouse: input.Mouse{Cursor: boundsOf(t, g, root, target).Center()}}
		assert.Equal(t, root.Claim(state), input.SetOf(input.DeviceMouse))
	})
	t.Run("claims the keyboard and the gamepads while a widget has the focus", func(t *testing.T) {
		button := &ui.Button{Text: "One"}
		g, root := start(t, centered(button))

		root.Focus(button)
		g.Step(1)
		assert.Equal(t, root.Claim(input.State{Mouse: input.Mouse{Cursor: geom.Pt(1.0, 1)}}), input.SetOf(input.DeviceKeyboard, input.DeviceGamepad))
	})
	t.Run("claims nothing beside the handlers", func(t *testing.T) {
		g, root := start(t, centered(&probe{size: geom.Sz(40.0, 20)}))

		g.Step(1)
		assert.True(t, root.Claim(input.State{Mouse: input.Mouse{Cursor: geom.Pt(1.0, 1)}}).IsEmpty())
	})
	t.Run("claims the mouse while a button pressed on a handler is held beside it", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		g, root := start(t, centered(target))

		g.Input.Cursor = boundsOf(t, g, root, target).Center()
		g.Step(1)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Step(1)
		held := input.Mouse{Buttons: input.Buttons[input.MouseButton]{Held: input.SetOf(input.MouseButtonLeft)}, Cursor: geom.Pt(1.0, 1)}
		assert.Equal(t, root.Claim(input.State{Mouse: held}), input.SetOf(input.DeviceMouse))
		assert.True(t, root.Claim(input.State{Mouse: input.Mouse{Cursor: geom.Pt(1.0, 1)}}).IsEmpty())
	})
}

func TestRoot_Leave(t *testing.T) {
	target := &probeFocus{probe: probe{size: geom.Sz(40.0, 20)}}
	g, scene := startHost(t, centered(target))
	root := scene.root
	root.Focus(target)
	g.Input.Cursor = boundsOf(t, g, root, target).Center()
	g.Step(1)
	g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
	g.Step(1)
	root.Focus(target)
	g.Step(1)

	scene.leave = true
	g.Step(1)
	assert.Equal(t, target.events, []string{"Focus None", "Enter None", "Press Left", "Blur None", "Focus None", "Leave None", "Blur None"})
	assert.Nil(t, root.Focused())
	assert.Equal(t, target.state, ui.State(0))
}

func TestRoot_Focus(t *testing.T) {
	t.Run("gives the widget the focus from the next tick on", func(t *testing.T) {
		button := &ui.Button{Text: "One"}
		g, root := start(t, centered(button))

		root.Focus(button)
		g.Step(1)
		assert.Equal[ui.Widget](t, root.Focused(), button)
	})
	t.Run("takes the focus from every widget by nil", func(t *testing.T) {
		button := &ui.Button{Text: "One"}
		g, root := start(t, centered(button))

		root.Focus(button)
		g.Step(1)
		root.Focus(nil)
		g.Step(1)
		assert.Nil(t, root.Focused())
	})
	t.Run("scrolls the scroll holding the widget to show it", func(t *testing.T) {
		scroll, buttons := listOf(8)
		g, root := start(t, centered(scroll))
		last := buttons[7]

		root.Focus(last)
		g.Step(2)
		assert.True(t, boundsOf(t, g, root, scroll).ContainsBox(boundsOf(t, g, root, last)))
	})
	t.Run("gives no focus to a widget that takes none", func(t *testing.T) {
		button := &ui.Button{Text: "Off", Disabled: true}
		g, root := start(t, centered(button))

		root.Focus(button)
		g.Step(1)
		assert.Nil(t, root.Focused())
	})
}

func TestRoot_Focused(t *testing.T) {
	g, root := start(t, centered(&ui.Button{Text: "One"}))

	g.Step(1)
	assert.Nil(t, root.Focused())
}

func TestRoot_Bounds(t *testing.T) {
	t.Run("the bounds the last tick gave the widget", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		g, root := start(t, centered(target))

		g.Step(1)
		bounds, ok := root.Bounds(target)
		assert.True(t, ok)
		assert.Equal(t, bounds, geom.BoxFromMin(geom.Pt(300.0, 170), geom.Sz(40.0, 20)))
	})
	t.Run("false for a widget not laid out", func(t *testing.T) {
		g, root := start(t, centered(&probe{}))

		g.Step(1)
		_, ok := root.Bounds(&probe{})
		assert.False(t, ok)
	})
}

func TestRoot_Draw(t *testing.T) {
	t.Run("draws each widget in its bounds, after the one holding it", func(t *testing.T) {
		var order []string
		inner := &probe{size: geom.Sz(40.0, 20), name: "inner", order: &order}
		outer := &holder{probe: probe{name: "outer", order: &order}, child: inner}
		g, root := start(t, centered(outer))

		g.Step(1)
		assert.Equal(t, order, []string{"outer", "inner"})
		assert.Equal(t, inner.bounds, boundsOf(t, g, root, inner))
	})
	t.Run("gives the widgets the alpha of the frame", func(t *testing.T) {
		moving := &probe{size: geom.Sz(40.0, 20)}
		g, root := start(t, centered(moving))
		g.Step(1)

		root.Draw(&enginetest.Target{}, 0.25)
		assert.Equal(t, moving.alpha, 0.25)
	})
	t.Run("draws the backdrop over the whole screen under the tree, at the order of the root", func(t *testing.T) {
		g, root := start(t, centered(&probe{size: geom.Sz(40.0, 20)}))
		root.Backdrop, root.Order = draw.NRGBA(0, 0, 0, 128), 3

		g.Step(1)
		backdrop := g.Commands()[0]
		assert.Equal(t, backdrop.Sprite, draw.UnitSprite())
		assert.Equal(t, backdrop.Style, draw.Style{Order: 3, Tint: draw.NRGBA(0, 0, 0, 128)})
		assert.Equal(t, backdrop.Transform, geom.BoxFromSize(g.Input.Screen.Float()).Matrix().Cast[float32]())
	})
	t.Run("draws no backdrop of a root of no child", func(t *testing.T) {
		g, root := start(t, func(*engine.Textures) ui.Widget {
			return nil
		})
		root.Backdrop = draw.NRGBA(0, 0, 0, 128)

		g.Step(1)
		assert.Empty(t, g.Commands())
	})
	t.Run("draws no backdrop of the zero color", func(t *testing.T) {
		g, _ := start(t, centered(&probe{size: geom.Sz(40.0, 20)}))

		g.Step(1)
		assert.Empty(t, g.Commands())
	})
	t.Run("draws a widget in the state the pointer leaves it in", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		g, root := start(t, centered(target))

		g.Step(1)
		assert.Equal(t, target.state, ui.State(0))
		g.Input.Cursor = boundsOf(t, g, root, target).Center()
		g.Step(1)
		assert.Equal(t, target.state, ui.StateHovered)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Step(1)
		assert.Equal(t, target.state, ui.StateHovered|ui.StatePressed)
		g.Input.Cursor = geom.Pt(1.0, 1)
		g.Step(1)
		assert.Equal(t, target.state, ui.State(0))
	})
	t.Run("draws the widget with the focus focused", func(t *testing.T) {
		target := &probeFocus{probe: probe{size: geom.Sz(40.0, 20)}}
		g, root := start(t, centered(target))

		root.Focus(target)
		g.Step(1)
		assert.Equal(t, target.state, ui.StateFocused)
	})
	t.Run("draws a widget pressed with the left button alone", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		g, root := start(t, centered(target))

		g.Input.Cursor = boundsOf(t, g, root, target).Center()
		g.Input.MouseButtons = input.SetOf(input.MouseButtonRight)
		g.Step(2)
		assert.Equal(t, target.state, ui.StateHovered)
	})
	t.Run("draws the focus outline around the widget with the focus, above every widget", func(t *testing.T) {
		button := &ui.Button{Text: "One"}
		g, root := start(t, centered(button))

		root.Focus(button)
		g.Step(1)
		bounds := boundsOf(t, g, root, button)
		outline := bounds.Outset(geom.PadU(3.0))
		picture := g.Capture()
		assert.Equal(t, picture.RGBAAt(int(outline.Min.X), int(outline.Center().Y)), opaque(outlineColor))
		assert.Equal(t, picture.RGBAAt(int(bounds.Min.X)+2, int(bounds.Min.Y)+2), opaque(draw.RGB(50, 50, 50)))
	})
	t.Run("draws in the order of the root", func(t *testing.T) {
		g, root := start(t, centered(&ui.Label{Text: "Hi"}))
		root.Order = 7

		g.Step(1)
		assert.NotEmpty(t, g.Commands())
		for _, command := range g.Commands() {
			assert.Equal(t, command.Style.Order, int32(7))
		}
	})
}

func TestRoot_Snapshot(t *testing.T) {
	t.Run("repeats a key held in the ticks run again from the history as it did live", func(t *testing.T) {
		var texts []string
		for _, config := range []engine.Config{{}, {History: time.Second, CheckHistory: true}} {
			field := &ui.TextField{Text: strings.Repeat("a", 40), Width: 100}
			scene := &rewound{root: &ui.Root{Child: &ui.Anchor{Child: field}}, field: field}
			scene.root.Focus(field)
			g := enginetest.Start(t, config, func(services engine.Services) (engine.Scene, error) {
				scene.root.Theme = newTheme(services.Textures)
				return scene, nil
			})
			g.Press(input.KeyEnd)
			g.Hold(input.KeyBackspace, 50)
			g.Step(30)
			texts = append(texts, field.Text)
		}
		assert.Equal(t, texts[1], texts[0])
		assert.Less(t, len(texts[0]), 39)
	})
	t.Run("leaves the root as a game run on does, once restored and run again", func(t *testing.T) {
		enginetest.CheckRewind(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
			field := &ui.TextField{Text: "abc", Width: 100}
			scene := &rewound{root: &ui.Root{Child: &ui.Anchor{Child: field}, Theme: newTheme(services.Textures)}, field: field}
			scene.root.Focus(field)

			return scene, nil
		}, func(g *enginetest.Game) {
			g.Press(input.KeyBackspace)
			g.Step(3)
		})
	})
	t.Run("gives the focus back to the widget laid out where it had it", func(t *testing.T) {
		first, second := &ui.Button{Text: "One"}, &ui.Button{Text: "Two"}
		g, root := start(t, row(first, second))
		root.Focus(first)
		g.Step(1)
		capture := captureOf(root)

		root.Focus(second)
		g.Step(1)
		restore(t, capture, root)
		assert.Equal[ui.Widget](t, root.Focused(), first)
	})
	t.Run("gives the focus to none for a widget the last tick did not lay out", func(t *testing.T) {
		button := &ui.Button{Text: "One"}
		later := &ui.Row{}
		g, root := start(t, centered(later))
		g.Step(1)
		root.Focus(button)
		capture := captureOf(root)

		later.Children = []ui.Widget{button}
		g.Step(1)
		restore(t, capture, root)
		assert.Nil(t, root.Focused())
	})
	t.Run("presses again the widget laid out where it was pressed", func(t *testing.T) {
		target := &probe{size: geom.Sz(40.0, 20)}
		g, root := start(t, centered(target))
		g.Input.Cursor = boundsOf(t, g, root, target).Center()
		g.Step(1)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Step(1)
		capture := captureOf(root)

		g.Input.MouseButtons = input.Set[input.MouseButton]{}
		g.Step(1)
		restore(t, capture, root)
		held := input.State{Mouse: input.Mouse{Cursor: geom.Pt(1.0, 1), Held: input.SetOf(input.MouseButtonLeft)}}
		assert.True(t, root.Claim(held).Contains(input.DeviceMouse))
	})
	t.Run("passes the state of every widget of the tree, in the order held", func(t *testing.T) {
		field, slider, box, label := &ui.TextField{Text: "one"}, &ui.Slider{Max: 1, Value: 0.5}, &ui.Checkbox{Checked: true}, &ui.Label{Text: "two"}
		g, root := start(t, centered(&ui.Column{Children: []ui.Widget{field, slider, box, label}}))
		g.Step(1)
		capture := captureOf(root)

		field.Text, slider.Value, box.Checked, label.Text = "", 0, false, ""
		restore(t, capture, root)
		assert.Equal(t, field.Text, "one")
		assert.Equal(t, slider.Value, 0.5)
		assert.True(t, box.Checked)
		assert.Equal(t, label.Text, "two")
	})
	t.Run("passes no widget of no tree", func(t *testing.T) {
		restore(t, captureOf(&ui.Root{}), &ui.Root{})
	})
	t.Run("passes the widgets of the tree before it is laid out", func(t *testing.T) {
		slider := &ui.Slider{Max: 1, Value: 0.5}
		root := &ui.Root{Child: &ui.Anchor{Child: slider}}
		capture := captureOf(root)

		slider.Value = 1
		restore(t, capture, root)
		assert.Equal(t, slider.Value, 0.5)
	})
	t.Run("leaves the widgets of a tree of another shape as they are, and restores the state after it", func(t *testing.T) {
		first, second := &ui.Slider{Max: 1, Value: 0.5}, &ui.Slider{Max: 1, Value: 0.25}
		column := &ui.Column{Children: []ui.Widget{first, second}}
		g, root := start(t, centered(column))
		g.Step(1)
		capture := &snapshot.Capture{}
		captured := snapshot.CaptureTo(capture)
		root.Snapshot(captured.Visit)
		after := 7
		captured.Visit(&after)

		box := &ui.Checkbox{}
		column.Children = []ui.Widget{first, box}
		g.Step(1)
		first.Value, box.Checked, after = 0, true, 0
		restored := snapshot.RestoreFrom(capture)
		root.Snapshot(restored.Visit)
		restored.Visit(&after)
		assert.NoError(t, restored.Err())
		assert.Equal(t, first.Value, 0.0)
		assert.True(t, box.Checked)
		assert.Equal(t, after, 7)
	})
	t.Run("leaves the widgets of a tree that holds the same values otherwise as they are", func(t *testing.T) {
		label := &ui.Label{Text: "one"}
		root := &ui.Root{Child: &ui.Anchor{Child: label}}
		capture := captureOf(root)

		root.Child = &ui.Anchor{Child: &ui.Sized{Child: label}}
		label.Text = "two"
		restore(t, capture, root)
		assert.Equal(t, label.Text, "two")
	})
	t.Run("passes the widgets of a copy of a root snapshotted before", func(t *testing.T) {
		slider := &ui.Slider{Max: 1, Value: 0.5}
		root := ui.Root{Child: &ui.Anchor{Child: slider}}
		captureOf(&root)
		copied := root
		capture := captureOf(&copied)

		slider.Value = 1
		restore(t, capture, &copied)
		assert.Equal(t, slider.Value, 0.5)
	})
	t.Run("allocates nothing through visitors bound once", func(t *testing.T) {
		field := &ui.TextField{Text: "one"}
		g, root := start(t, centered(&ui.Column{Children: []ui.Widget{field, &ui.Slider{Max: 1}, &ui.Label{Text: "two"}}}))
		root.Focus(field)
		g.Step(1)
		capture := captureOf(root)
		var captured, restored snapshot.Stream
		capturing, restoring := captured.Visit, restored.Visit

		assert.Allocates(t, func() {
			captured = snapshot.CaptureTo(capture)
			root.Snapshot(capturing)
			restored = snapshot.RestoreFrom(capture)
			root.Snapshot(restoring)
		}, 0)
	})
}

// restore puts the capture back into the value, failing the test where it holds other state.
func restore(t *testing.T, capture *snapshot.Capture, value engine.Snapshotter) {
	t.Helper()
	stream := snapshot.RestoreFrom(capture)
	value.Snapshot(stream.Visit)
	assert.NoError(t, stream.Err())
}

// childrenOf returns the children the container passes, in the order passed.
func childrenOf(container ui.Container) []ui.Widget {
	var children []ui.Widget
	container.VisitChildren(func(widget ui.Widget) {
		children = append(children, widget)
	})

	return children
}

// host is a scene of a root, whose tick the test may pause, or have the root left and then pause.
type host struct {
	root   *ui.Root
	paused bool
	leave  bool
}

func (h *host) Tick(context *engine.Context) {
	if h.leave {
		h.root.Leave(context)
		h.paused, h.leave = true, false
	}
	if h.paused {
		return
	}

	h.root.Tick(context)
}

func (h *host) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(background)
	h.root.Draw(screen, alpha)
}

// rewound is a scene of a root over a text field, whose state it passes the stream.
type rewound struct {
	root  *ui.Root
	field *ui.TextField
}

func (r *rewound) Snapshot(visit func(pointer any)) {
	r.root.Snapshot(visit)
}

func (r *rewound) Tick(context *engine.Context) {
	r.root.Tick(context)
}

func (r *rewound) Draw(screen *engine.Screen, alpha float64) {
	r.root.Draw(screen, alpha)
}

// probe is a handler of a fixed size that keeps the events, the state and the bounds it is given.
type probe struct {
	size      geom.Size[float64]
	stop      bool
	name      string
	order     *[]string
	events    []string
	state     ui.State
	alpha     float64
	bounds    geom.Box[float64]
	theme     *ui.Theme
	available geom.Size[float64]
}

func (p *probe) Measure(layout *ui.Layout, available geom.Size[float64]) geom.Size[float64] {
	p.theme, p.available = layout.Theme(), available

	return p.size
}

func (p *probe) Draw(painter *ui.Painter, bounds geom.Box[float64], state ui.State) {
	p.bounds, p.state, p.alpha = bounds, state, painter.Alpha()
	if p.order != nil {
		*p.order = append(*p.order, p.name)
	}
}

func (p *probe) Handle(event *ui.Event) {
	p.events = append(p.events, event.Kind.String()+" "+event.Button.String())
	if p.stop {
		event.Stop()
	}
}

// probeFocus is a probe that takes the focus.
type probeFocus struct {
	probe
}

func (p *probeFocus) IsFocusable() bool {
	return true
}

// unhandled is a block that is focusable but no handler.
type unhandled struct {
	block
}

func (u *unhandled) IsFocusable() bool {
	return true
}

// holder is a probe holding one child over its whole bounds.
type holder struct {
	probe
	child ui.Widget
}

func (h *holder) Measure(layout *ui.Layout, available geom.Size[float64]) geom.Size[float64] {
	return layout.Measure(h.child, available)
}

func (h *holder) Arrange(layout *ui.Layout, bounds geom.Box[float64]) {
	layout.Arrange(h.child, bounds)
}

// block is a widget of a fixed size that is no handler.
type block struct {
	size geom.Size[float64]
}

func (b *block) Measure(*ui.Layout, geom.Size[float64]) geom.Size[float64] {
	return b.size
}

func (b *block) Draw(*ui.Painter, geom.Box[float64], ui.State) {
}

// heardOver returns the kinds of the events a listener around the widget hears of a click of the
// mouse button over it.
func heardOver(t *testing.T, widget ui.Widget, mouse input.MouseButton) []string {
	t.Helper()
	var held []string
	listener := &ui.Listener{Child: widget, OnEvent: func(event *ui.Event) {
		held = append(held, event.Kind.String())
	}}
	g, root := start(t, centered(listener))
	g.Click(mouse, boundsOf(t, g, root, widget).Center())

	return held
}

// hovering returns where the handler the root last entered and has not left since is kept, by
// observing the root, nil while it is over none.
func hovering(root *ui.Root) *ui.Widget {
	hovered := new(ui.Widget)
	root.Observe = func(event *ui.Event) {
		if event.Kind == ui.EventEnter {
			*hovered = event.Target
		}
		if event.Kind == ui.EventLeave && event.Target == *hovered {
			*hovered = nil
		}
	}

	return hovered
}

// start returns a game of a root over the widget the tree builds, in the test theme.
func start(t *testing.T, tree func(textures *engine.Textures) ui.Widget) (*enginetest.Game, *ui.Root) {
	t.Helper()
	g, scene := startHost(t, tree)

	return g, scene.root
}

// startHost returns a game of a root over the widget the tree builds, in the test theme, and the
// scene that holds it.
func startHost(t *testing.T, tree func(textures *engine.Textures) ui.Widget) (*enginetest.Game, *host) {
	t.Helper()
	scene := &host{root: &ui.Root{}}
	g := enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		scene.root.Theme = newTheme(services.Textures)
		scene.root.Child = tree(services.Textures)

		return scene, nil
	})

	return g, scene
}

// centered returns a tree of the widget centered on the screen.
func centered(widget ui.Widget) func(*engine.Textures) ui.Widget {
	return func(*engine.Textures) ui.Widget {
		return &ui.Anchor{Child: widget}
	}
}

// row returns a tree of the widgets in a row centered on the screen.
func row(widgets ...ui.Widget) func(*engine.Textures) ui.Widget {
	return func(*engine.Textures) ui.Widget {
		return &ui.Anchor{Child: &ui.Row{Children: widgets}}
	}
}

// boundsOf returns the bounds the root gave the widget, laying the tree out first where it has not
// yet.
func boundsOf(t *testing.T, g *enginetest.Game, root *ui.Root, widget ui.Widget) geom.Box[float64] {
	t.Helper()
	bounds, ok := root.Bounds(widget)
	if !ok {
		g.Step(1)
		bounds, ok = root.Bounds(widget)
	}
	assert.True(t, ok, "the widget is laid out: ")

	return bounds
}

// captureOf returns the capture of the state of the value.
func captureOf(value engine.Snapshotter) *snapshot.Capture {
	capture := &snapshot.Capture{}
	stream := snapshot.CaptureTo(capture)
	value.Snapshot(stream.Visit)

	return capture
}

// newTheme returns the theme of the tests: the basic font, and a button whose text has a color of
// its own in every state.
func newTheme(textures *engine.Textures) ui.Theme {
	font := text.BasicFont(textures)

	return ui.Theme{
		Label: ui.LabelStyle{Font: font, Tint: labelText},
		Panel: ui.PanelStyle{Background: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: panelFill}), Padding: geom.PadU(4.0)},
		Image: ui.ImageStyle{Tint: imageTint, Filter: draw.FilterNearest},
		Button: ui.ButtonStyle{
			Font:     font,
			Padding:  geom.PadXY(8.0, 4),
			IconSize: 10,
			Spacing:  4,
			Background: ui.States[ui.NineSlice]{
				Normal:   ui.FlatBox(textures, ui.FlatBoxOptions{Fill: draw.RGB(50, 50, 50)}),
				Hovered:  ui.FlatBox(textures, ui.FlatBoxOptions{Fill: draw.RGB(60, 60, 60)}),
				Pressed:  ui.FlatBox(textures, ui.FlatBoxOptions{Fill: draw.RGB(70, 70, 70)}),
				Disabled: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: draw.RGB(80, 80, 80)}),
			},
			Text: ui.States[draw.Color]{
				Normal:   normalText,
				Hovered:  hoveredText,
				Pressed:  pressedText,
				Disabled: disabledText,
			},
		},
		Checkbox: ui.CheckboxStyle{
			Font:    font,
			Size:    12,
			Spacing: 6,
			Box:     ui.States[ui.NineSlice]{Normal: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: panelFill})},
			Mark:    ui.States[ui.NineSlice]{Normal: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: markFill})},
			Text:    ui.States[draw.Color]{Normal: normalText, Hovered: hoveredText, Pressed: pressedText, Disabled: disabledText},
		},
		Slider: ui.SliderStyle{
			Track:     ui.FlatBox(textures, ui.FlatBoxOptions{Fill: panelFill}),
			Fill:      ui.FlatBox(textures, ui.FlatBoxOptions{Fill: markFill}),
			Thumb:     ui.States[ui.NineSlice]{Normal: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: labelText})},
			Thickness: 4,
			ThumbSize: 10,
		},
		ProgressBar: ui.ProgressBarStyle{
			Track:     ui.FlatBox(textures, ui.FlatBoxOptions{Fill: panelFill}),
			Fill:      ui.FlatBox(textures, ui.FlatBoxOptions{Fill: markFill}),
			Thickness: 10,
		},
		TextField: ui.TextFieldStyle{
			Font:       font,
			Padding:    geom.PadU(4.0),
			Background: ui.States[ui.NineSlice]{Normal: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: panelFill})},
			Text:       ui.States[draw.Color]{Normal: normalText, Disabled: disabledText},
			Caret:      outlineColor,
		},
		Scroll: ui.ScrollStyle{
			Bar:   ui.FlatBox(textures, ui.FlatBoxOptions{Fill: panelFill}),
			Thumb: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: markFill}),
			Width: 6,
			Step:  20,
		},
		Focus: ui.FocusStyle{Outline: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: draw.Transparent(), Border: outlineColor, Width: 2}), Offset: 3},
	}
}

var (
	background   = draw.RGB(0, 0, 0)
	panelFill    = draw.RGB(40, 40, 40)
	markFill     = draw.RGB(220, 120, 0)
	imageTint    = draw.RGB(250, 200, 150)
	outlineColor = draw.RGB(250, 250, 0)
	labelText    = draw.RGB(200, 200, 200)

	normalText   = draw.RGB(210, 0, 0)
	hoveredText  = draw.RGB(0, 210, 0)
	pressedText  = draw.RGB(0, 0, 210)
	disabledText = draw.RGB(90, 90, 90)
)
