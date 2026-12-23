package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
)

// spacing is the space between the widgets of a column or a row, in points.
const spacing = 10

// showcase is the scene of the interface: a panel of a title, a row of palettes, a row of tabs and
// the page of the tab shown. Every widget that has a variant style points into theme, into which a
// palette chosen is copied, so a new palette restyles them all.
type showcase struct {
	themes   []*theme
	theme    *theme
	root     ui.Root
	palettes []*ui.Button
	tabs     []*ui.Button
	pages    ui.Stack
	log      eventLog
	listened ui.Listener
	controls controls
	story    ui.Scroll
	name     ui.TextField
	greeting ui.Label
	note     ui.TextArea
}

// page is a page of the showcase and the name of its tab.
type page struct {
	name    string
	content ui.Widget
}

// newShowcase returns the showcase in the first of the themes, showing its first page.
func newShowcase(themes []*theme, samples samples, loaded sprites) *showcase {
	s := &showcase{themes: themes, theme: &theme{}}
	*s.theme = *themes[0]

	pages := []page{
		{name: "Columns & rows", content: s.lines()},
		{name: "Grids & overlays", content: s.layouts()},
		{name: "Controls", content: s.controlsPage()},
		{name: "Text", content: s.texts()},
		{name: "Nine-slice", content: s.nineSlices(samples)},
		{name: "Assets", content: s.assetsPage(loaded)},
		{name: "Events", content: s.events()},
	}
	tabs := &ui.Row{Spacing: 6}
	for i, page := range pages {
		tab := &ui.Button{Text: page.name, OnClick: func(*ui.Event) {
			s.showPage(i)
		}}
		s.tabs = append(s.tabs, tab)
		tabs.Children = append(tabs.Children, tab)
		s.pages.Children = append(s.pages.Children, page.content)
	}

	header := &ui.Row{
		Children: []ui.Widget{&ui.Label{Text: "UI showcase", Style: &s.theme.title}, &ui.Spacer{}, &ui.Label{Text: "Palette", Style: &s.theme.muted}},
		Spacing:  spacing,
	}
	for i, theme := range themes {
		choice := &ui.Button{Text: theme.palette.name, OnClick: func(*ui.Event) {
			s.usePalette(i)
		}}
		s.palettes = append(s.palettes, choice)
		header.Children = append(header.Children, choice)
	}

	s.root = ui.Root{
		Child: &ui.Anchor{Child: &ui.Panel{Child: &ui.Column{
			Children: []ui.Widget{header, tabs, &s.pages},
			Spacing:  14,
			Align:    ui.AlignFill,
		}}},
		Observe: s.log.observe,
	}
	s.usePalette(0)
	s.showPage(0)

	return s
}

// Claim returns the mouse while the pointer is over the panel, so the field beneath makes no spark
// of a click on it.
//
//engine:simulation
func (s *showcase) Claim(state input.State) input.Set[input.Device] {
	return s.root.Claim(state)
}

//engine:simulation
func (s *showcase) Tick(context *engine.Context) {
	s.controls.tick()
	s.root.Tick(context)
}

func (s *showcase) Draw(screen *engine.Screen, alpha float64) {
	s.root.Draw(screen, alpha)
}

// showPage shows the page at the index, its tab drawn selected.
//
//engine:simulation
func (s *showcase) showPage(index int) {
	s.pages.Index = index
	s.selectOf(s.tabs, index)
}

// usePalette copies the theme of the palette at the index into the one the widgets point into, and
// gives it to the root, its button drawn selected.
//
//engine:simulation
func (s *showcase) usePalette(index int) {
	*s.theme = *s.themes[index]
	s.root.Theme = s.theme.Theme
	s.selectOf(s.palettes, index)
}

// selectOf draws the button at the index of the buttons selected, and the others in the theme.
//
//engine:simulation
func (s *showcase) selectOf(buttons []*ui.Button, index int) {
	for i, button := range buttons {
		button.Style = nil
		if i == index {
			button.Style = &s.theme.selected
		}
	}
}

// card returns a panel of the card style holding the content under its caption.
func (s *showcase) card(caption string, content ui.Widget) ui.Widget {
	return &ui.Panel{Style: &s.theme.card, Child: &ui.Column{
		Children: []ui.Widget{&ui.Label{Text: caption, Style: &s.theme.muted}, content},
		Spacing:  8,
		Align:    ui.AlignStart,
	}}
}
