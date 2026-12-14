package main

import (
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

// paragraph is the text the text page wraps.
const paragraph = "A label wraps its text at the spaces to the width it is given, and places each line across it by its alignment."

// texts returns the page of the text: a paragraph wrapped in three widths and alignments.
func (s *showcase) texts() ui.Widget {
	aligned := &ui.Row{Spacing: spacing, Align: ui.AlignStart}
	for _, align := range []ui.Align{ui.AlignStart, ui.AlignCenter, ui.AlignEnd} {
		label := &ui.Label{Text: paragraph, Align: align, Wrap: true}
		aligned.Children = append(aligned.Children, s.card(align.String(), &ui.Sized{Child: label, Size: geom.Sz(140.0, 0)}))
	}

	return &ui.Column{
		Children: []ui.Widget{s.caption("A Label wraps its lines to the width a Sized gives it, and aligns them."), aligned},
		Spacing:  spacing,
		Align:    ui.AlignStart,
	}
}
