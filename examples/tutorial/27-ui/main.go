// UI is a menu in a panel in the middle of the screen: a title, a crate stretched as a nine-slice,
// which a right click takes a crate away with, a count of crates beside a small crate, a row of two
// buttons, which add a crate and take them all away once a popup above the dimmed menu confirms it,
// and a button that quits.
package main

import (
	"bytes"
	_ "embed"
	"image/png"
	"log/slog"
	"os"
	"strconv"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

var (
	//go:embed assets/crate.png
	crate []byte
	//go:embed assets/go-regular.ttf
	goRegular []byte
)

const (
	fontSize = 20
	spacing  = 10
	iconSize = 32.0
)

var background = draw.RGB(24, 24, 40)

func main() {
	if err := engine.Run(engine.Config{Title: "UI"}, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	parsed, err := opentype.Parse(goRegular)
	if err != nil {
		return nil, err
	}
	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: fontSize, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil, err
	}
	picture, err := png.Decode(bytes.NewReader(crate))
	if err != nil {
		return nil, err
	}

	theme := newTheme(services.Textures, text.FontFromFace(face, services.Textures, text.ASCII))
	image := ui.NineSlice{Sprite: services.Textures.CreateFromImage(picture).Sprite(), Insets: geom.PadU(3)}

	return newMenu(theme, image), nil
}

type menu struct {
	root   ui.Root
	crate  ui.Image
	icon   ui.Image
	count  ui.Label
	add    ui.Button
	clear  ui.Button
	quit   ui.Button
	popup  *popup
	crates int
}

func newMenu(theme *theme, image ui.NineSlice) *menu {
	m := &menu{}
	m.popup = newPopup(theme, "Clear every crate?", m.clearCrates)
	m.crate = ui.Image{NineSlice: image, Size: geom.Sz(240.0, 48)}
	m.icon = ui.Image{NineSlice: image, Size: geom.Sz(iconSize, iconSize)}
	m.add = ui.Button{Text: "Add a crate", OnClick: m.addCrate}
	m.clear = ui.Button{Text: "Clear", OnClick: m.askToClear}
	m.quit = ui.Button{Text: "Quit", OnClick: m.quitGame}
	m.root = ui.Root{Theme: theme.Theme, Child: &ui.Anchor{Child: &ui.Panel{Child: &ui.Column{
		Children: []ui.Widget{
			&ui.Label{Text: "Crates"},
			&ui.Listener{Child: &m.crate, OnEvent: m.takeCrate},
			&ui.Row{Children: []ui.Widget{&m.icon, &m.count}, Spacing: spacing},
			&ui.Row{Children: []ui.Widget{&m.add, &m.clear}, Spacing: spacing},
			&m.quit,
		},
		Spacing: spacing,
	}}}}
	m.show()

	return m
}

//engine:simulation
func (m *menu) Tick(context *engine.Context) {
	m.root.Tick(context)
}

func (m *menu) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)
	m.root.Draw(screen)
}

// Pause leaves the interface of the menu as the popup goes above it, so the button that opened it is
// not drawn hovered beneath.
//
//engine:simulation
func (m *menu) Pause(context *engine.Context) {
	m.root.Leave(context)
}

//engine:simulation
func (m *menu) addCrate(*ui.Event) {
	m.crates++
	m.show()
}

//engine:simulation
func (m *menu) takeCrate(event *ui.Event) {
	if event.Kind != ui.EventClick || event.Button != input.MouseButtonRight || m.crates == 0 {
		return
	}

	m.crates--
	m.show()
}

//engine:simulation
func (m *menu) askToClear(event *ui.Event) {
	event.Context().Scenes.Push(m.popup, engine.KeepBelowDrawn)
}

//engine:simulation
func (m *menu) clearCrates() {
	m.crates = 0
	m.show()
}

//engine:simulation
func (m *menu) quitGame(event *ui.Event) {
	event.Context().Scenes.Pop()
}

//engine:simulation
func (m *menu) show() {
	m.count.Text = "Crates: " + strconv.Itoa(m.crates)
	m.clear.Disabled = m.crates == 0
}

type popup struct {
	root      ui.Root
	yes       ui.Button
	no        ui.Button
	confirmed func()
}

func newPopup(theme *theme, question string, confirmed func()) *popup {
	p := &popup{confirmed: confirmed}
	p.yes = ui.Button{Text: "Yes", OnClick: p.confirm}
	p.no = ui.Button{Text: "No", OnClick: p.close}
	p.root = ui.Root{Theme: theme.Theme, Child: &ui.Panel{Style: &theme.dim, Child: &ui.Anchor{Child: &ui.Panel{Child: &ui.Column{
		Children: []ui.Widget{
			&ui.Label{Text: question},
			&ui.Row{Children: []ui.Widget{&p.yes, &p.no}, Spacing: spacing},
		},
		Spacing: spacing,
	}}}}}

	return p
}

//engine:simulation
func (p *popup) Tick(context *engine.Context) {
	p.root.Tick(context)
}

func (p *popup) Draw(screen *engine.Screen, _ float64) {
	p.root.Draw(screen)
}

//engine:simulation
func (p *popup) confirm(event *ui.Event) {
	p.confirmed()
	p.close(event)
}

//engine:simulation
func (p *popup) close(event *ui.Event) {
	event.Context().Scenes.Pop()
}
