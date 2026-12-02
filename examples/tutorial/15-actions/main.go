// Actions is a box on a floor steered by actions: moved by the arrows, A and D and the mouse
// buttons at once, jumping on Space, W or the up arrow, a jump pressed shortly before it lands
// buffered until it does. Escape opens a menu over the play, which goes on beneath it: the menu
// takes Escape, which closes it, and Space, which puts the box back at the start, and leaves the
// play the rest.
package main

import (
	"log/slog"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
)

const (
	side         = 40
	floorHeight  = 60
	runSpeed     = 5
	jumpSpeed    = 12
	gravity      = 0.5
	jumpBuffered = 8
	lineGap      = 16
)

const (
	_ input.Action = iota
	moveLeft
	moveRight
	jump
	openMenu
	closeMenu
	restart
)

const (
	orderFloor int32 = iota
	orderBox
	orderShade
	orderText
)

var (
	background = draw.RGB(24, 24, 40)
	slate      = draw.RGB(60, 60, 90)
	orange     = draw.RGB(240, 130, 60)
	shade      = draw.NRGBA(0, 0, 0, 160)
	unit       = draw.SolidSprite(geom.SzU(1))
)

func main() {
	if err := engine.Run(engine.Config{Title: "Actions"}, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	return newPlay(text.BasicFont(services.Textures)), nil
}

type play struct {
	bindings input.Bindings
	font     text.Font
	box      engine.Interpolated[geom.Point[float64]]
	fall     float64
}

func newPlay(font text.Font) *play {
	p := &play{font: font}
	p.bindings.BindKeys(moveLeft, input.KeyArrowLeft, input.KeyA)
	p.bindings.BindKeys(moveRight, input.KeyArrowRight, input.KeyD)
	p.bindings.BindMouseButtons(moveLeft, input.MouseButtonLeft)
	p.bindings.BindMouseButtons(moveRight, input.MouseButtonRight)
	p.bindings.BindKeys(jump, input.KeySpace, input.KeyW, input.KeyArrowUp)
	p.bindings.BindKeys(openMenu, input.KeyEscape)

	return p
}

func (p *play) Bindings() *input.Bindings {
	return &p.bindings
}

func (p *play) Tick(context *engine.Context) {
	actions := context.Actions
	reach := float64(context.Screen.Width-side) / 2
	box := p.box.Current()

	box.X = geom.Clamp(box.X+actions.Held.Sign(moveLeft, moveRight)*runSpeed, -reach, reach)
	p.fall += gravity
	box.Y = min(box.Y+p.fall, 0)
	if box.Y == 0 {
		p.fall = 0
		if actions.PressedWithin(jump, jumpBuffered) {
			p.fall = -jumpSpeed
		}
	}
	p.box.Set(box)

	if actions.Pressed.Contains(openMenu) {
		context.Scenes.Push(newMenu(p), engine.KeepBelowDrawn|engine.KeepBelowTicking)
	}
}

func (p *play) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(background)

	bounds := screen.Bounds()
	floor := bounds.Max.Y - floorHeight
	ground := geom.BoxFromMinMax(geom.Pt(bounds.Min.X, floor), bounds.Max)
	screen.Sprite(unit, ground.Matrix(), draw.Style{Order: orderFloor, Tint: slate})

	at := p.box.At(alpha, geom.Point[float64].Lerp).AddXY(bounds.Center().X, floor-side/2)
	screen.Sprite(draw.SolidSprite(geom.SzU(side)), geom.TranslationMatrix(at.XY()), draw.Style{Order: orderBox, Tint: orange})
}

// restart puts the box back at the start, standing still, with nothing drawn between.
func (p *play) restart() {
	p.box.Reset(geom.Point[float64]{})
	p.fall = 0
}

type menu struct {
	bindings input.Bindings
	play     *play
}

func newMenu(play *play) *menu {
	m := &menu{play: play}
	m.bindings.BindKeys(closeMenu, input.KeyEscape)
	m.bindings.BindKeys(restart, input.KeySpace)

	return m
}

func (m *menu) Bindings() *input.Bindings {
	return &m.bindings
}

func (m *menu) Tick(context *engine.Context) {
	pressed := context.Actions.Pressed
	switch {
	case pressed.Contains(restart):
		m.play.restart()
		context.Scenes.Pop()
	case pressed.Contains(closeMenu):
		context.Scenes.Pop()
	}
}

func (m *menu) Draw(screen *engine.Screen, _ float64) {
	bounds := screen.Bounds()
	screen.Sprite(unit, bounds.Matrix(), draw.Style{Order: orderShade, Tint: shade})

	middle := bounds.Center()
	m.centered(screen, "Escape  back to the play", middle.AddXY(0, -lineGap/2))
	m.centered(screen, "Space   start again", middle.AddXY(0, lineGap/2))
}

func (m *menu) centered(screen *engine.Screen, line string, center geom.Point[float64]) {
	corner := geom.BoxFromSize(m.play.font.Measure(line)).MoveTo(center).Min.Round()
	m.play.font.Draw(screen, line, geom.TranslationMatrix(corner.XY()), draw.Style{Order: orderText})
}
