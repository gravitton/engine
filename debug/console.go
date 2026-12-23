package debug

import (
	"slices"
	"strings"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

// keptLines is how many lines the console keeps of what it answered, the newest.
const keptLines = 8

// Command is a command of the console: it is given the context of the tick its line runs in and the
// words typed after its name, and returns what it answers, a line or several, none for an empty
// answer.
type Command func(context *engine.Context, arguments []string) string

// Console is a line to type commands into over the game, and the last lines they answered: a scene
// a game pushes above its play, keeping it drawn and ticking beneath, shown and hidden by its
// toggle key, or by Show and Hide. While shown it takes the keyboard from the scenes below it and
// edits its line as a text field: the text typed goes in at the caret, Backspace and Delete take a
// rune away, the arrows, Home and End move the caret, a key held repeats, and Enter runs the line.
// A command runs in the tick its line is entered in, so a replay runs it again, and the console
// snapshots whether it is shown, its interface and its line, so a tick run again from the history
// types and runs it again too, printing nothing the second time. Its zero value is hidden, toggled
// by the backquote, and knows the command help alone.
type Console struct {
	// Theme is how the console looks: its panel and its labels, the line typed in the font and the
	// tint of the labels, with no outline of the focus, which the line never gives up.
	Theme ui.Theme
	// Toggle is the key that shows and hides the console; KeyNone takes the backquote.
	Toggle input.Key

	root     ui.Root
	log      answers
	prompt   ui.Label
	field    ui.TextField
	style    ui.TextFieldStyle
	shown    bool
	commands []command
	lines    []string
}

// Register adds the command name, run when a line starts with it; a command registered again
// replaces the one before.
func (c *Console) Register(name string, run Command) {
	at, found := c.find(name)
	if found {
		c.commands[at].run = run
		return
	}

	c.commands = slices.Insert(c.commands, at, command{name: name, run: run})
}

// Show shows the console from the next tick on, as its toggle does, so a scene that pushes it only
// while it is shown, or a button of its own, opens it.
//
//engine:simulation
func (c *Console) Show() {
	c.shown = true
}

// Hide hides the console, keeping the line typed and those it answered.
//
//engine:simulation
func (c *Console) Hide() {
	c.shown = false
}

// Run runs the line as if it were typed, in the tick of the context: its first word names the
// command and the rest are its arguments. The line and the answer join the lines the console shows;
// a command it does not know answers so, and help lists those it does. A line of no word runs
// nothing.
//
//engine:simulation
func (c *Console) Run(context *engine.Context, line string) {
	c.run(context, line, true)
}

// Lines returns the lines the console shows, the oldest first, borrowed until it next prints.
func (c *Console) Lines() []string {
	return c.lines
}

// IsShown reports whether the console is shown.
func (c *Console) IsShown() bool {
	return c.shown
}

// Snapshot passes whether the console is shown, and the state of its interface and its line,
// building the interface first where no tick has, so every snapshot walks the same tree.
func (c *Console) Snapshot(visit func(pointer any)) {
	if c.root.Child == nil {
		c.build()
	}

	visit(&c.shown)
	c.root.Snapshot(visit)
}

// Tick builds the interface of the console where nothing has, shows or hides the console where its
// toggle is pressed, which types nothing into it, and hands a console shown the keys and the text
// typed, its line keeping the focus, and runs the line by Enter, printing what it answers in a tick
// run live alone.
//
//engine:simulation
func (c *Console) Tick(context *engine.Context) {
	if c.root.Child == nil {
		c.build()
	}

	keys := context.Input.Keys
	if keys.Pressed.Contains(c.toggle()) {
		c.shown = !c.shown
		return
	}
	if !c.shown {
		return
	}

	if c.root.Focused() == nil {
		c.root.Focus(&c.field)
	}
	c.root.Theme = c.Theme
	c.root.Theme.Focus = ui.FocusStyle{}
	c.style = c.fieldStyle()
	c.root.Tick(context)

	if keys.Pressed.ContainsAny(input.KeyEnter, input.KeyNumpadEnter) {
		line := c.field.Text
		c.field.Text = ""
		c.run(context, line, !context.Timeline.IsRerun())
	}
}

// Draw records the console along the top of the screen while it is shown: the lines it answered,
// a hint to type help before any, over the line typed and its caret.
func (c *Console) Draw(screen *engine.Screen, alpha float64) {
	if !c.shown {
		return
	}

	c.root.Draw(screen, alpha)
}

// Claim returns the keyboard while the console is shown, and the mouse over it.
//
//engine:simulation
func (c *Console) Claim(state input.State) input.Set[input.Device] {
	if !c.shown {
		return input.Set[input.Device]{}
	}

	return c.root.Claim(state).Add(input.DeviceKeyboard)
}

// toggle returns the key that shows and hides the console.
//
//engine:simulation
func (c *Console) toggle() input.Key {
	if c.Toggle.IsNone() {
		return input.KeyBackquote
	}

	return c.Toggle
}

// build lays the console out: the lines it answered over the prompt and the line typed, in a panel
// along the top of the screen.
//
//engine:simulation
func (c *Console) build() {
	c.log = answers{label: ui.Label{Align: ui.AlignStart, Wrap: true, Text: c.logText()}}
	c.prompt = ui.Label{Align: ui.AlignStart, Text: "> "}
	c.field.Style = &c.style
	c.root.Child = &ui.Anchor{Y: ui.AlignStart, X: ui.AlignFill, Child: &ui.Panel{Child: &ui.Column{
		Children: []ui.Widget{&c.log, &ui.Row{Children: []ui.Widget{&c.prompt, &ui.Expanded{Child: &c.field}}}},
		Align:    ui.AlignFill,
	}}}
}

// fieldStyle returns the style of the line typed: the font and the tint of the labels in every
// state, the caret in the tint too, on no background.
//
//engine:simulation
func (c *Console) fieldStyle() ui.TextFieldStyle {
	label := c.Theme.Label
	tint := ui.States[draw.Color]{Normal: label.Tint, Hovered: label.Tint, Pressed: label.Tint, Disabled: label.Tint}

	return ui.TextFieldStyle{Font: label.Font, Text: tint, Caret: label.Tint}
}

// run runs the line, printing it and what it answered where it prints.
//
//engine:simulation
func (c *Console) run(context *engine.Context, line string, printed bool) {
	words := strings.Fields(line)
	if len(words) == 0 {
		return
	}

	answer := c.answer(context, words)
	if printed {
		c.print("> " + line)
		c.print(answer)
	}
}

// answer runs the command the words name in the tick of the context and returns what it answered:
// the names of the commands for help, and that it knows none of another name.
//
//engine:simulation
func (c *Console) answer(context *engine.Context, words []string) string {
	if words[0] == "help" {
		return "commands: " + c.names()
	}

	at, found := c.find(words[0])
	if !found {
		return "unknown command: " + words[0]
	}

	return c.commands[at].run(context, words[1:])
}

// find returns where the command of the name is among those registered, or would be, and whether
// it is.
//
//engine:simulation
func (c *Console) find(name string) (int, bool) {
	return slices.BinarySearchFunc(c.commands, name, func(entry command, name string) int {
		return strings.Compare(entry.name, name)
	})
}

// print adds the lines of the text to those the console shows, keeping the newest, and none of an
// empty text.
//
//engine:simulation
func (c *Console) print(text string) {
	if text == "" {
		return
	}

	for line := range strings.SplitSeq(text, "\n") {
		c.lines = append(c.lines, line)
	}
	if len(c.lines) > keptLines {
		c.lines = slices.Delete(c.lines, 0, len(c.lines)-keptLines)
	}

	c.log.label.Text = c.logText()
}

// logText returns the text of the lines the console shows, or the hint to type help before any.
//
//engine:simulation
func (c *Console) logText() string {
	if len(c.lines) == 0 {
		return "type help for the commands"
	}

	return strings.Join(c.lines, "\n")
}

// names returns the names of the commands the console knows, help among them, in order.
//
//engine:simulation
func (c *Console) names() string {
	names := make([]string, 0, len(c.commands)+1)
	for _, entry := range c.commands {
		names = append(names, entry.name)
	}
	at, _ := slices.BinarySearch(names, "help")

	return strings.Join(slices.Insert(names, at, "help"), ", ")
}

// command is a command of the console and its name.
type command struct {
	name string
	run  Command
}

// answers is the label of the lines the console answered, which passes no snapshot: the lines are
// printed live alone, and kept by no capture.
type answers struct {
	label ui.Label
}

// Measure returns the size of the label.
//
//engine:simulation
func (a *answers) Measure(layout *ui.Layout, available geom.Size[float64]) geom.Size[float64] {
	return a.label.Measure(layout, available)
}

// Draw records the label.
func (a *answers) Draw(painter *ui.Painter, bounds geom.Box[float64], state ui.State) {
	a.label.Draw(painter, bounds, state)
}
