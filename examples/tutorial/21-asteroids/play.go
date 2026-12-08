//engine:simulation

package main

import (
	"fmt"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/random"
	"github.com/gravitton/engine/scene"
	"github.com/gravitton/engine/snapshot"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/spatial"
)

const (
	lives        = 3
	firstRocks   = 4
	mostRocks    = 128
	mostShots    = 16
	mostCrystals = 32
	calmTicks    = 120
	clearance    = 480
	cellSize     = 64
	blinkTicks   = 8
	hearing      = 1200
	panReach     = 600
	farFading    = 18
	help         = "ARROWS OR W, A AND D FLY - SPACE FIRES - WHEEL ZOOMS - C TURNS THE VIEW - TAB SHOWS THE MAP"
)

const (
	_ input.Action = iota
	turnLeft
	turnRight
	thrustForward
	fire
	showMap
	turnView
	leave
)

// play is the game: the ship, the rocks, its shots and the crystals the rocks left, the score,
// the lives left, the wave and the voice of the thrust's rumble, which it snapshots; the broad
// phase it fills every tick, the camera following the ship and whether it turns with it; the stars
// behind; and the paths and copies its frames reuse.
type play struct {
	game      *game
	bindings  input.Bindings
	ship      ship
	rocks     []rock
	shots     []shot
	crystals  []crystal
	score     int
	lives     int
	wave      int
	collected int
	calm      int
	ticks     int
	rumble    audio.Voice

	hash    *spatial.WrappedHash[body, float64]
	pairs   []spatial.Pair[body]
	camera  engine.Interpolated[draw.Camera]
	turning bool
	stars   starfield
	path    draw.Path
	flames  draw.Path
	copies  []geom.Point[float64]
}

func newPlay(g *game) *play {
	p := &play{
		game:     g,
		rocks:    make([]rock, 0, mostRocks),
		shots:    make([]shot, 0, mostShots),
		crystals: make([]crystal, 0, mostCrystals),
		lives:    lives,
		wave:     1,
		hash:     spatial.NewWrappedHash[body](float64(cellSize), world.bounds),
	}
	p.ship = newShip(world.bounds.Center())
	p.camera.Reset(draw.Camera{Center: p.ship.position, Zoom: 1})
	p.stars = newStarfield()

	p.bindings.BindKeys(turnLeft, input.KeyArrowLeft, input.KeyA)
	p.bindings.BindKeys(turnRight, input.KeyArrowRight, input.KeyD)
	p.bindings.BindKeys(thrustForward, input.KeyArrowUp, input.KeyW)
	p.bindings.BindKeys(fire, input.KeySpace)
	p.bindings.BindMouseButtons(fire, input.MouseButtonLeft)
	p.bindings.BindKeys(showMap, input.KeyTab)
	p.bindings.BindKeys(turnView, input.KeyC)
	p.bindings.BindKeys(leave, input.KeyEscape)

	return p
}

func (p *play) Bindings() *input.Bindings {
	return &p.bindings
}

func (p *play) Snapshot(stream *snapshot.Stream) {
	stream.Value(&p.ship)
	stream.Slice(&p.rocks)
	stream.Slice(&p.shots)
	stream.Slice(&p.crystals)
	stream.Value(&p.score)
	stream.Value(&p.lives)
	stream.Value(&p.wave)
	stream.Value(&p.collected)
	stream.Value(&p.calm)
	stream.Value(&p.ticks)
	stream.Value(&p.rumble)
}

func (p *play) Enter(context *engine.Context) error {
	p.spawnWave(context.Random)
	p.sound(p.game.sounds.wave, p.ship.position)

	return nil
}

// Exit stops the rumble of the thrust, which goes on through the fade out of the play.
func (p *play) Exit(*engine.Context) {
	p.game.audio.Stop(p.rumble)
}

func (p *play) Tick(context *engine.Context) {
	actions := context.Actions
	p.ticks++
	if actions.Pressed.Contains(leave) {
		p.end(context, "GAME LEFT")
	}
	if actions.Pressed.Contains(showMap) {
		context.Scenes.Push(newMinimap(p), engine.KeepBelowDrawn|engine.KeepBelowTicking)
	}

	p.steer(actions)
	p.advance(actions.Held.Contains(thrustForward))
	p.thrum()
	p.collide()
	p.clear(context.Random)
	p.progress(context)
	p.settle()
	p.follow(context)
}

