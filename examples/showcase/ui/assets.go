package main

import (
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

// assetsPage returns the page of the assets: a panel of the Kenney sheet stretched as a nine-slice,
// its divider, its icons tinted by the palette, and a button with an icon.
func (s *showcase) assetsPage(sprites sprites) ui.Widget {
	icons := &ui.Row{Spacing: 12}
	for _, icon := range sprites.icons {
		icons.Children = append(icons.Children, &ui.Image{NineSlice: icon, Size: geom.SzU(40.0), Style: &s.theme.icon})
	}

	return &ui.Column{
		Children: []ui.Widget{
			s.caption("Sprites of a sheet read by atlas: white, so a style tints them in the palette."),
			&ui.Row{
				Children: []ui.Widget{
					&ui.Panel{Style: &s.theme.kenney, Child: &ui.Sized{
						Child: &ui.Label{Text: "A panel of 48 by 48 texels stretched as a nine-slice.", Align: ui.AlignStart, Wrap: true},
						Size:  geom.Sz(220.0, 0),
					}},
					s.card("icons, tinted and read texel by texel", &ui.Column{
						Children: []ui.Widget{icons, &ui.Image{NineSlice: sprites.divider, Size: geom.Sz(300.0, 22), Style: &s.theme.icon}},
						Spacing:  12,
						Align:    ui.AlignStart,
					}),
					s.card("a button with an icon", &ui.Button{Text: "Roll", Icon: sprites.dice}),
				},
				Spacing: spacing,
				Align:   ui.AlignStart,
			},
		},
		Spacing: spacing,
		Align:   ui.AlignStart,
	}
}
