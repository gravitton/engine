package main

import (
	"fmt"
	"slices"
	"testing"

	"github.com/gravitton/engine/clock"

	"github.com/gravitton/assert"
	"github.com/gravitton/ecs"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/random"
	geom "github.com/gravitton/geometry"
)

const grown = 4 * clock.TickRate

func TestFireworks(t *testing.T) {
	t.Run("launches the same rockets from one seed, and others from another", func(t *testing.T) {
		assert.Equal(t, launched(t, seed), launched(t, seed))
		assert.NotEqual(t, launched(t, seed+1), launched(t, seed))
	})
	t.Run("launches a volley as it starts and on Space, and a rocket every interval", func(t *testing.T) {
		g, s := started(t)
		assert.Equal(t, s.burning.Len(), volley)

		g.Press(input.KeySpace)
		assert.Equal(t, s.burning.Len(), 2*volley)
		g.Step(interval)
		assert.Equal(t, s.burning.Len(), 2*volley+1)
	})
	t.Run("bursts a rocket into sparks of one hue in the tick its fuse burns out", func(t *testing.T) {
		g, s := started(t)
		rocket := nextBurst(s)
		g.Step(ticksOf(s, rocket) - 1)
		before, at := s.glowing.Len(), s.world.Get[body](rocket).at

		g.Step(1)
		assert.False(t, s.world.Contains(rocket))
		assert.Equal(t, s.glowing.Len(), before+sparks)
		assert.Length(t, huesNear(s, at), 1)
	})
	t.Run("pulls the sparks down and slows them, and leaves the rockets climbing", func(t *testing.T) {
		g, s := started(t)
		g.Step(maxFuse)
		rocket, sp := firstRocket(s), lastingSpark(s)
		climbing, flying := s.world.Get[motion](rocket).velocity, s.world.Get[motion](sp).velocity

		g.Step(1)
		assert.Equal(t, s.world.Get[motion](rocket).velocity, climbing)
		assert.Equal(t, s.world.Get[motion](sp).velocity, flying.Add(geom.Vec(0, gravity)).Multiply(drag))
	})
	t.Run("ends every spark once it burned out", func(t *testing.T) {
		g, s := started(t)
		g.Step(maxFuse)
		ending := endingSpark(s)

		g.Step(1)
		assert.False(t, s.world.Contains(ending))
	})
	t.Run("counts the rockets and the sparks", func(t *testing.T) {
		g, s := started(t)

		g.Step(maxFuse)
		expected := fmt.Sprintf("%d rockets   %d sparks", s.burning.Len(), s.glowing.Len())
		assert.Equal(t, texts(g, s), []string{expected, help})
		assert.Greater(t, s.glowing.Len(), 0)
	})
	t.Run("draws the rockets in one fill and the sparks in one of each hue they burn in", func(t *testing.T) {
		g, s := started(t)

		g.Step(maxFuse)
		assert.Length(t, g.CommandsOfOrder(orderRocket), 1)
		assert.Length(t, g.CommandsOfOrder(orderSpark), len(huesOf(s)))
	})
	t.Run("ends a replay holding every value it recorded", func(t *testing.T) {
		enginetest.CheckReplay(t, config, setup, func(g *enginetest.Game) {
			g.Step(maxFuse)
			g.Press(input.KeySpace)
			g.Step(maxFuse)
		})
	})
	t.Run("holds every value its snapshot does not pass back as it was", func(t *testing.T) {
		enginetest.CheckRewind(t, config, setup, func(g *enginetest.Game) {
			g.Step(maxFuse)
			g.Press(input.KeySpace)
			g.Step(maxFuse)
		})
	})
	t.Run("allocates nothing to run the systems once grown", func(t *testing.T) {
		g, s := started(t)
		g.Step(grown)
		var rand random.Rand
		rand.Seed(seed)

		assert.Allocates(t, func() {
			s.fall()
			s.move()
			s.burn(&rand)
			s.fade()
		}, 0)
	})
}

// started returns the game of the setup, its first frame run, and the scene it started with.
func started(t *testing.T) (*enginetest.Game, *scene) {
	return startedWith(t, config)
}

// launched returns where the rockets of a game of the seed are after its first tick.
func launched(t *testing.T, seed uint64) []geom.Point[float64] {
	seeded := config
	seeded.Seed = seed
	_, s := startedWith(t, seeded)

	var points []geom.Point[float64]
	for row := range s.burning.All() {
		b, _ := row.Get()
		points = append(points, b.at)
	}

	return points
}

// startedWith returns the game of the setup under the config, its first frame run, and the scene it
// started with.
func startedWith(t *testing.T, config engine.Config) (*enginetest.Game, *scene) {
	var started *scene
	g := enginetest.Start(t, config, func(services engine.Services) (engine.Scene, error) {
		s, err := setup(services)
		started = s.(*scene)

		return s, err
	})
	g.Step(1)

	return g, started
}

// nextBurst returns the rocket whose fuse burns out first.
func nextBurst(s *scene) ecs.Entity {
	var next ecs.Entity
	least := maxFuse + 1
	for row := range s.burning.All() {
		if _, f := row.Get(); f.ticks < least {
			next, least = row.Entity(), f.ticks
		}
	}

	return next
}

// ticksOf returns the ticks left on the fuse of the rocket.
func ticksOf(s *scene, rocket ecs.Entity) int {
	return s.world.Get[fuse](rocket).ticks
}

// huesNear returns the hues of the sparks burst in the last tick near the point: those that burned
// a tick, made as the range of the rockets ended and burned before the tick ended, and no farther
// from it than a rocket climbs and a spark flies in a tick.
func huesNear(s *scene, at geom.Point[float64]) []uint8 {
	var near []uint8
	for row := range s.glowing.All() {
		b, sp := row.Get()
		if sp.ticks == life-1 && b.at.DistanceTo(at) <= maxSpeed+climb && !slices.Contains(near, sp.hue) {
			near = append(near, sp.hue)
		}
	}

	return near
}

// firstRocket returns the first rocket the scene ranges.
func firstRocket(s *scene) ecs.Entity {
	for row := range s.burning.All() {
		return row.Entity()
	}

	return ecs.Entity{}
}

// lastingSpark returns a spark that burns on after the next tick.
func lastingSpark(s *scene) ecs.Entity {
	for row := range s.glowing.All() {
		if _, sp := row.Get(); sp.ticks > 1 {
			return row.Entity()
		}
	}

	return ecs.Entity{}
}

// huesOf returns the hues the sparks burn in.
func huesOf(s *scene) []uint8 {
	var hues []uint8
	for row := range s.glowing.All() {
		if _, sp := row.Get(); !slices.Contains(hues, sp.hue) {
			hues = append(hues, sp.hue)
		}
	}

	return hues
}

// endingSpark returns a spark that burns out in the next tick.
func endingSpark(s *scene) ecs.Entity {
	for row := range s.glowing.All() {
		if _, sp := row.Get(); sp.ticks == 1 {
			return row.Entity()
		}
	}

	return ecs.Entity{}
}

// texts returns the texts the last frame drew in the font of the scene.
func texts(g *enginetest.Game, s *scene) []string {
	return slices.Collect(s.font.Texts(g.Annotations(), g.Commands()))
}
