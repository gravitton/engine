package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/ui"
)

// background is the color of the screens.
var background = draw.RGB(24, 24, 40)

// title is the first screen: the name of the game, a greeting of the player, and the buttons to
// play, to change the settings and to quit.
type title struct {
	app      *app
	root     ui.Root
	greeting ui.Label
	play     ui.Button
	settings ui.Button
	quit     ui.Button
	game     *play
	options  *settings
	popup    *popup
}

// newTitle returns the title of the game.
func newTitle(game *app) *title {
	t := &title{app: game, game: newPlay(game), options: newSettings(game)}
	t.popup = newPopup(game.theme, "Quit the game?", t.quitGame)
	t.play = ui.Button{Text: "Play", Icon: game.theme.icons.play, OnClick: t.playGame}
	t.settings = ui.Button{Text: "Settings", Icon: game.theme.icons.settings, OnClick: t.openSettings}
	t.quit = ui.Button{Text: "Quit", Icon: game.theme.icons.quit, OnClick: t.askToQuit}
	t.root = ui.Root{Theme: game.theme.Theme, Child: &ui.Anchor{Child: &ui.Panel{Child: &ui.Column{
		Children: []ui.Widget{
			&ui.Label{Text: "My Game", Style: &game.theme.title},
			&t.greeting,
			&t.play,
			&t.settings,
			&t.quit,
		},
		Spacing: spacing,
		Align:   ui.AlignFill,
	}}}}
	t.greet()

	return t
}

// Enter gives the focus to the play button, so the keys and a gamepad start at it.
//
//engine:simulation
func (t *title) Enter(*engine.Context) error {
	t.root.Focus(&t.play)

	return nil
}

// Pause lets go of the pointer and the focus as a screen goes above the title.
//
//engine:simulation
func (t *title) Pause(context *engine.Context) {
	t.root.Leave(context)
}

// Resume greets the player by the name the settings may have changed, and gives the focus back to
// the play button.
//
//engine:simulation
func (t *title) Resume(*engine.Context) {
	t.greet()
	t.root.Focus(&t.play)
}

//engine:simulation
func (t *title) Tick(context *engine.Context) {
	t.root.Tick(context)
}

func (t *title) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)
	t.root.Draw(screen)
}

// greet greets the player by name, or as a stranger without one.
//
//engine:simulation
func (t *title) greet() {
	if t.app.name == "" {
		t.greeting.Text = "Welcome, stranger"
		return
	}

	t.greeting.Text = "Welcome, " + t.app.name
}

//engine:simulation
func (t *title) playGame(event *ui.Event) {
	event.Context().Scenes.Push(t.game, engine.KeepNone)
}

//engine:simulation
func (t *title) openSettings(event *ui.Event) {
	event.Context().Scenes.Push(t.options, engine.KeepNone)
}

//engine:simulation
func (t *title) askToQuit(event *ui.Event) {
	event.Context().Scenes.Push(t.popup, engine.KeepBelowDrawn)
}

// quitGame pops the title, the last screen, which ends the game.
//
//engine:simulation
func (t *title) quitGame(context *engine.Context) {
	context.Scenes.Pop()
}
