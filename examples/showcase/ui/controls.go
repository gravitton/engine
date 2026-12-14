package main

import (
	"strconv"

	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

// progressPeriod is how many ticks the progress bars take to fill and empty.
const progressPeriod = 240

// controls is the state of the controls page: what the game keeps of them and the widgets it
// changes.
type controls struct {
	toggle     ui.Button
	counter    ui.Button
	clicks     int
	sound      ui.Checkbox
	status     ui.Label
	levels     [3]ui.Checkbox
	level      ui.Label
	volume     ui.Slider
	value      ui.Label
	bars       [2]ui.ProgressBar
	ticks      int
	difficulty int
}

// difficulties are the names of the levels the radio buttons choose between.
var difficulties = [3]string{"Easy", "Normal", "Hard"}

// controlsPage returns the page of the controls: a toggle and a counting button, checkboxes, radio
// buttons made of checkboxes, sliders and progress bars.
func (s *showcase) controlsPage() ui.Widget {
	c := &s.controls
	c.toggle = ui.Button{Text: "Toggle", OnClick: func(*ui.Event) {
		c.toggle.Checked = !c.toggle.Checked
	}}
	c.counter = ui.Button{Text: "Clicked 0 times", OnClick: func(*ui.Event) {
		c.clicks++
		c.counter.Text = "Clicked " + strconv.Itoa(c.clicks) + " times"
	}}
	c.sound = ui.Checkbox{Text: "Sound", Checked: true, OnChange: func(*ui.Event) {
		c.status.Text = c.soundStatus()
	}}
	c.status = ui.Label{Text: c.soundStatus(), Style: &s.theme.muted}
	levels := &ui.Column{Spacing: 8, Align: ui.AlignStart}
	for i, name := range difficulties {
		c.levels[i] = ui.Checkbox{Text: name, OnChange: func(*ui.Event) {
			c.choose(i)
		}}
		levels.Children = append(levels.Children, &c.levels[i])
	}
	levels.Children = append(levels.Children, &c.level)
	c.level.Style = &s.theme.muted
	c.choose(1)
	c.volume = ui.Slider{Value: 40, Max: 100, Step: 5, Length: 150, OnChange: func(*ui.Event) {
		c.value.Text = c.volumeText()
	}}
	c.value = ui.Label{Text: c.volumeText(), Style: &s.theme.muted}
	c.bars[0] = ui.ProgressBar{Length: 120}
	c.bars[1] = ui.ProgressBar{Axis: geom.AxisVertical, Length: 90}

	return &ui.Column{
		Children: []ui.Widget{
			s.caption("Controls change what the game keeps in them, and call it back."),
			&ui.Row{
				Children: []ui.Widget{
					s.card("Buttons", &ui.Column{
						Children: []ui.Widget{&c.toggle, &c.counter, &ui.Button{Text: "Disabled", Disabled: true}},
						Spacing:  8,
						Align:    ui.AlignFill,
					}),
					s.card("Checkboxes", &ui.Column{
						Children: []ui.Widget{&c.sound, &c.status, &ui.Checkbox{Text: "Disabled", Disabled: true}},
						Spacing:  8,
						Align:    ui.AlignStart,
					}),
					s.card("Radio, of checkboxes", levels),
					s.card("Slider", &ui.Column{
						Children: []ui.Widget{&c.volume, &c.value, &ui.Slider{Value: 70, Max: 100, Length: 150, Disabled: true}},
						Spacing:  8,
						Align:    ui.AlignStart,
					}),
					s.card("Progress", &ui.Row{
						Children: []ui.Widget{&c.bars[0], &c.bars[1]},
						Spacing:  12,
					}),
				},
				Spacing: spacing,
				Align:   ui.AlignStart,
			},
		},
		Spacing: spacing,
		Align:   ui.AlignStart,
	}
}

// tick fills the progress bars a step and empties them again, over the period.
//
//engine:simulation
func (c *controls) tick() {
	c.ticks = (c.ticks + 1) % progressPeriod
	half := progressPeriod / 2
	value := float64(c.ticks) / float64(half)
	if c.ticks > half {
		value = float64(progressPeriod-c.ticks) / float64(half)
	}
	for i := range c.bars {
		c.bars[i].Value = value
	}
}

// choose checks the level at the index alone, as radio buttons do.
//
//engine:simulation
func (c *controls) choose(index int) {
	c.difficulty = index
	for i := range c.levels {
		c.levels[i].Checked = i == index
	}
	c.level.Text = "Difficulty: " + difficulties[index]
}

// soundStatus returns whether the sound is on.
//
//engine:simulation
func (c *controls) soundStatus() string {
	if c.sound.Checked {
		return "Sound is on"
	}

	return "Sound is off"
}

// volumeText returns the value of the volume.
//
//engine:simulation
func (c *controls) volumeText() string {
	return "Volume " + strconv.Itoa(int(c.volume.Value))
}
