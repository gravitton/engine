// UI is the menu of a game: its name and the buttons to play, to step the difficulty and to quit,
// a tree of widgets drawn in a flat theme and driven by the mouse, the keys or a gamepad.
package main

import (
	_ "embed"
	"log/slog"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	"github.com/gravitton/engine/ui"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

//go:embed assets/go-regular.ttf
var goRegular []byte

const (
	fontSize = 20
	spacing  = 10
)

// The actions the play binds.
const (
	_ input.Action = iota
	// back leaves the play for the menu.
	back
)

var (
	// background is the color of the screens.
	background = draw.RGB(24, 24, 40)
	// accent is the color of the controls under the pointer and of the name of the game.
	accent = draw.RGB(120, 150, 230)
	// difficulties are the difficulties the menu steps through, in order.
	difficulties = []string{"Easy", "Normal", "Hard"}
)

func main() {
	if err := engine.Run(engine.Config{Title: "UI"}, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	parsed, err := opentype.Parse(goRegular)
	if err != nil {
		return nil, err
	}
	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{
		Size:    fontSize,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil, err
	}
	typeface := text.FontFromFace(face, services.Textures, text.ASCII)
	theme := ui.FlatTheme(services.Textures, ui.FlatThemeOptions{
		Font:       typeface,
		Text:       draw.RGB(230, 232, 240),
		Disabled:   draw.RGB(110, 116, 136),
		Background: draw.RGB(36, 40, 60),
		Surface:    draw.RGB(52, 60, 84),
		Field:      draw.RGB(18, 20, 32),
		Border:     draw.RGB(72, 82, 112),
		Accent:     accent,
		Width:      1,
		Radius:     6,
	})

	return newMenu(theme, ui.LabelStyle{Font: typeface, Tint: accent}), nil
}

// menu is the first screen: the name of the game in its own style, and the buttons to play, to step
// the difficulty and to quit.
type menu struct {
	root       ui.Root
	name       ui.LabelStyle
	play       ui.Button
	difficulty ui.Button
	quit       ui.Button
	chosen     int
	game       *play
}

// newMenu returns the menu in the theme, the name of the game in its style, at the middle
// difficulty.
func newMenu(theme ui.Theme, name ui.LabelStyle) *menu {
	m := &menu{name: name, chosen: 1, game: newPlay(theme)}
	m.play = ui.Button{Text: "Play", OnClick: m.playGame}
	m.difficulty = ui.Button{OnClick: m.stepDifficulty}
	m.quit = ui.Button{Text: "Quit", OnClick: m.quitGame}
	m.root = ui.Root{Theme: theme, Child: &ui.Anchor{Child: &ui.Panel{Child: &ui.Column{
		Children: []ui.Widget{
			&ui.Label{Text: "My Game", Style: &m.name},
			&m.play,
			&m.difficulty,
			&m.quit,
		},
		Spacing: spacing,
		Align:   ui.AlignFill,
	}}}}
	m.show()

	return m
}

// Enter gives the focus to the play button, so Enter or a gamepad plays straight away.
//
//engine:simulation
func (m *menu) Enter(*engine.Context) error {
	m.root.Focus(&m.play)

	return nil
}

// Resume gives the focus back to the play button.
//
//engine:simulation
func (m *menu) Resume(*engine.Context) {
	m.root.Focus(&m.play)
}

//engine:simulation
func (m *menu) Tick(context *engine.Context) {
	m.root.Tick(context)
}

func (m *menu) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)
	m.root.Draw(screen)
}

//engine:simulation
func (m *menu) playGame(event *ui.Event) {
	m.game.line.Text = "Playing on " + difficulties[m.chosen] + ": Escape returns to the menu."
	event.Context().Scenes.Push(m.game, engine.KeepNone)
}

// stepDifficulty steps to the next difficulty, from the hardest back to the easiest.
//
//engine:simulation
func (m *menu) stepDifficulty(*ui.Event) {
	m.chosen = (m.chosen + 1) % len(difficulties)
	m.show()
}

// quitGame pops the menu, the last screen, which ends the game.
//
//engine:simulation
func (m *menu) quitGame(event *ui.Event) {
	event.Context().Scenes.Pop()
}

// show writes the difficulty chosen on its button.
//
//engine:simulation
func (m *menu) show() {
	m.difficulty.Text = "Difficulty: " + difficulties[m.chosen]
}

// play is where the game would be: a line of the difficulty chosen and of how to return to the
// menu, by Escape or the east button of a gamepad.
type play struct {
	root     ui.Root
	line     ui.Label
	bindings input.Bindings
}

// newPlay returns the screen of play in the theme.
func newPlay(theme ui.Theme) *play {
	p := &play{}
	p.root = ui.Root{Theme: theme, Unfocusable: true, Child: &ui.Anchor{Child: &p.line}}
	p.bindings.BindKeys(back, input.KeyEscape)
	p.bindings.BindGamepad(back, input.GamepadButtonEast)

	return p
}

func (p *play) Bindings() *input.Bindings {
	return &p.bindings
}

//engine:simulation
func (p *play) Tick(context *engine.Context) {
	if context.Actions.Pressed.Contains(back) {
		context.Scenes.Pop()
	}

	p.root.Tick(context)
}

func (p *play) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)
	p.root.Draw(screen)
}
