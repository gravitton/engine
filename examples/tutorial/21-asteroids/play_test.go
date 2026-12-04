package main

import (
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestPlay(t *testing.T) {
	t.Run("scatters the rocks of the first wave beyond the clearance from the ship", func(t *testing.T) {
		_, p := playing(t)

		assert.Equal(t, p.rockCount, firstRocks)
		for _, r := range p.rocks[:p.rockCount] {
			assert.Greater(t, distance(r.position, p.ship.position), float64(clearance))
		}
	})
	t.Run("turns the ship by the arrows a step a tick, its heading kept a unit vector", func(t *testing.T) {
		g, p := playing(t)

		g.Hold(input.KeyArrowRight, 30)
		assert.EqualDelta(t, geom.NormalizeAngle(p.ship.heading.Angle()), geom.NormalizeAngle(3*math.Pi/2+30*math.Atan2(turnSine, turnCosine)), 1e-9)
		assert.EqualDelta(t, p.ship.heading.Length(), 1, 1e-12)
		g.Hold(input.KeyA, 30)
		assert.EqualDelta(t, geom.NormalizeAngle(p.ship.heading.Angle()), 3*math.Pi/2, 1e-9)
	})
	t.Run("thrusts the ship along its heading, up to its top speed", func(t *testing.T) {
		g, p := playing(t)
		clearRocks(p)

		g.Input.Keys = input.SetOf(input.KeyArrowUp)
		g.Step(400)
		assert.EqualDelta(t, p.ship.velocity.Length(), topSpeed, 1e-9)
		assert.EqualDelta(t, p.ship.velocity.Angle(), p.ship.heading.Angle(), 1e-9)
	})
	t.Run("carries the ship and the camera following it across an edge of the world", func(t *testing.T) {
		g, p := playing(t)
		clearRocks(p)
		place(p, geom.Pt(2390.0, 800.0), geom.Vec(topSpeed, 0.0))

		g.Step(5)
		assert.Less(t, p.ship.position.X, 40.0)
		assert.Greater(t, p.camera.Current().Center.X, world.bounds.Max.X)
	})
	t.Run("draws a rock across an edge where the view shows it", func(t *testing.T) {
		g, p := playing(t)
		clearRocks(p)
		place(p, geom.Pt(2390.0, 800.0), geom.Vector[float64]{})
		addRock(p, tierMedium, geom.Pt(40.0, 800.0))

		g.Step(1)
		assert.NotEmpty(t, g.CommandsOfOrder(orderRock))
	})
	t.Run("fires a shot from the nose as often as the ship cools down", func(t *testing.T) {
		g, p := playing(t)
		clearRocks(p)

		g.Hold(input.KeySpace, 2*fireTicks+1)
		assert.Equal(t, p.shotCount, 3)
		g.Step(shotTicks)
		assert.Equal(t, p.shotCount, 0)
	})
	t.Run("shoots a rock apart into two of the next tier, scoring it", func(t *testing.T) {
		g, p := playing(t)
		clearRocks(p)
		addRock(p, tierLarge, p.ship.position.Add(geom.Vec(0.0, -200)))

		g.Press(input.KeySpace)
		g.Step(20)
		assert.Equal(t, p.score, tiers[tierLarge].points)
		assert.Equal(t, p.rockCount, 2)
		for _, r := range p.rocks[:p.rockCount] {
			assert.Equal(t, r.tier, tierMedium)
		}
	})
	t.Run("shoots a rock across an edge of the world, the smallest into nothing", func(t *testing.T) {
		g, p := playing(t)
		clearRocks(p)
		addRock(p, tierSmall, geom.Pt(8.0, 300.0))
		p.shots[0] = newShot(geom.Pt(2390.0, 300.0), geom.Vec(float64(shotSpeed), 0))
		p.shotCount = 1

		g.Step(3)
		assert.Equal(t, p.rockCount, 0)
		assert.Equal(t, p.score, tiers[tierSmall].points)
	})
	t.Run("bounces two rocks off each other as their weights would, the lighter thrown back", func(t *testing.T) {
		g, p := playing(t)
		clearRocks(p)
		addRock(p, tierLarge, geom.Pt(400.0, 300.0))
		addRock(p, tierMedium, geom.Pt(500.0, 300.0))
		p.rocks[0].velocity, p.rocks[1].velocity = geom.Vec(1.0, 0.0), geom.Vec(-1.0, 0.0)

		g.Step(15)
		assert.Less(t, p.rocks[0].velocity.X, 1.0)
		assert.Greater(t, p.rocks[1].velocity.X, p.rocks[0].velocity.X)
	})
	t.Run("loses a life to a rock, and brings the ship back shielded", func(t *testing.T) {
		g, p := playing(t)
		clearRocks(p)
		p.ship.shielded = 0
		addRock(p, tierLarge, p.ship.position)

		g.Step(1)
		assert.Equal(t, p.lives, lives-1)
		assert.False(t, p.ship.isFlying())
		assert.Equal(t, p.rockCount, 2)
		g.Step(downTicks)
		assert.True(t, p.ship.isFlying())
		assert.Greater(t, p.ship.shielded, 0)
	})
	t.Run("keeps a shielded ship from a rock", func(t *testing.T) {
		g, p := playing(t)
		clearRocks(p)
		addRock(p, tierSmall, p.ship.position)

		g.Step(1)
		assert.Equal(t, p.lives, lives)
		assert.True(t, p.ship.isFlying())
	})
	t.Run("fades into the title once no life is left, showing the score, kept as the best", func(t *testing.T) {
		g, p := playing(t)
		clearRocks(p)
		p.ship.shielded, p.lives = 0, 1
		addRock(p, tierSmall, p.ship.position)
		addRock(p, tierSmall, geom.Pt(100.0, 100.0))

		g.Step(downTicks + 2*fadeTicks + 1)
		assert.Equal(t, texts(g, p.game.font), []string{"ASTEROIDS", "PRESS SPACE OR CLICK", "SCORE 100 - WAVE 1", "BEST 100"})
		assert.Equal(t, p.game.best, 100)
	})
	t.Run("leaves for the title on Escape, keeping no best of a game left", func(t *testing.T) {
		g, p := playing(t)
		p.score = 50

		g.Press(input.KeyEscape)
		g.Step(2 * fadeTicks)
		assert.Contains(t, texts(g, p.game.font), "GAME LEFT")
		assert.Equal(t, p.game.best, 0)
	})
	t.Run("collects a crystal the ship meets, scoring it", func(t *testing.T) {
		g, p := playing(t)
		clearRocks(p)
		p.crystals[0] = newCrystal(p.ship.position, geom.Vector[float64]{})
		p.crystalCount = 1

		g.Step(1)
		assert.Equal(t, p.score, crystalPoints)
		assert.Equal(t, p.collected, 1)
		assert.Equal(t, p.crystalCount, 0)
	})
	t.Run("lets a crystal no ship collects run out, blinking at the end", func(t *testing.T) {
		g, p := playing(t)
		clearRocks(p)
		p.crystals[0] = newCrystal(geom.Pt(100.0, 100.0), geom.Vector[float64]{})
		p.crystalCount = 1

		g.Step(crystalTicks - 5)
		assert.Empty(t, g.CommandsOfOrder(orderCrystal))
		g.Step(5)
		assert.Equal(t, p.crystalCount, 0)
	})
	t.Run("starts the next wave a calm after the last rock, a rock more", func(t *testing.T) {
		g, p := playing(t)
		clearRocks(p)

		g.Step(1)
		assert.Equal(t, p.wave, 2)
		assert.Contains(t, texts(g, p.game.font), "WAVE 2")
		g.Step(calmTicks)
		assert.Equal(t, p.rockCount, firstRocks+1)
	})
	t.Run("shows the map while Tab is held, the play going on beneath it", func(t *testing.T) {
		g, p := playing(t)

		g.Input.Keys = input.SetOf(input.KeyTab, input.KeyArrowUp)
		g.Step(5)
		assert.NotEmpty(t, g.CommandsOfOrder(orderMapBody))
		assert.Greater(t, p.ship.velocity.LengthSquared(), 0.0)
		g.Input.Keys = input.Set[input.Key]{}
		g.Step(1)
		assert.Empty(t, g.CommandsOfOrder(orderMapBody))
	})
	t.Run("sounds a shot fired", func(t *testing.T) {
		g, p := playing(t)

		g.Input.Keys = input.SetOf(input.KeySpace)
		g.Step(1)
		assert.Contains(t, clips(g), p.game.sounds.shot.clip)
	})
	t.Run("sounds a rock shot apart by its tier, from its side of the screen", func(t *testing.T) {
		g, p := playing(t)
		clearRocks(p)
		addRock(p, tierSmall, p.ship.position.Add(geom.Vec(300.0, 0)))
		p.shots[0] = newShot(p.ship.position.Add(geom.Vec(250.0, 0)), geom.Vec(float64(shotSpeed), 0))
		p.shotCount = 1

		g.Step(3)
		played := playOf(t, g, p.game.sounds.rocks[tierSmall].clip)
		assert.Equal(t, played.Playback.Pan, 0.5)
		assert.Less(t, played.Playback.Volume, p.game.sounds.rocks[tierSmall].volume)
	})
	t.Run("hears nothing out of hearing", func(t *testing.T) {
		g, p := playing(t)
		clearRocks(p)
		at := p.ship.position.Add(geom.Vec(hearing+100, 0.0))
		addRock(p, tierSmall, at)
		p.shots[0] = newShot(at.Add(geom.Vec(-30.0, 0)), geom.Vec(float64(shotSpeed), 0))
		p.shotCount = 1

		g.Step(3)
		assert.Equal(t, p.rockCount, 0)
		assert.NotContains(t, clips(g), p.game.sounds.rocks[tierSmall].clip)
	})
	t.Run("sounds the ship hit, a crystal collected and a wave coming", func(t *testing.T) {
		g, p := playing(t)
		clearRocks(p)
		p.ship.shielded = 0
		addRock(p, tierSmall, p.ship.position)
		p.crystals[0] = newCrystal(p.ship.position, geom.Vector[float64]{})
		p.crystalCount = 1

		g.Step(1)
		assert.Contains(t, clips(g), p.game.sounds.crash.clip)
		assert.Contains(t, clips(g), p.game.sounds.crystal.clip)
		assert.Contains(t, clips(g), p.game.sounds.wave.clip)
	})
	t.Run("rumbles while the ship thrusts, looping, and dies away as it stops", func(t *testing.T) {
		g, p := playing(t)

		g.Input.Keys = input.SetOf(input.KeyArrowUp)
		g.Step(1)
		assert.True(t, playOf(t, g, p.game.sounds.thrust.clip).Playback.Loop)
		assert.NotEqual(t, p.rumble, 0)
		g.Step(10)
		assert.NotContains(t, clips(g), p.game.sounds.thrust.clip)
		g.Input.Keys = input.Set[input.Key]{}
		g.Step(1)
		assert.Equal(t, p.rumble, 0)
		assert.Contains(t, clips(g), p.game.sounds.thrustEnd.clip)
	})
	t.Run("zooms the camera by the wheel, never out past the world", func(t *testing.T) {
		g, p := playing(t)

		g.Scroll(-40, g.Input.Cursor)
		assert.EqualDelta(t, p.camera.Current().Zoom, p.leastZoom(config.WindowSize()), 1e-9)
		g.Scroll(40, g.Input.Cursor)
		assert.EqualDelta(t, p.camera.Current().Zoom, mostZoom, 1e-9)
	})
	t.Run("turns the camera with the ship on C, the ship pointing up, and back", func(t *testing.T) {
		g, p := playing(t)

		g.Press(input.KeyC)
		g.Hold(input.KeyArrowRight, 20)
		g.Step(240)
		assert.EqualDelta(t, p.camera.Current().Angle, geom.NormalizeAngle(p.ship.heading.Angle()+math.Pi/2), 1e-6)
		g.Press(input.KeyC)
		g.Step(240)
		assert.EqualDelta(t, p.camera.Current().Angle, 0, 1e-6)
	})
}

// playOf returns the play of the clip in the last frame, failing the test where there is none.
func playOf(t *testing.T, g *enginetest.Game, clip audio.Clip) audio.Play {
	t.Helper()
	for _, play := range g.Plays() {
		if play.Clip == clip {
			return play
		}
	}
	t.Fatalf("the clip %d did not play: ", clip)

	return audio.Play{}
}

// clips returns the clips the last frame played.
func clips(g *enginetest.Game) []audio.Clip {
	plays := g.Plays()
	clips := make([]audio.Clip, len(plays))
	for i, play := range plays {
		clips[i] = play.Clip
	}

	return clips
}

// distance returns how far apart the points are across the edges of the world.
func distance(a, b geom.Point[float64]) float64 {
	return world.nearest(a, b).Subtract(b).Length()
}

// clearRocks takes every rock out of the play.
func clearRocks(p *play) {
	p.rockCount = 0
}

// place puts the ship and the camera at the point, moving at the velocity.
func place(p *play, position geom.Point[float64], velocity geom.Vector[float64]) {
	p.ship.motion = newMotion(position, velocity)
	p.camera.Reset(draw.Camera{Center: position, Zoom: 1})
}

// addRock adds a rock of the tier at the point, still and unturning.
func addRock(p *play, t tier, position geom.Point[float64]) {
	p.rocks[p.rockCount] = rock{motion: newMotion(position, geom.Vector[float64]{}), tier: t}
	p.rockCount++
}
