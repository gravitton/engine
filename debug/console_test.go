package debug_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/debug"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ engine.Scene   = (*debug.Console)(nil)
	_ engine.Claimer = (*debug.Console)(nil)
)

func TestConsole_Register(t *testing.T) {
	t.Run("runs the command a line starts with, given the context and the words after its name", func(t *testing.T) {
		var console debug.Console
		var given []string
		var handed *engine.Context
		console.Register("spawn", func(context *engine.Context, arguments []string) string {
			handed, given = context, arguments
			return "spawned"
		})
		context := &engine.Context{}

		console.Run(context, "spawn crate  3")
		assert.Same(t, handed, context)
		assert.Equal(t, given, []string{"crate", "3"})
		assert.Equal(t, console.Lines(), []string{"> spawn crate  3", "spawned"})
	})
	t.Run("replaces a command registered again", func(t *testing.T) {
		var console debug.Console
		console.Register("ping", answering("one"))
		console.Register("ping", answering("two"))

		console.Run(nil, "ping")
		assert.Equal(t, console.Lines(), []string{"> ping", "two"})
	})
}

func TestConsole_Show(t *testing.T) {
	t.Run("shows the console, taking what is typed from the next tick on", func(t *testing.T) {
		g, console := start(t)

		console.Show()
		assert.True(t, console.IsShown())
		g.Type("help")
		g.Press(input.KeyEnter)
		assert.Equal(t, console.Lines()[0], "> help")
	})
	t.Run("shows a console no tick has built yet, drawing nothing until one has", func(t *testing.T) {
		console := &debug.Console{}
		console.Show()
		g := enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
			console.Theme = themeOf(services.Textures)

			return console, nil
		})

		console.Draw(nil, 1)
		g.Step(1)
		assert.NotEmpty(t, g.Commands())
	})
}

func TestConsole_Hide(t *testing.T) {
	g, console := start(t)
	console.Show()
	g.Type("he")
	g.Step(1)

	console.Hide()
	g.Step(1)
	assert.False(t, console.IsShown())
	assert.Empty(t, g.Commands())
	console.Show()
	g.Type("lp")
	g.Press(input.KeyEnter)
	assert.Equal(t, console.Lines()[0], "> help")
}

func TestConsole_Run(t *testing.T) {
	t.Run("answers a command it does not know so", func(t *testing.T) {
		var console debug.Console

		console.Run(nil, "fly")
		assert.Equal(t, console.Lines(), []string{"> fly", "unknown command: fly"})
	})
	t.Run("lists the commands it knows by help, in order", func(t *testing.T) {
		var console debug.Console
		console.Register("zoom", answering(""))
		console.Register("god", answering(""))

		console.Run(nil, "help")
		assert.Equal(t, console.Lines()[1], "commands: god, help, zoom")
	})
	t.Run("prints no line of an empty answer, and each line of one of several", func(t *testing.T) {
		var console debug.Console
		console.Register("quiet", answering(""))
		console.Register("both", answering("a\nb"))

		console.Run(nil, "quiet")
		console.Run(nil, "both")
		assert.Equal(t, console.Lines(), []string{"> quiet", "> both", "a", "b"})
	})
	t.Run("runs nothing of a line of no word", func(t *testing.T) {
		var console debug.Console

		console.Run(nil, "   ")
		assert.Empty(t, console.Lines())
	})
	t.Run("keeps the newest lines", func(t *testing.T) {
		var console debug.Console
		console.Register("say", func(_ *engine.Context, arguments []string) string {
			return strings.Join(arguments, " ")
		})

		for _, word := range []string{"a", "b", "c", "d", "e"} {
			console.Run(nil, "say "+word)
		}
		assert.Length(t, console.Lines(), 8)
		assert.Equal(t, console.Lines()[7], "e")
	})
}

func TestConsole_Tick(t *testing.T) {
	t.Run("is hidden at the start, drawing and claiming nothing", func(t *testing.T) {
		g, console := start(t)

		g.Step(1)
		assert.False(t, console.IsShown())
		assert.Empty(t, g.Commands())
		assert.True(t, console.Claim(input.State{}).IsEmpty())
	})
	t.Run("is shown and hidden by its toggle, typing nothing of it", func(t *testing.T) {
		g, console := start(t)

		toggle(g)
		assert.True(t, console.IsShown())
		toggle(g)
		assert.False(t, console.IsShown())
		toggle(g)
		g.Type("help")
		g.Press(input.KeyEnter)
		assert.Equal(t, console.Lines()[0], "> help")
	})
	t.Run("runs the line typed by Enter, emptying it, and draws what it answered", func(t *testing.T) {
		g, console := start(t)
		console.Register("hi", answering("hello"))

		g.Press(input.KeyBackquote)
		g.Type("hi")
		g.Press(input.KeyEnter)
		g.Press(input.KeyEnter)
		assert.Equal(t, console.Lines(), []string{"> hi", "hello"})
		assert.True(t, slices.Contains(slices.Collect(console.Theme.Label.Font.Texts(g.Annotations(), g.Commands())), "hello"))
	})
	t.Run("hands a command run by Enter the context of its tick", func(t *testing.T) {
		g, console := start(t)
		entered := false
		console.Register("tick", func(context *engine.Context, _ []string) string {
			entered = context.Input.Keys.Pressed.Contains(input.KeyEnter)
			return ""
		})

		g.Press(input.KeyBackquote)
		g.Type("tick")
		g.Press(input.KeyEnter)
		assert.True(t, entered, "the context of the tick Enter was pressed in: ")
	})
	t.Run("is toggled by a key of its own", func(t *testing.T) {
		g, console := start(t)
		console.Toggle = input.KeyF1

		g.Press(input.KeyBackquote)
		assert.False(t, console.IsShown())
		g.Press(input.KeyF1)
		assert.True(t, console.IsShown())
	})
	t.Run("takes the keyboard from the scenes below while shown, and the mouse over it", func(t *testing.T) {
		g, console := start(t)

		g.Press(input.KeyBackquote)
		assert.True(t, console.Claim(input.State{}).Contains(input.DeviceKeyboard))
		assert.True(t, console.Claim(input.State{Mouse: input.Mouse{Cursor: geom.Pt(320.0, 5)}}).Contains(input.DeviceMouse))
	})
	t.Run("allocates nothing to tick hidden", func(t *testing.T) {
		g, _ := start(t)
		g.Step(1)

		assert.Allocates(t, func() {
			g.Step(1)
		}, 0)
	})
}

