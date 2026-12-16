package debug

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/snapshot"
	"github.com/gravitton/engine/ui"
)

// keptLines is how many lines the console keeps of what it answered, the newest.
const keptLines = 8

// Command is a command of the console: it is given the words typed after its name and returns what
// it answers, a line or several, none for an empty answer.
type Command func(arguments []string) string

// Console is a line to type commands into over the game, and the last lines they answered: a scene
// a game pushes above its play, keeping it drawn and ticking beneath, shown and hidden by its
// toggle key. While shown it takes the keyboard from the scenes below it: the text typed goes at the
// end of its line, Backspace takes the last rune off, and Enter runs it. A command runs in the tick
// its line is entered in, so a replay runs it again, and the console snapshots whether it is shown
// and its line, so a tick run again from the history types and runs it again too, printing nothing
// the second time. Its zero value is hidden, toggled by the backquote, and knows the command help
// alone.
type Console struct {
	// Theme is how the console looks: its panel and its labels.
	Theme ui.Theme
	// Toggle is the key that shows and hides the console; KeyNone takes the backquote.
	Toggle input.Key

	root     ui.Root
	log      ui.Label
	prompt   ui.Label
	shown    bool
	line     []byte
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

// Run runs the line as if it were typed: its first word names the command and the rest are its
// arguments. The line and the answer join the lines the console shows; a command it does not know
// answers so, and help lists those it does. A line of no word runs nothing.
//
//engine:simulation
func (c *Console) Run(line string) {
	c.run(line, true)
}

// Lines returns the lines the console shows, the oldest first, borrowed until it next prints.
func (c *Console) Lines() []string {
	return c.lines
}

// IsShown reports whether the console is shown.
func (c *Console) IsShown() bool {
	return c.shown
}

func (c *Console) Snapshot(stream *snapshot.Stream) {
	stream.Value(&c.shown)
	stream.Slice(&c.line)
}

// Tick shows or hides the console where its toggle is pressed, which types nothing into it, gives a
// console shown the text typed, Backspace and Enter, which runs the line, printing what it answers
// in a tick run live alone, and lays it out.
//
//engine:simulation
func (c *Console) Tick(context *engine.Context) {
	keys := context.Input.Keys
	if keys.Pressed.Contains(c.toggle()) {
		c.shown = !c.shown
		return
	}
	if !c.shown {
		return
	}

	typed := len(c.line)
	if !context.Input.Text.IsEmpty() {
		c.line = append(c.line, context.Input.Text.String()...)
	}
	if keys.Pressed.Contains(input.KeyBackspace) && len(c.line) > 0 {
		_, size := utf8.DecodeLastRune(c.line)
		c.line = c.line[:len(c.line)-size]
	}
	if keys.Pressed.ContainsAny(input.KeyEnter, input.KeyNumpadEnter) {
		line := string(c.line)
		c.line = c.line[:0]
		c.run(line, !context.Timeline.IsRerun())
	}
	if len(c.line) != typed || keys.Pressed.ContainsAny(input.KeyEnter, input.KeyNumpadEnter) {
		c.prompt.Text = c.promptOf()
	}

	if c.root.Child == nil {
		c.build()
	}
	c.root.Theme = c.Theme
	c.root.Tick(context)
}

// Draw records the console along the top of the screen while it is shown: the lines it answered,
// a hint to type help before any, over the line typed and its caret.
func (c *Console) Draw(screen *engine.Screen, _ float64) {
	if !c.shown {
		return
	}

	c.root.Draw(screen)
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

// build lays the console out: the lines it answered over the line typed, in a panel along the top
// of the screen.
//
//engine:simulation
func (c *Console) build() {
	c.log = ui.Label{Align: ui.AlignStart, Wrap: true, Text: c.logOf()}
	c.prompt = ui.Label{Align: ui.AlignStart, Text: c.promptOf()}
	c.root.Child = &ui.Anchor{Y: ui.AlignStart, X: ui.AlignFill, Child: &ui.Panel{Child: &ui.Column{
		Children: []ui.Widget{&c.log, &c.prompt},
		Align:    ui.AlignFill,
	}}}
}

// run runs the line, printing it and what it answered where it prints.
//
//engine:simulation
func (c *Console) run(line string, printed bool) {
	words := strings.Fields(line)
	if len(words) == 0 {
		return
	}

	answer := c.answer(words)
	if printed {
		c.print("> " + line)
		c.print(answer)
	}
}

// answer runs the command the words name and returns what it answered: the names of the commands
// for help, and that it knows none of another name.
//
//engine:simulation
func (c *Console) answer(words []string) string {
	if words[0] == "help" {
		return "commands: " + c.names()
	}

	at, found := c.find(words[0])
	if !found {
		return "unknown command: " + words[0]
	}

	return c.commands[at].run(words[1:])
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

	c.log.Text = c.logOf()
}

// logOf returns the text of the lines the console shows, or the hint to type help before any.
//
//engine:simulation
func (c *Console) logOf() string {
	if len(c.lines) == 0 {
		return "type help for the commands"
	}

	return strings.Join(c.lines, "\n")
}

// promptOf returns the line typed after the prompt, with the caret at its end.
//
//engine:simulation
func (c *Console) promptOf() string {
	return "> " + string(c.line) + "_"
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
