//engine:simulation

package main

import (
	"strconv"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

const (
	// nameWidth is the width kept for the name of a volume before its slider, so the sliders line up.
	nameWidth = 72.0
	// decibelsWidth is the width kept for a volume beside its slider, so the screen keeps its width
	// whatever the volume is.
	decibelsWidth = 64.0
)

// settings is the screen of the settings of the profile: the volumes of the music and the effects,
// the sound and the window, left by its back button, Escape or the east button of a gamepad, which
// writes the profile to its file.
type settings struct {
	game     *game
	root     ui.Root
	bindings *input.Bindings
	name     ui.Label
	music    volume
	effects  volume
	sound    ui.Checkbox
	full     ui.Checkbox
	back     ui.Button
}

// newSettings returns the settings screen, showing the settings of the profile, and of them those
// the driver provides.
func newSettings(g *game) *settings {
	s := &settings{game: g, bindings: backBindings()}
	s.music = newVolume(g.profile.music, !g.profile.sound, s.setMusic)
	s.effects = newVolume(g.profile.effects, !g.profile.sound, s.setEffects)
	s.sound = ui.Checkbox{Text: "Sound", Checked: g.profile.sound, OnChange: s.setSound}
	s.full = ui.Checkbox{Text: "Full screen", Checked: g.window.IsFullscreen(), OnChange: s.setFullscreen}
	s.back = ui.Button{Text: "Back", OnClick: s.leave}

	s.name = ui.Label{Text: "Settings"}
	column := &ui.Column{Children: []ui.Widget{&s.name}, Spacing: spacing * 2, Align: ui.AlignFill}
	if g.features.Audio {
		column.Children = append(column.Children, s.music.row("Music"), s.effects.row("Effects"), &s.sound)
	}
	if g.features.Fullscreen {
		column.Children = append(column.Children, &s.full)
	}
	column.Children = append(column.Children, &s.back)
	s.root = ui.Root{Child: &ui.Anchor{Child: &ui.Panel{Child: column}}}

	return s
}

// Enter shows whether the window fills the display, which the player may have changed outside the
// game, and gives the focus to the back button, so the keys and a gamepad start at it.
func (s *settings) Enter(*engine.Context) error {
	s.full.Checked = s.game.window.IsFullscreen()
	s.root.Focus(&s.back)

	return nil
}

func (s *settings) Bindings() *input.Bindings {
	return s.bindings
}

// Tick closes the settings on their action, and lays them out in the theme loaded last and handles
// their input.
func (s *settings) Tick(context *engine.Context) {
	if context.Actions.Pressed.Contains(back) {
		s.close(context)
	}

	look := s.game.theme.Get(s.game.assets)
	s.root.Theme, s.name.Style = look.Theme, &look.title
	s.root.Tick(context)
}

func (s *settings) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(night)
	s.root.Draw(screen)
}

func (s *settings) setMusic(*ui.Event) {
	s.game.profile.music = s.music.slider.Value
	s.game.applyVolume()
	s.music.show()
}

func (s *settings) setEffects(*ui.Event) {
	s.game.profile.effects = s.effects.slider.Value
	s.game.applyVolume()
	s.effects.show()
}

func (s *settings) setSound(*ui.Event) {
	s.game.profile.sound = s.sound.Checked
	s.game.applyVolume()
	s.music.slider.Disabled = !s.sound.Checked
	s.effects.slider.Disabled = !s.sound.Checked
}

func (s *settings) setFullscreen(*ui.Event) {
	s.game.window.SetFullscreen(s.full.Checked)
}

func (s *settings) leave(event *ui.Event) {
	s.close(event.Context())
}

// close writes the profile to its file and leaves the settings for the screen below.
func (s *settings) close(context *engine.Context) {
	context.Saves.Write(profileName, s.game.profile.encoder())
	context.Scenes.Pop()
}

// volume is the slider of a volume of the profile and the decibels written beside it.
type volume struct {
	slider   ui.Slider
	decibels ui.Label
}

// newVolume returns the slider of the volume in steps of two decibels, disabled or not, telling
// the function of every change.
func newVolume(decibels float64, disabled bool, changed func(*ui.Event)) volume {
	v := volume{decibels: ui.Label{Align: ui.AlignEnd}}
	v.slider = ui.Slider{Value: decibels, Min: quietest, Max: loudest, Step: 2, Length: 200, Disabled: disabled, OnChange: changed}
	v.show()

	return v
}

// row returns the row of the volume: its name, its slider and its decibels.
func (v *volume) row(name string) ui.Widget {
	label := &ui.Sized{Child: &ui.Label{Text: name}, Size: geom.Sz(nameWidth, 0)}
	decibels := &ui.Sized{Child: &v.decibels, Size: geom.Sz(decibelsWidth, 0)}

	return &ui.Row{Children: []ui.Widget{label, &v.slider, decibels}, Spacing: spacing}
}

// show writes the volume beside its slider, in decibels.
func (v *volume) show() {
	v.decibels.Text = strconv.Itoa(int(v.slider.Value)) + " dB"
}
