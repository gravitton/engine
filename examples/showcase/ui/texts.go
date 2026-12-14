package main

import (
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

// paragraph is the text the text page wraps.
const paragraph = "A label wraps its text at the spaces to the width it is given, and places each line across it by its alignment."

// story is the text the text page scrolls.
const story = `The interface is a tree of plain structs the game keeps. The root lays it out every tick, hands the pointer and the keys to its handlers, and draws it as it was laid out.

A scroll shows its child through a window of its own size, clipped there, and the wheel over it moves the child up and down. A scroll at its end leaves the wheel to the scroll holding it.

Nothing here allocates in a tick: the lines are slices of the text, and the clip is a box each widget is drawn within.`

// texts returns the page of the text: a paragraph wrapped in three widths and alignments, a longer
// text in a scroll, a field that greets the name typed into it, and an area of lines to type.
func (s *showcase) texts() ui.Widget {
	aligned := &ui.Row{Spacing: spacing, Align: ui.AlignStart}
	for _, align := range []ui.Align{ui.AlignStart, ui.AlignCenter, ui.AlignEnd} {
		label := &ui.Label{Text: paragraph, Align: align, Wrap: true}
		aligned.Children = append(aligned.Children, s.card(align.String(), &ui.Sized{Child: label, Size: geom.Sz(140.0, 0)}))
	}

	s.story = ui.Scroll{Child: &ui.Label{Text: story, Align: ui.AlignStart, Wrap: true}, Size: geom.Sz(280.0, 200)}
	s.greeting = ui.Label{Text: "Hello, stranger", Align: ui.AlignStart, Wrap: true, Style: &s.theme.muted}
	s.name = ui.TextField{Width: 200, OnChange: func(*ui.Event) {
		s.greet()
	}}
	s.note = ui.TextArea{Text: "Enter breaks a line here; a long one wraps to the width.\nThe wheel scrolls the lines past the bottom, and the caret moving brings its line back.", Size: geom.Sz(220.0, 60)}

	return &ui.Column{
		Children: []ui.Widget{
			s.caption("A Label wraps and aligns its lines; a Scroll shows what is longer than its room."),
			&ui.Row{
				Children: []ui.Widget{aligned, s.card("scrolled by the wheel", &s.story)},
				Spacing:  spacing,
				Align:    ui.AlignStart,
			},
			&ui.Row{
				Children: []ui.Widget{
					s.card("a TextField a press gives the focus to, typed into", &ui.Row{
						Children: []ui.Widget{&s.name, &ui.Sized{Child: &s.greeting, Size: geom.Sz(160.0, 0)}},
						Spacing:  spacing,
					}),
					s.card("a TextArea of lines, broken by Enter, scrolled by the wheel", &s.note),
				},
				Spacing: spacing,
				Align:   ui.AlignStart,
			},
		},
		Spacing: spacing,
		Align:   ui.AlignStart,
	}
}

// greet greets whoever the name field names.
//
//engine:simulation
func (s *showcase) greet() {
	if s.name.Text == "" {
		s.greeting.Text = "Hello, stranger"
		return
	}

	s.greeting.Text = "Hello, " + s.name.Text
}
