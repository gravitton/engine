package main

import (
	"fmt"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

func (t *title) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)
	middle := screen.Bounds().Center()

	t.game.centered(screen, "ASTEROIDS", middle.Add(geom.Vec(0.0, -70)), titleScale, white)
	if t.ticks/titleBlink%2 == 0 {
		t.game.centered(screen, "PRESS SPACE OR CLICK", middle.Add(geom.Vec(0.0, 20)), 2, gold)
	}
	if t.result != "" {
		t.game.centered(screen, t.result, middle.Add(geom.Vec(0.0, 70)), 2, muted)
	}
	if t.game.best > 0 {
		t.game.centered(screen, fmt.Sprintf("BEST %d", t.game.best), middle.Add(geom.Vec(0.0, 100)), 2, muted)
	}
}

func (p *play) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(background)
	camera, sight := p.view(screen.Size(), alpha)
	p.lens.Look(screen, camera)

	p.stars.draw(screen, camera)
	p.drawCrystals(&p.lens, sight, alpha)
	p.drawRocks(&p.lens, sight, alpha)
	p.drawShots(&p.lens, sight, alpha)
	p.drawShip(&p.lens, sight, alpha)
	p.drawStatus(screen)
}

// drawCrystals fills the crystals, each copy the sight shows.
func (p *play) drawCrystals(view *engine.View, sight geom.Box[float64], alpha float64) {
	p.path.Reset()
	for i := range p.crystals {
		c := &p.crystals[i]
		if !c.isShown() {
			continue
		}
		p.copies = world.appendCopies(p.copies[:0], c.positionAt(alpha), crystalRadius, sight)
		for _, at := range p.copies {
			c.outline(&p.path, at)
		}
	}
	view.Fill(&p.path, geom.IdentityMatrix[float64](), draw.Style{Order: orderCrystal, Tint: teal})
}

// drawRocks fills and strokes the outline of every rock, turned and at its size, each copy the
// sight shows.
func (p *play) drawRocks(view *engine.View, sight geom.Box[float64], alpha float64) {
	for i := range p.rocks {
		r := &p.rocks[i]
		p.path.Reset()
		r.outline(&p.path)

		radius, angle := r.radius(), r.angleAt(alpha)
		p.copies = world.appendCopies(p.copies[:0], r.positionAt(alpha), radius*smoothest, sight)
		for _, at := range p.copies {
			transform := geom.TRSMatrix(at.X, at.Y, angle, radius, radius)
			view.Fill(&p.path, transform, draw.Style{Order: orderRock, Tint: slate})
			view.Stroke(&p.path, draw.Stroke{Width: lineWidth / radius, Join: draw.JoinRound}, transform, draw.Style{Order: orderRock, Tint: ash})
		}
	}
}

// drawShots fills the shots, each copy the sight shows.
func (p *play) drawShots(view *engine.View, sight geom.Box[float64], alpha float64) {
	p.path.Reset()
	for i := range p.shots {
		p.copies = world.appendCopies(p.copies[:0], p.shots[i].positionAt(alpha), shotRadius, sight)
		for _, at := range p.copies {
			p.path.Circle(geom.Circ(at, shotRadius))
		}
	}
	view.Fill(&p.path, geom.IdentityMatrix[float64](), draw.Style{Order: orderShot, Tint: gold})
}

// drawShip strokes the ship with its flame and its shield, blinking while it is shielded, or the
// ring of its burst while it is down, each copy the sight shows.
func (p *play) drawShip(view *engine.View, sight geom.Box[float64], alpha float64) {
	s := &p.ship
	p.copies = world.appendCopies(p.copies[:0], s.positionAt(alpha), burstRadius, sight)
	if !s.isFlying() {
		p.drawBurst(view)

		return
	}
	if s.shielded > 0 && p.ticks%blinkTicks >= blinkTicks/2 {
		return
	}

	p.path.Reset()
	s.outline(&p.path)
	p.flames.Reset()
	s.flame(&p.flames, p.ticks)
	angle := s.angleAt(alpha)
	for _, at := range p.copies {
		transform := geom.TRSMatrix(at.X, at.Y, angle, 1, 1)
		view.Fill(&p.flames, transform, draw.Style{Order: orderShip, Tint: orange})
		view.Fill(&p.path, transform, draw.Style{Order: orderShip, Tint: background})
		view.Stroke(&p.path, draw.Stroke{Width: lineWidth, Join: draw.JoinRound}, transform, draw.Style{Order: orderShip, Tint: white})
		if s.shielded > 0 {
			p.drawRing(view, at, shieldRadius, teal)
		}
	}
}

// drawBurst strokes the ring of the ship's burst at each copy, widening and fading as it comes
// back.
func (p *play) drawBurst(view *engine.View) {
	gone := 1 - float64(p.ship.down)/downTicks
	tint := orange.WithAlpha(1 - gone)
	for _, at := range p.copies {
		p.drawRing(view, at, burstRadius*gone, tint)
	}
}

// drawRing strokes a circle of the radius about the point.
func (p *play) drawRing(view *engine.View, at geom.Point[float64], radius float64, tint draw.Color) {
	p.path.Reset()
	p.path.Circle(geom.Circ(at, radius))
	view.Stroke(&p.path, draw.Stroke{Width: lineWidth}, geom.IdentityMatrix[float64](), draw.Style{Order: orderShip, Tint: tint})
}

// drawStatus draws the score, the lives, the wave and the crystals collected in the top left
// corner, the next wave in the middle in the calm before it, and a line of help at the bottom.
func (p *play) drawStatus(screen *engine.Screen) {
	status := fmt.Sprintf("SCORE %d   LIVES %d   WAVE %d   CRYSTALS %d", p.score, p.lives, p.wave, p.collected)
	p.game.font.Draw(screen, status, geom.TopLeft, geom.TranslationMatrix[float64](margin, margin), draw.Style{Order: orderText, Tint: white})

	bounds := screen.Bounds()
	if p.calm > 0 {
		p.game.centered(screen, fmt.Sprintf("WAVE %d", p.wave), bounds.Center(), 1, gold)
	}

	bottom := bounds.Max.Y - margin - p.game.font.LineHeight()
	p.game.font.Draw(screen, help, geom.TopLeft, geom.TranslationMatrix[float64](margin, bottom), draw.Style{Order: orderText, Tint: muted})
}
