package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const (
	mapWidth     = 300
	mapDot       = 2.5
	mapShipScale = 0.6
)

// minimap shows the whole world while the map is held, over the play going on beneath it: the
// world of the size the map draws, centered on the ship, so every body is drawn at its copy
// nearest the ship and the map never cuts one at an edge, with the view of the camera outlined.
type minimap struct {
	play     *play
	bindings input.Bindings
	path     draw.Path
}

func newMinimap(p *play) *minimap {
	m := &minimap{play: p}
	m.bindings.BindKeys(showMap, input.KeyTab)

	return m
}

func (m *minimap) Bindings() *input.Bindings {
	return &m.bindings
}

func (m *minimap) Tick(context *engine.Context) {
	if !context.Actions.Held.Contains(showMap) {
		context.Scenes.Pop()
	}
}

func (m *minimap) Draw(screen *engine.Screen, alpha float64) {
	p := m.play
	scale := mapWidth / world.bounds.Width()
	frame := geom.BoxFromSize(world.bounds.Size().Scale(scale))
	frame = frame.AlignTo(geom.TopRight, screen.Bounds().Anchor(geom.TopRight).Add(geom.Vec[float64](-margin, margin)))

	ship := p.ship.positionAt(alpha)
	mapping := geom.TranslationMatrix(frame.Center().XY()).Scale(scale, scale).Translate(-ship.X, -ship.Y)

	m.path.Reset()
	m.path.Box(frame)
	screen.Fill(&m.path, geom.IdentityMatrix[float64](), draw.Style{Order: orderMap, Tint: backdrop})
	screen.Stroke(&m.path, draw.Stroke{Width: 1}, geom.IdentityMatrix[float64](), draw.Style{Order: orderMapBody, Tint: muted})

	m.path.Reset()
	for i := range p.rockCount {
		r := &p.rocks[i]
		m.path.Circle(geom.Circ(world.nearest(r.positionAt(alpha), ship), r.radius()))
	}
	screen.Fill(&m.path, mapping, draw.Style{Order: orderMapBody, Tint: ash})

	m.path.Reset()
	for i := range p.crystalCount {
		m.path.Circle(geom.Circ(world.nearest(p.crystals[i].positionAt(alpha), ship), mapDot/scale))
	}
	screen.Fill(&m.path, mapping, draw.Style{Order: orderMapBody, Tint: teal})

	camera, _ := p.view(screen.Size(), alpha)
	m.path.Reset()
	m.path.Rectangle(camera.WorldView(screen.Size()).Translate(world.nearest(camera.Center, ship).Subtract(camera.Center)))
	screen.Stroke(&m.path, draw.Stroke{Width: 1 / scale}, mapping, draw.Style{Order: orderMapBody, Tint: muted})

	if p.ship.isFlying() {
		m.path.Reset()
		p.ship.outline(&m.path)
		size := mapShipScale / scale
		transform := mapping.Multiply(geom.TRSMatrix(ship.X, ship.Y, p.ship.angleAt(alpha), size, size))
		screen.Fill(&m.path, transform, draw.Style{Order: orderMapBody, Tint: white})
	}
}