func TestConsole_Draw(t *testing.T) {
	t.Run("draws the lines answered, the prompt and the line typed", func(t *testing.T) {
		g, console := start(t)

		g.Press(input.KeyBackquote)
		g.Type("abc")
		g.Step(1)
		assert.Equal(t, slices.Collect(console.Theme.Label.Font.Texts(g.Annotations(), g.Commands())), []string{"type help for the commands", "> ", "abc"})
	})
	t.Run("outlines no focus around the line", func(t *testing.T) {
		g, console := start(t)
		console.Show()
		g.Step(2)
		drawn := len(g.Commands())

		console.Theme.Focus = ui.FocusStyle{Outline: console.Theme.Panel.Background}
		g.Step(1)
		assert.Length(t, g.Commands(), drawn)
	})
}

func TestConsole_Snapshot(t *testing.T) {
	t.Run("types and runs a line again in the ticks run again from the history, printing it once", func(t *testing.T) {
		console := &debug.Console{}
		counter := &counting{loop: &debug.Loop{}}
		console.Register("add", func(*engine.Context, []string) string {
			counter.count += 100
			return "added"
		})
		g := enginetest.Start(t, engine.Config{History: time.Second, CheckHistory: true}, func(services engine.Services) (engine.Scene, error) {
			console.Theme = themeOf(services.Textures)
			return &holding{counter: counter, console: console}, nil
		})
		g.Step(5)

		toggle(g)
		g.Type("ad")
		g.Press(input.KeyBackspace)
		g.Type("dd")
		g.Press(input.KeyEnter)
		g.Step(40)
		assert.Equal(t, console.Lines(), []string{"> add", "added"})
	})
	t.Run("repeats a key held in the ticks run again from the history as it did live", func(t *testing.T) {
		console := &debug.Console{}
		g := enginetest.Start(t, engine.Config{History: time.Second, CheckHistory: true}, func(services engine.Services) (engine.Scene, error) {
			console.Theme = themeOf(services.Textures)
			return &tooled{tools: []engine.Scene{console}}, nil
		})
		g.Step(1)

		toggle(g)
		g.Type(strings.Repeat("a", 30))
		g.Hold(input.KeyBackspace, 40)
		g.Press(input.KeyEnter)
		assert.Equal(t, console.Lines()[0], "> "+strings.Repeat("a", 23))
	})
}

// start returns a game of a console in the test theme, stepped to its first tick.
func start(t *testing.T) (*enginetest.Game, *debug.Console) {
	t.Helper()
	console := &debug.Console{}
	g := enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		console.Theme = themeOf(services.Textures)

		return console, nil
	})
	g.Step(1)

	return g, console
}

// toggle presses the backquote and types it in the same frame, as a keyboard does.
func toggle(g *enginetest.Game) {
	g.Input.Keys = input.SetOf(input.KeyBackquote)
	g.Input.Text = input.Text{}.Add('`')
	g.Step(1)
	g.Input.Keys, g.Input.Text = input.Set[input.Key]{}, input.Text{}
	g.Step(1)
}

// holding is a play of a counter under a console, which it pushes over it as it enters.
type holding struct {
	counter *counting
	console *debug.Console
}

func (h *holding) Enter(context *engine.Context) error {
	context.Scenes.Push(h.console, engine.KeepBelowTicking|engine.KeepBelowDrawn)

	return nil
}

func (h *holding) Snapshot(visit func(pointer any)) {
	h.counter.Snapshot(visit)
}

func (h *holding) Tick(context *engine.Context) {
	h.counter.Tick(context)
}

func (h *holding) Draw(*engine.Screen, float64) {
}

// answering returns a command that answers the text.
func answering(answer string) debug.Command {
	return func(*engine.Context, []string) string {
		return answer
	}
}

// themeOf returns the theme of the tests: the basic font on flat boxes.
func themeOf(textures *engine.Textures) ui.Theme {
	font := text.BasicFont(textures)
	box := ui.FlatBox(textures, ui.FlatBoxOptions{Fill: draw.RGB(20, 20, 30)})

	return ui.Theme{
		Label: ui.LabelStyle{Font: font, Tint: draw.RGB(230, 230, 230)},
		Panel: ui.PanelStyle{Background: box, Padding: geom.PadU(4.0)},
	}
}
