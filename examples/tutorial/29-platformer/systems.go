//engine:simulation

package main

import (
	"strconv"

	"github.com/gravitton/ecs"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/clock"
	geom "github.com/gravitton/geometry"
)

const (
	runSpeed    = 1.5
	jumpSpeed   = 4.75
	jumpCut     = 1.5
	jumpBuffer  = 6
	coyoteTicks = 6
	gravity     = 0.25
	terminal    = 6
	slimeSpeed  = 0.5
	shotSpeed   = 4
	shotTicks   = 40
	fireTicks   = 14
	safeTicks   = 90
)

// control runs the hero the way held, jumps it where it stands, or stood a moment ago, by a press
// buffered a moment, higher the longer the jump is held, and fires a shot the way it faces as often
// as it cools down.
func (p *play) control(context *engine.Context) {
	b, _, h := p.player.Get(p.status.hero)
	actions := context.Actions

	step := actions.Held.Sign(moveLeft, moveRight)
	b.velocity.X = step * runSpeed
	if step != 0 {
		b.facing = step
	}

	h.coyote.Tick()
	if b.grounded {
		h.coyote.Start(coyoteTicks)
	}
	if h.coyote.IsRunning() && actions.PressedWithin(jump, jumpBuffer) {
		b.velocity.Y, h.coyote = -jumpSpeed, clock.Timer{}
		p.game.sound(p.game.sounds.jump)
	}
	if b.velocity.Y < -jumpCut && !actions.Held.Contains(jump) {
		b.velocity.Y = -jumpCut
	}

	h.safe.Tick()
	h.cooldown.Tick()
	if !h.cooldown.IsRunning() && actions.Held.Contains(fire) {
		h.cooldown.Start(fireTicks)
		muzzle := b.box().Center().Add(geom.Vec(b.facing*b.size.Width/2, 0))
		flying := bodyOn(muzzle.Add(geom.Vec(0, shotSize.Height/2)), shotSize)
		flying.velocity, flying.facing = geom.Vec(b.facing*shotSpeed, 0), b.facing
		fired := shot{}
		fired.life.Start(shotTicks)
		p.shots.New(flying, fired)
		p.game.sound(p.game.sounds.shot)
	}
}

// patrol walks every slime the way it faces, turned round where it was blocked and where the
// ground ends ahead of it.
func (p *play) patrol() {
	l := p.level()
	for row := range p.crawling.All() {
		b, _ := row.Get()
		ahead := geom.Pt(b.at.X-1, b.at.Y+b.size.Height+1)
		if b.facing > 0 {
			ahead.X = b.at.X + b.size.Width + 1
		}
		if b.blocked || b.grounded && !l.isSolidAt(ahead) {
			b.facing = -b.facing
		}
		b.velocity.X = b.facing * slimeSpeed
	}
}

// fall pulls every heavy body down, no faster than it falls at most, and moves it through the
// level.
func (p *play) fall() {
	l := p.level()
	for row := range p.falling.All() {
		b := row.Get()
		b.velocity.Y = min(b.velocity.Y+gravity, terminal)
		l.move(b)
	}
}

// fly moves every shot, and ends one that fades or flies into the ground.
func (p *play) fly() {
	l := p.level()
	for row := range p.flying.All() {
		b, s := row.Get()
		b.moveTo(b.at.Add(b.velocity))
		if s.life.Tick() || l.isSolidAt(b.box().Center()) {
			p.world.Delete(row.Entity())
		}
	}
}

// collide lets the bodies whose boxes meet act on each other: the pairs that may meet from a
// spatial hash of their boxes, filled anew, and each tested both ways round.
func (p *play) collide() {
	p.hash.Clear()
	for row := range p.bodies.All() {
		p.hash.Set(row.Entity(), row.Get().box())
	}

	p.pairs = p.hash.AppendPairs(p.pairs[:0])
	for _, pair := range p.pairs {
		p.meet(pair.A, pair.B)
		p.meet(pair.B, pair.A)
	}
}

// meet acts on two bodies where both still live and their boxes meet: the hero collects a coin and
// is hurt by a slime, and a shot ends with the slime it hits.
func (p *play) meet(a, b ecs.Entity) {
	if !p.world.Contains(a) || !p.world.Contains(b) {
		return
	}
	if !p.world.Get[body](a).box().IntersectsBox(p.world.Get[body](b).box()) {
		return
	}

	switch {
	case a == p.status.hero && p.world.Has[coin](b):
		p.world.Delete(b)
		p.status.coins++
		p.game.sound(p.game.sounds.coin)
	case a == p.status.hero && p.world.Has[slime](b):
		p.hurt()
	case p.world.Has[shot](a) && p.world.Has[slime](b):
		p.world.Delete(a)
		p.world.Delete(b)
		p.game.sound(p.game.sounds.hurt)
	}
}

// endanger hurts the hero on spikes, and the hero fallen out of the level whether it can be hurt
// or not.
func (p *play) endanger() {
	b, _, h := p.player.Get(p.status.hero)
	l := p.level()
	if b.at.Y > l.bounds().Max.Y {
		h.safe = clock.Timer{}
		p.hurt()
		return
	}
	if l.spikes(b.box()) {
		p.hurt()
	}
}

// hurt takes a life of the hero and stands it at the start of the level, safe for a while, unless
// it is safe already.
func (p *play) hurt() {
	b, _, h := p.player.Get(p.status.hero)
	if h.safe.IsRunning() {
		return
	}

	p.status.lives--
	h.safe.Start(safeTicks)
	b.place(p.level().start)
	p.game.sound(p.game.sounds.hurt)
}

// animate plays the animation of every body a tick on: the hero jumping in the air, running where
// it moves and standing otherwise, a slime crawling and a coin turning.
func (p *play) animate() {
	sprites := &p.game.sprites
	for row := range p.crawling.All() {
		_, l := row.Get()
		l.player = l.player.Play(sprites.slime).Tick()
	}
	for row := range p.turning.All() {
		_, l := row.Get()
		l.player = l.player.Play(sprites.coin).Tick()
	}

	b, l, _ := p.player.Get(p.status.hero)
	played := sprites.idle
	switch {
	case !b.grounded:
		played = sprites.jump
	case b.velocity.X != 0:
		played = sprites.run
	}
	l.player = l.player.Play(played).Tick()
}

// beginLevel begins the level of the number the arguments give.
func (p *play) beginLevel(_ *engine.Context, arguments []string) string {
	if len(arguments) != 1 {
		return "level takes a number from 1 to " + strconv.Itoa(levelCount)
	}
	number, err := strconv.Atoi(arguments[0])
	if err != nil || number < 1 || number > levelCount {
		return "level takes a number from 1 to " + strconv.Itoa(levelCount)
	}

	p.begin(number - 1)

	return "level " + strconv.Itoa(number)
}

// setLives sets the lives of the hero to the number the arguments give.
func (p *play) setLives(_ *engine.Context, arguments []string) string {
	if len(arguments) != 1 {
		return "lives takes a number of lives"
	}
	number, err := strconv.Atoi(arguments[0])
	if err != nil || number < 1 {
		return "lives takes a number of lives"
	}

	p.status.lives = number

	return "lives " + strconv.Itoa(number)
}
