package main

import (
	"slices"
	"strconv"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

func TestMenu(t *testing.T) {
	t.Run("counts no crate and disables clearing at the start", func(t *testing.T) {
		g, m := start(t)

		g.Step(1)
		assert.Equal(t, m.count.Text, "Crates: 0")
		assert.True(t, m.clear.Disabled)
	})
	t.Run("adds a crate on each click of its button", func(t *testing.T) {
		g, m := start(t)

		click(t, g, &m.root, &m.add)
		click(t, g, &m.root, &m.add)
		assert.Equal(t, m.count.Text, "Crates: 2")
	})
	t.Run("clears the crates once the popup confirms it", func(t *testing.T) {
		g, m := start(t)

		click(t, g, &m.root, &m.add)
		click(t, g, &m.root, &m.clear)
		assert.Equal(t, m.count.Text, "Crates: 1")
		click(t, g, &m.popup.root, &m.popup.yes)
		assert.Equal(t, m.count.Text, "Crates: 0")
	})
	t.Run("keeps the crates and closes the popup on no", func(t *testing.T) {
		g, m := start(t)

		click(t, g, &m.root, &m.add)
		click(t, g, &m.root, &m.clear)
		click(t, g, &m.popup.root, &m.popup.no)
		click(t, g, &m.root, &m.add)
		assert.Equal(t, m.count.Text, "Crates: 2")
	})
	t.Run("leaves the menu as the popup goes above it", func(t *testing.T) {
		g, m := start(t)

		click(t, g, &m.root, &m.add)
		click(t, g, &m.root, &m.clear)
		assert.Nil(t, m.root.Hovered())
	})
	t.Run("keeps the menu from the pointer under the popup", func(t *testing.T) {
		g, m := start(t)

		click(t, g, &m.root, &m.add)
		click(t, g, &m.root, &m.clear)
		click(t, g, &m.root, &m.add)
		assert.Equal(t, m.count.Text, "Crates: 1")
	})
	t.Run("takes a crate away on a right click of the crate", func(t *testing.T) {
		g, m := start(t)

		click(t, g, &m.root, &m.add)
		click(t, g, &m.root, &m.add)
		clickWith(t, g, &m.root, &m.crate, input.MouseButtonRight)
		assert.Equal(t, m.count.Text, "Crates: 1")
	})
	t.Run("ignores a right click of a button", func(t *testing.T) {
		g, m := start(t)

		clickWith(t, g, &m.root, &m.add, input.MouseButtonRight)
		assert.Equal(t, m.count.Text, "Crates: 0")
	})
	t.Run("presses the button under where the press went down", func(t *testing.T) {
		g, m := start(t)
		g.Step(1)
		add, _ := m.root.Bounds(&m.add)
		quit, _ := m.root.Bounds(&m.quit)
		g.Input.Cursor = add.Center()
		g.Step(1)

		g.Input.MouseButtons = g.Input.MouseButtons.Add(input.MouseButtonLeft)
		g.Input.Cursor = quit.Center()
		g.Step(1)
		g.Input.Cursor = add.Center()
		g.Input.MouseButtons = input.Set[input.MouseButton]{}
		g.Step(1)
		assert.Equal(t, m.count.Text, "Crates: 1")
		assert.False(t, g.IsEnded())
	})
	t.Run("ignores a click on the disabled button", func(t *testing.T) {
		g, m := start(t)

		click(t, g, &m.root, &m.clear)
		click(t, g, &m.root, &m.add)
		assert.Equal(t, m.count.Text, "Crates: 1")
	})
	t.Run("adds a crate by the keys alone", func(t *testing.T) {
		g, m := start(t)

		g.Press(input.KeyTab)
		g.Press(input.KeyEnter)
		assert.Equal(t, m.count.Text, "Crates: 1")
	})
	t.Run("ends the game on quit", func(t *testing.T) {
		g, m := start(t)

		click(t, g, &m.root, &m.quit)
		assert.True(t, g.IsEnded())
	})
	t.Run("centers the count down the row beside the icon", func(t *testing.T) {
		g, m := start(t)

		g.Step(1)
		icon, _ := m.root.Bounds(&m.icon)
		count, _ := m.root.Bounds(&m.count)
		assert.Equal(t, count.Center().Y, icon.Center().Y)
		assert.Less(t, count.Height(), icon.Height())
	})
	t.Run("centers the quit button across the column at its own width", func(t *testing.T) {
		g, m := start(t)

		g.Step(1)
		crate, _ := m.root.Bounds(&m.crate)
		quit, _ := m.root.Bounds(&m.quit)
		assert.Equal(t, quit.Center().X, crate.Center().X)
		assert.Less(t, quit.Width(), crate.Width())
	})
	t.Run("hovers the panel and not the screen around it", func(t *testing.T) {
		g, m := start(t)

		g.Step(1)
		crate, _ := m.root.Bounds(&m.crate)
		g.Input.Cursor = crate.Min.AddXY(-1, -1)
		g.Step(1)
		assert.NotNil(t, m.root.Hovered())
		g.Input.Cursor = geom.Pt(1.0, 1)
		g.Step(1)
		assert.Nil(t, m.root.Hovered())
	})
	t.Run("observes a click stopped by its button after its press and release", func(t *testing.T) {
		g, m := start(t)
		var events []string
		m.root.Observe = func(event *ui.Event) {
			events = append(events, event.Kind.String()+" "+strconv.FormatBool(event.IsStopped()))
		}

		click(t, g, &m.root, &m.add)
		assert.Equal(t, events, []string{"enter false", "press false", "release false", "click true"})
	})
	t.Run("allocates nothing to tick and draw the menu under the pointer", func(t *testing.T) {
		g, m := start(t)
		g.Step(1)
		bounds, _ := m.root.Bounds(&m.add)
		g.Input.Cursor = bounds.Center()
		g.Step(1)

		assert.Allocates(t, func() {
			g.Step(1)
		}, 0)
	})
	t.Run("draws the texts of the menu", func(t *testing.T) {
		g, m := start(t)

		g.Step(2)
		assert.Equal(t, slices.Collect(m.root.Theme.Label.Font.Texts(g.Commands())), []string{"Crates", "Crates: 0", "Add a crate", "Clear", "Quit"})
	})
}

func start(t *testing.T) (*enginetest.Game, *menu) {
	var m *menu
	g := enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		first, err := setup(services)
		m, _ = first.(*menu)

		return first, err
	})

	return g, m
}

func click(t *testing.T, g *enginetest.Game, root *ui.Root, widget ui.Widget) {
	t.Helper()
	clickWith(t, g, root, widget, input.MouseButtonLeft)
}

func clickWith(t *testing.T, g *enginetest.Game, root *ui.Root, widget ui.Widget, button input.MouseButton) {
	t.Helper()
	g.Step(1)
	bounds, ok := root.Bounds(widget)
	assert.True(t, ok, "a widget laid out: ")
	g.Click(button, bounds.Center())
}
