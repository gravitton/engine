package main

import (
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

// lines returns the page of the columns and the rows: columns placing their children across them
// by each alignment, and rows placing theirs down them.
func (s *showcase) lines() ui.Widget {
	columns := &ui.Row{Spacing: spacing}
	for _, align := range []ui.Align{ui.AlignStart, ui.AlignCenter, ui.AlignEnd, ui.AlignFill} {
		columns.Children = append(columns.Children, s.card(align.String(), &ui.Column{
			Children: []ui.Widget{s.chip("a wide chip", &s.theme.chip), s.chip("mid", &s.theme.chip), s.chip("s", &s.theme.chip)},
			Spacing:  6,
			Align:    align,
		}))
	}

	rows := &ui.Row{Spacing: spacing}
	for _, align := range []ui.Align{ui.AlignStart, ui.AlignCenter, ui.AlignEnd, ui.AlignFill} {
		rows.Children = append(rows.Children, s.card(align.String(), &ui.Row{
			Children: []ui.Widget{s.chip("1", &s.theme.chip), s.chip("2", &s.theme.tall), s.chip("3", &s.theme.chip)},
			Spacing:  6,
			Align:    align,
		}))
	}

	return &ui.Column{
		Children: []ui.Widget{
			s.caption("A Column places its children down it and across it by its Align."),
			columns,
			s.caption("A Row places its children along it and down it by its Align."),
			rows,
		},
		Spacing: spacing,
		Align:   ui.AlignStart,
	}
}

// layouts returns the page of the other layouts: a grid, chips anchored over one area by an overlay,
// and expanded chips sharing a row by their weights.
func (s *showcase) layouts() ui.Widget {
	grid := &ui.Grid{Columns: 3, Spacing: 6, Align: ui.AlignFill}
	for _, text := range []string{"1", "two", "3", "four", "5", "the sixth"} {
		grid.Children = append(grid.Children, s.chip(text, &s.theme.chip))
	}

	anchored := &ui.Overlay{}
	for _, corner := range []struct {
		text string
		x, y ui.Align
	}{
		{"top left", ui.AlignStart, ui.AlignStart},
		{"top right", ui.AlignEnd, ui.AlignStart},
		{"center", ui.AlignCenter, ui.AlignCenter},
		{"bottom left", ui.AlignStart, ui.AlignEnd},
		{"bottom right", ui.AlignEnd, ui.AlignEnd},
	} {
		anchored.Children = append(anchored.Children, &ui.Anchor{Child: s.chip(corner.text, &s.theme.chip), X: corner.x, Y: corner.y})
	}

	shared := &ui.Panel{Style: &s.theme.card, Child: &ui.Column{
		Children: []ui.Widget{
			s.caption("Expanded children share what a row leaves, by their weights"),
			&ui.Row{
				Children: []ui.Widget{
					s.chip("fixed", &s.theme.chip),
					&ui.Expanded{Child: s.chip("weight one", &s.theme.chip)},
					&ui.Expanded{Child: s.chip("weight two", &s.theme.chip), Weight: 2},
				},
				Spacing: 6,
			},
		},
		Spacing: 8,
		Align:   ui.AlignFill,
	}}

	return &ui.Column{
		Children: []ui.Widget{
			s.caption("A Grid lines its children up in columns and rows; an Overlay lays them one over another."),
			&ui.Row{
				Children: []ui.Widget{
					s.card("Grid of three columns, filled", grid),
					s.card("Anchors over a Sized area", &ui.Sized{Child: anchored, Size: geom.Sz(320.0, 120)}),
				},
				Spacing: spacing,
				Align:   ui.AlignFill,
			},
			shared,
		},
		Spacing: spacing,
		Align:   ui.AlignFill,
	}
}

// caption returns the text as a caption at the start of the width it is given.
func (s *showcase) caption(text string) ui.Widget {
	return &ui.Row{Children: []ui.Widget{&ui.Label{Text: text, Style: &s.theme.muted}}}
}

// chip returns a small box of the style around the text.
func (s *showcase) chip(text string, style *ui.PanelStyle) ui.Widget {
	return &ui.Panel{Style: style, Child: &ui.Label{Text: text}}
}
