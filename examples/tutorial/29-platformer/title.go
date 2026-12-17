//engine:simulation

package main

import (
	"strconv"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/snapshot"
	"github.com/gravitton/engine/ui"
)

// title is the first screen: the name of the game, how the last run ended once one has, and the
// buttons to continue from the level reached, to start anew, to change the settings and to quit.
type title struct {
	game     *game
	root     ui.Root
	column   ui.Column
	name     ui.Label
	result   ui.Label
	proceed  ui.Button
	start    ui.Button
	settings ui.Button
	quit     ui.Button
}

// newTitle returns the title of the game.
func newTitle(g *game) *title {
	t := &title{game: g}
	t.name = ui.Label{Text: "PLATFORMER"}
	t.proceed = ui.Button{OnClick: t.continueGame}
	t.start = ui.Button{Text: "New game", OnClick: t.startGame}
	t.settings = ui.Button{Text: "Settings", OnClick: t.openSettings}
	t.quit = ui.Button{Text: "Quit", OnClick: t.quitGame}
	t.column = ui.Column{Spacing: spacing, Align: ui.AlignFill}
	t.root = ui.Root{Child: &ui.Anchor{Child: &ui.Panel{Child: &t.column}}}

	return t
}

// after returns the title showing how the run before it ended.
func (t *title) after(result string) *title {
	t.result.Text = result

	return t
}

// Snapshot passes the profile the title lists its buttons by and a run changes, and how the last
// run ended, so a replay of a run started from another profile diverges at once rather than
// pressing another button.
func (t *title) Snapshot(stream *snapshot.Stream) {
	stream.Value(&t.game.profile)
	stream.Text(&t.result.Text)
}

// Enter lists the buttons the profile allows, gives the focus to the first and plays the tune of
// the title.
func (t *title) Enter(*engine.Context) error {
	t.list()
	t.game.playTune(t.game.tunes.title)

	return nil
}

// Pause lets go of the pointer and the focus as a screen goes above the title.
func (t *title) Pause(context *engine.Context) {
	t.root.Leave(context)
}

// Resume lists the buttons again, the profile changed by the run or the settings above, and plays
// the tune of the title again after a run, which leaves it playing after the settings.
func (t *title) Resume(*engine.Context) {
	t.list()
	t.game.playTune(t.game.tunes.title)
}

// Tick lays the title out in the theme loaded last and handles its input.
func (t *title) Tick(context *engine.Context) {
	look := t.game.theme.Get(t.game.assets)
	t.root.Theme, t.name.Style = look.Theme, &look.title
	t.root.Tick(context)
}

func (t *title) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(night)
	t.root.Draw(screen)
}

// list lays out the title: its name, the result of the last run where there is one, the button to
// continue where some levels are cleared and others left, and the other buttons, the first of them
// focused.
func (t *title) list() {
	t.column.Children = append(t.column.Children[:0], &t.name)
	if t.result.Text != "" {
		t.column.Children = append(t.column.Children, &t.result)
	}

	first := &t.start
	if t.game.profile.hasProgress() {
		t.proceed.Text = "Continue from cave " + strconv.Itoa(t.game.profile.cleared+1)
		t.column.Children = append(t.column.Children, &t.proceed)
		first = &t.proceed
	}
	t.column.Children = append(t.column.Children, &t.start, &t.settings, &t.quit)
	t.root.Focus(first)
}

func (t *title) continueGame(event *ui.Event) {
	event.Context().Scenes.Push(t.game.play.from(t.game.profile.cleared), engine.KeepNone)
}

func (t *title) startGame(event *ui.Event) {
	event.Context().Scenes.Push(t.game.play.from(0), engine.KeepNone)
}

func (t *title) openSettings(event *ui.Event) {
	event.Context().Scenes.Push(t.game.settings, engine.KeepNone)
}

// quitGame pops the title, the last screen, which ends the game.
func (t *title) quitGame(event *ui.Event) {
	event.Context().Scenes.Pop()
}
