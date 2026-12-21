package main

import (
	"math"
	"strconv"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/debug"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

const (
	// lampScale is how large the light of the hero is drawn, a texel of its picture to pixels.
	lampScale = 7
	// sparkScale is how large the light of a coin or a shot is drawn.
	sparkScale = 1.5
	// flagScale is how large the light of the flag is drawn.
	flagScale = 3
	// blinkTicks is how long a hero that cannot be hurt is drawn and hidden for in turn.
	blinkTicks = 4
	// bannerScale is how large the name of a level is drawn as the level begins.
	bannerScale = 3
)

// Draw draws the level into a canvas of its pixel size through the camera that follows the hero,
// its lights into another, multiplied over the first so the cave is dark where none reaches, the
// status over them, and the canvas onto the screen at the largest whole zoom that fits.
func (p *play) Draw(screen *engine.Screen, alpha float64) {
	g := p.game
	p.seen = draw.Camera{Center: p.status.camera.At(alpha, geom.Point[float64].Lerp), PixelPerfect: true}
	p.lightsCanvas.Aim(screen, g.lights)
	p.drawLights(&p.lightsCanvas, p.seen, alpha)

	p.caveCanvas.Aim(screen, g.canvas)
	p.caveCanvas.Clear(cave)
	p.caveView.LookInto(&p.caveCanvas, p.seen)
	p.drawTiles(&p.caveView, p.seen)
	p.drawBodies(&p.caveView, alpha)
	p.caveCanvas.Draw(g.lights.Sprite(), geom.TranslationMatrix(view.Center().XY()), draw.Style{Order: orderLight, Blend: draw.BlendMultiply})
	p.drawStatus(&p.caveCanvas)

	screen.Clear(black)
	p.screenView.Look(screen, draw.CameraFittingWhole(screen.Size(), view))
	p.screenView.Draw(g.canvas.Sprite(), geom.TranslationMatrix(view.Center().XY()), draw.Style{})
}

// Inspect outlines the box of every body in the canvas of the cave, through the camera the cave was
// drawn through, so each lands on its body, and reports the level, the bodies and the pairs the
// broad phase gave the last tick.
func (p *play) Inspect(screen *engine.Screen, report *debug.Report) {
	p.caveCanvas.Aim(screen, p.game.canvas)
	p.caveView.LookInto(&p.caveCanvas, p.seen)

	p.outlines.Reset()
	for row := range p.bodies.All() {
		p.outlines.Box(row.Get().box())
	}
	p.caveView.Stroke(&p.outlines, draw.Stroke{Width: 1}, geom.IdentityMatrix[float64](), draw.Style{Order: orderText, Tint: blue})

	report.Add("level", p.status.number+1)
	report.Add("bodies", p.bodies.Len())
	report.Add("pairs", len(p.pairs))
}

// drawLights clears the canvas of the lights to the light the whole cave gets, and adds a light at
// the hero, at the flag and at every coin and shot.
func (p *play) drawLights(lights *engine.Canvas, camera draw.Camera, alpha float64) {
	lights.Clear(ambient)
	p.lightsView.LookInto(lights, camera)

	hero, _, _ := p.player.Get(p.status.hero)
	p.drawLight(&p.lightsView, hero.centerAt(alpha), lampScale, warm)
	p.drawLight(&p.lightsView, p.level().flagAt(), flagScale, green)
	for row := range p.turning.All() {
		b, _ := row.Get()
		p.drawLight(&p.lightsView, b.centerAt(alpha), sparkScale, gold)
	}
	for row := range p.flying.All() {
		b, _ := row.Get()
		p.drawLight(&p.lightsView, b.centerAt(alpha), sparkScale, ember)
	}
}

// drawLight adds a light of the tint at the point of the level, scaled up.
func (p *play) drawLight(world *engine.View, at geom.Point[float64], scale float64, tint draw.Color) {
	world.Draw(p.game.glow.Sprite(), geom.TranslationMatrix(at.XY()).Scale(scale, scale), draw.Style{Tint: tint, Filter: draw.FilterLinear, Blend: draw.BlendAdd})
}

// drawTiles draws the tiles of the level the camera sees, ground with grass where air lies above
// it, and the flag.
func (p *play) drawTiles(world *engine.View, camera draw.Camera) {
	sprites := &p.game.sprites
	l := p.level()
	seen := camera.WorldView(view.Size().Int()).Bounds()
	for index := range l.tiles.CoverBoxSeq(seen) {
		cell := l.tiles.Cell(index)
		if !cell.IsContained() {
			continue
		}

		transform := geom.TranslationMatrix(cell.Center().XY())
		switch *cell.Value() {
		case tileGround:
			sprite := sprites.dirt
			if !l.isSolid(index.Add(geom.Vec(0, -1))) {
				sprite = sprites.grass
			}
			world.Draw(sprite, transform, draw.Style{Order: orderTile})
		case tileSpike:
			world.Draw(sprites.spike, transform, draw.Style{Order: orderTile})
		case tileAir:
		}
	}

	world.Draw(sprites.flag, geom.TranslationMatrix(l.flagAt().XY()), draw.Style{Order: orderTile})
}

// drawBodies draws every body where it is between its ticks: the coins in their animations at their
// centers, the slimes in theirs standing and facing their way, the shots as sparks, and the hero
// standing, facing its way and blinking while it cannot be hurt.
func (p *play) drawBodies(world *engine.View, alpha float64) {
	sprites := &p.game.sprites
	for row := range p.turning.All() {
		b, l := row.Get()
		world.Draw(sprites.animations.Sprite(l.player), geom.TranslationMatrix(b.centerAt(alpha).Round().XY()), draw.Style{Order: orderCoin})
	}
	for row := range p.crawling.All() {
		b, l := row.Get()
		world.Draw(sprites.animations.Sprite(l.player), p.standing(b, alpha), draw.Style{Order: orderSlime})
	}
	for row := range p.flying.All() {
		b, _ := row.Get()
		world.Draw(draw.SolidSprite(shotSize.Int()), geom.TranslationMatrix(b.centerAt(alpha).XY()), draw.Style{Order: orderShot, Tint: ember})
	}

	b, l, h := p.player.Get(p.status.hero)
	if int(math.Round(h.safe.Remaining(1)*safeTicks))/blinkTicks%2 == 1 {
		return
	}
	world.Draw(sprites.animations.Sprite(l.player), p.standing(b, alpha), draw.Style{Order: orderHero})
}

// standing returns the transform of a sprite standing where the body is drawn at the alpha, on a
// whole pixel, turned the way the body faces.
func (p *play) standing(b *body, alpha float64) geom.Matrix[float64] {
	return geom.TranslationMatrix(b.footAt(alpha).Round().XY()).Scale(b.facing, 1)
}

// drawStatus draws the level, the coins and the lives along the top of the canvas, unlit, and the
// name of the level across its middle as the level begins.
func (p *play) drawStatus(canvas *engine.Canvas) {
	font := p.game.font
	number := strconv.Itoa(p.status.number + 1)
	status := "LEVEL " + number + "   COINS " + strconv.Itoa(p.status.coins) + "   LIVES " + strconv.Itoa(p.status.lives)
	font.Draw(canvas, status, geom.TopLeft, geom.TranslationMatrix[float64](margin, margin), draw.Style{Order: orderText, Tint: white})

	if !p.status.banner.IsRunning() {
		return
	}
	middle := geom.TranslationMatrix(view.Center().XY()).Scale(bannerScale, bannerScale)
	font.Draw(canvas, "CAVE "+number, geom.DirectionNone, middle, draw.Style{Order: orderText, Tint: warm})
}
