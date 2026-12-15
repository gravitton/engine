package main

import (
	"strconv"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

const (
	// quietest is the least volume of the slider, in decibels.
	quietest = -40
	// loudest is the most volume of the slider, in decibels.
	loudest = 0
	// decibelsWidth is the width kept for the volume beside its slider, so the screen keeps its
	// width whatever the volume is.
	decibelsWidth = 64.0
)

// settings is the screen of the settings of the player: the name, the volume and the sound, left by
// its back button, Escape or the east button of a gamepad.
type settings struct {
	app      *app
	root     ui.Root
	bindings *input.Bindings
	name     ui.TextField
	volume   ui.Slider
	decibels ui.Label
	sound    ui.Checkbox
	full     ui.Checkbox
	knock    ui.Button
	back     ui.Button
}

// newSettings returns the settings screen, showing the settings of the app.
func newSettings(game *app) *settings {
	s := &settings{app: game, bindings: backBindings()}
	s.decibels = ui.Label{Align: ui.AlignEnd}
	s.name = ui.TextField{Text: game.name, Width: 200, OnChange: s.rename}
	s.volume = ui.Slider{Value: game.volume, Min: quietest, Max: loudest, Step: 2, Length: 200, OnChange: s.setVolume}
	s.sound = ui.Checkbox{Text: "Sound", Checked: game.sound, OnChange: s.setSound}
	s.full = ui.Checkbox{Text: "Full screen", Checked: game.window.IsFullscreen(), OnChange: s.setFullscreen}
	s.knock = ui.Button{Text: "Play a sound", OnClick: s.playKnock}
	s.back = ui.Button{Text: "Back", Icon: game.theme.icons.back, OnClick: s.leave}
	column := &ui.Column{
		Children: []ui.Widget{&ui.Label{Text: "Settings", Style: &game.theme.title}, s.row("Name", &s.name)},
		Spacing:  spacing * 2,
		Align:    ui.AlignFill,
	}
	buttons := &ui.Row{Children: []ui.Widget{&ui.Spacer{}, &s.back}, Spacing: spacing}
	if game.features.Fullscreen {
		column.Children = append(column.Children, &s.full)
	}
	if game.features.Audio {
		volume := &ui.Row{Children: []ui.Widget{&s.volume, &ui.Sized{Child: &s.decibels, Size: geom.Sz(decibelsWidth, 0)}}, Spacing: spacing}
		column.Children = append(column.Children, s.row("Volume", volume), &s.sound)
		buttons.Children = append([]ui.Widget{&s.knock}, buttons.Children...)
	}
	column.Children = append(column.Children, buttons)
	s.root = ui.Root{Theme: game.theme.Theme, Child: &ui.Anchor{Child: &ui.Panel{Child: column}}}
	s.showVolume()

	return s
}

// Enter gives the focus to the name, so the keys and a gamepad start at it.
//
//engine:simulation
func (s *settings) Enter(*engine.Context) error {
	s.root.Focus(&s.name)

	return nil
}

func (s *settings) Bindings() *input.Bindings {
	return s.bindings
}

//engine:simulation
func (s *settings) Tick(context *engine.Context) {
	if context.Actions.Pressed.Contains(back) {
		context.Scenes.Pop()
	}

	s.root.Tick(context)
}

func (s *settings) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)
	s.root.Draw(screen)
}

// row returns the setting under its name, the name at the start of the row.
func (s *settings) row(name string, setting ui.Widget) ui.Widget {
	return &ui.Row{
		Children: []ui.Widget{&ui.Sized{Child: &ui.Label{Text: name, Align: ui.AlignStart}, Size: geom.Sz(90.0, 0)}, setting},
		Spacing:  spacing,
	}
}

//engine:simulation
func (s *settings) rename(*ui.Event) {
	s.app.name = s.name.Text
}

//engine:simulation
func (s *settings) setVolume(*ui.Event) {
	s.app.volume = s.volume.Value
	s.app.applyVolume()
	s.showVolume()
}

//engine:simulation
func (s *settings) setSound(*ui.Event) {
	s.app.sound = s.sound.Checked
	s.app.applyVolume()
	s.volume.Disabled = !s.sound.Checked
}

//engine:simulation
func (s *settings) setFullscreen(*ui.Event) {
	s.app.window.SetFullscreen(s.full.Checked)
}

//engine:simulation
func (s *settings) playKnock(*ui.Event) {
	s.app.audio.Play(s.app.knock, audio.Playback{})
}

//engine:simulation
func (s *settings) leave(event *ui.Event) {
	event.Context().Scenes.Pop()
}

// showVolume writes the volume beside its slider, in decibels.
//
//engine:simulation
func (s *settings) showVolume() {
	s.decibels.Text = strconv.Itoa(int(s.volume.Value)) + " dB"
}
