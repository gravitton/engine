package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

func TestEvent_Context(t *testing.T) {
	var context *engine.Context
	target := &ui.Listener{Child: &block{size: geom.Sz(40.0, 20)}, OnEvent: func(event *ui.Event) {
		context = event.Context()
	}}
	g, root := start(t, centered(target))

	g.Input.Cursor = boundsOf(t, g, root, target).Center()
	g.Step(1)
	assert.NotNil(t, context)
	assert.Equal(t, context.Screen, geom.Sz(640, 360))
}

func TestEvent_Theme(t *testing.T) {
	var theme *ui.Theme
	target := &ui.Listener{Child: &block{size: geom.Sz(40.0, 20)}, OnEvent: func(event *ui.Event) {
		theme = event.Theme()
	}}
	g, root := start(t, centered(target))

	g.Input.Cursor = boundsOf(t, g, root, target).Center()
	g.Step(1)
	assert.Same(t, theme, &root.Theme)
}

func TestEvent_Stop(t *testing.T) {
	target := &probe{size: geom.Sz(40.0, 20), stop: true}
	var stopped []bool
	g, root := start(t, centered(target))
	root.Observe = func(event *ui.Event) {
		stopped = append(stopped, event.IsStopped())
	}

	g.Click(input.MouseButtonLeft, boundsOf(t, g, root, target).Center())
	assert.Equal(t, stopped, []bool{true, true, true, true})
}

func TestEvent_IsStopped(t *testing.T) {
	target := &probe{size: geom.Sz(40.0, 20)}
	var stopped []bool
	g, root := start(t, centered(target))
	root.Observe = func(event *ui.Event) {
		stopped = append(stopped, event.IsStopped())
	}

	g.Click(input.MouseButtonLeft, boundsOf(t, g, root, target).Center())
	assert.Equal(t, stopped, []bool{false, false, false, false})
}

func TestEventKind_String(t *testing.T) {
	cases := []struct {
		kind ui.EventKind
		name string
	}{
		{ui.EventEnter, "Enter"},
		{ui.EventLeave, "Leave"},
		{ui.EventPress, "Press"},
		{ui.EventDrag, "Drag"},
		{ui.EventRelease, "Release"},
		{ui.EventClick, "Click"},
		{ui.EventScroll, "Scroll"},
		{ui.EventFocus, "Focus"},
		{ui.EventBlur, "Blur"},
		{ui.EventKey, "Key"},
		{ui.EventText, "Text"},
		{ui.EventKind(99), "EventKind(99)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.kind.String(), c.name)
		})
	}
}
