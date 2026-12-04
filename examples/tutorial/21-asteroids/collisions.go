package main

// kind is what a body of the broad phase is, in the order a pair is read in.
type kind uint8

const (
	kindShip kind = iota
	kindRock
	kindShot
	kindCrystal
)

// body is a key of the broad phase: the kind of a body and its index among those of its kind.
type body struct {
	kind  kind
	index int
}

// collide finds what touches in this tick: a broad phase over the wrapped world gives the pairs
// whose boxes touch across its edges, filled anew every tick so their order follows the bodies
// alone, and the circles of each pair that meet decide it, in the order the pairs come in. Rocks
// bounce off each other, a shot hits a rock, a rock hits the ship and the ship collects a crystal.
//
//engine:simulation
func (p *play) collide() {
	p.hash.Clear()
	if p.ship.isFlying() {
		p.hash.Set(body{kindShip, 0}, p.ship.circle().Bounds())
	}
	for i := range p.rockCount {
		p.hash.Set(body{kindRock, i}, p.rocks[i].circle().Bounds())
	}
	for i := range p.shotCount {
		p.hash.Set(body{kindShot, i}, p.shots[i].circle().Bounds())
	}
	for i := range p.crystalCount {
		p.hash.Set(body{kindCrystal, i}, p.crystals[i].circle().Bounds())
	}

	p.pairs = p.hash.AppendPairs(p.pairs[:0])
	for _, pair := range p.pairs {
		a, b := pair.A, pair.B
		if a.kind > b.kind {
			a, b = b, a
		}

		switch [2]kind{a.kind, b.kind} {
		case [2]kind{kindShip, kindRock}:
			p.crash(b.index)
		case [2]kind{kindShip, kindCrystal}:
			p.collect(b.index)
		case [2]kind{kindRock, kindRock}:
			p.bounce(&p.rocks[a.index], &p.rocks[b.index])
		case [2]kind{kindRock, kindShot}:
			p.shoot(a.index, b.index)
		}
	}
}

// crash takes the ship out of play and a life with it where the rock meets it, unless the ship is
// shielded, and breaks the rock.
//
//engine:simulation
func (p *play) crash(rock int) {
	r := &p.rocks[rock]
	if p.ship.shielded > 0 || !p.ship.isFlying() {
		return
	}
	if _, ok := world.collide(p.ship.circle(), r.circle()); !ok {
		return
	}

	p.ship.hit()
	p.lives--
	p.sound(p.game.sounds.crash, p.ship.position)
	r.spent = true
}

// collect scores the crystal where the ship meets it, and takes it out.
//
//engine:simulation
func (p *play) collect(crystal int) {
	c := &p.crystals[crystal]
	if _, ok := world.collide(p.ship.circle(), c.circle()); !ok || c.isGone() {
		return
	}

	p.score += crystalPoints
	p.collected++
	p.sound(p.game.sounds.crystal, c.position)
	c.ticks = 0
}

// bounce pushes apart two rocks that overlap, the lighter the farther, and bounces them off each
// other along the normal where they are moving closer, as two balls of their weights would.
//
//engine:simulation
func (p *play) bounce(a, b *rock) {
	contact, ok := world.collide(a.circle(), b.circle())
	if !ok {
		return
	}

	massA, massB := a.mass(), b.mass()
	shareA, shareB := massB/(massA+massB), massA/(massA+massB)
	a.position = world.wrap(a.position.Add(contact.Normal.Multiply(contact.Depth * shareA)))
	b.position = world.wrap(b.position.Add(contact.Normal.Multiply(-contact.Depth * shareB)))

	if closing := a.velocity.Subtract(b.velocity).Dot(contact.Normal); closing < 0 {
		a.velocity = a.velocity.Subtract(contact.Normal.Multiply(2 * closing * shareA))
		b.velocity = b.velocity.Add(contact.Normal.Multiply(2 * closing * shareB))
	}
}

// shoot spends the shot on the rock where they meet, the rock hit, unless either is spent already.
//
//engine:simulation
func (p *play) shoot(rock, shot int) {
	r, s := &p.rocks[rock], &p.shots[shot]
	if r.spent || s.spent {
		return
	}
	if _, ok := world.collide(r.circle(), s.circle()); !ok {
		return
	}

	r.spent, s.spent = true, true
}