// steer turns the ship on the actions held and fires a shot from its nose while fire is held, as
// often as the ship has cooled down.
func (p *play) steer(actions input.Actions) {
	s := &p.ship
	if !s.isFlying() {
		return
	}

	if sign := actions.Held.Sign(turnLeft, turnRight); sign != 0 {
		s.turn(sign)
	}
	if actions.Held.Contains(fire) && s.cooldown == 0 && len(p.shots) < mostShots {
		p.shots = append(p.shots, newShot(s.nose(), s.velocity.Add(s.heading.Multiply(shotSpeed))))
		s.cooldown = fireTicks
		p.sound(p.game.sounds.shot, s.position)
	}
}

// advance moves every body by its velocity, the ship thrusting where the player does.
func (p *play) advance(thrusting bool) {
	p.ship.advance(thrusting)
	for i := range p.rocks {
		p.rocks[i].advance()
	}
	for i := range p.shots {
		p.shots[i].advance()
	}
	for i := range p.crystals {
		p.crystals[i].advance()
	}
}

// clear takes out what the tick spent, from the last body back so that the one moved into the
// place of another was looked at already: the rocks hit, each scoring and splitting into two
// smaller ones and leaving a crystal by chance, the shots gone and the crystals collected or run
// out.
func (p *play) clear(rand *random.Rand) {
	for i := len(p.rocks) - 1; i >= 0; i-- {
		if r := p.rocks[i]; r.isGone() {
			p.score += tiers[r.tier].points
			p.rocks = without(p.rocks, i)
			p.shatter(rand, &r)
			p.sound(p.game.sounds.rocks[r.tier], r.position)
		}
	}
	for i := len(p.shots) - 1; i >= 0; i-- {
		if p.shots[i].isGone() {
			p.shots = without(p.shots, i)
		}
	}
	for i := len(p.crystals) - 1; i >= 0; i-- {
		if p.crystals[i].isGone() {
			p.crystals = without(p.crystals, i)
		}
	}
}

// shatter adds the rocks the rock splits into and, by chance, a crystal where it was, while there
// is room for them.
func (p *play) shatter(rand *random.Rand, r *rock) {
	if children, ok := r.split(rand); ok {
		for _, child := range children {
			if len(p.rocks) < mostRocks {
				p.rocks = append(p.rocks, child)
			}
		}
	}
	if rand.IntN(crystalChance) == 0 && len(p.crystals) < mostCrystals {
		p.crystals = append(p.crystals, newCrystal(r.position, r.velocity))
	}
}

// progress brings the ship back after a hit, ending the game where no life is left, and starts the
// next wave a calm after the last rock is shot, a rock more than the wave before.
func (p *play) progress(context *engine.Context) {
	if p.ship.recover() && p.lives == 0 {
		if best := p.game.record(p.score); best != nil {
			context.Saves.Write(p.game.bestFile, best)
		}
		p.end(context, fmt.Sprintf("SCORE %d - WAVE %d", p.score, p.wave))
	}

	if len(p.rocks) > 0 {
		return
	}
	if p.calm == 0 {
		p.calm = calmTicks
		p.sound(p.game.sounds.wave, p.ship.position)
		p.wave++

		return
	}

	p.calm--
	if p.calm == 0 {
		p.spawnWave(context.Random)
	}
}

// spawnWave scatters the large rocks of the wave over the world, each beyond the clearance from
// the ship.
func (p *play) spawnWave(rand *random.Rand) {
	for range firstRocks + p.wave - 1 {
		p.rocks = append(p.rocks, newRock(rand, tierLarge, p.clearPoint(rand), geom.Vector[float64]{}))
	}
}

// clearPoint returns a random point of the world beyond the clearance from the ship, across the
// edges too.
func (p *play) clearPoint(rand *random.Rand) geom.Point[float64] {
	for {
		at := geom.Pt(rand.Range(0, world.bounds.Width()), rand.Range(0, world.bounds.Height()))
		if world.nearest(at, p.ship.position).Subtract(p.ship.position).LengthSquared() > clearance*clearance {
			return at
		}
	}
}

// end fades the game into the title, which shows the result.
func (p *play) end(context *engine.Context, result string) {
	context.Scenes.Push(&scene.Fade{Next: &title{game: p.game, result: result}, Ticks: fadeTicks, Color: black}, engine.KeepBelowDrawn)
}

// settle shows every body where the tick left it.
func (p *play) settle() {
	p.ship.settle()
	for i := range p.rocks {
		p.rocks[i].settle()
	}
	for i := range p.shots {
		p.shots[i].settle()
	}
	for i := range p.crystals {
		p.crystals[i].settle()
	}
}

// without returns the list without the element at the index, the last element moved into its
// place.
func without[E any](list []E, index int) []E {
	last := len(list) - 1
	list[index] = list[last]

	return list[:last]
}
