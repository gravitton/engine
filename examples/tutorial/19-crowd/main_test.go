package main

import (
	"fmt"
	"slices"
	"testing"

	"github.com/gravitton/engine/clock"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const (
	settled = 0.5
	grown   = clock.TickRate
)

func TestCrowd(t *testing.T) {
	t.Run("scatters the same crowd from one seed, and another from another", func(t *testing.T) {
		assert.Equal(t, scattered(t, seed), scattered(t, seed))
		assert.NotEqual(t, scattered(t, seed+1), scattered(t, seed))
	})
	t.Run("keeps every circle within the field", func(t *testing.T) {
		g, s := started(t)
		g.Press(input.KeySpace)

		for range 10 {
			g.Step(30)
			for _, c := range s.circles {
				assert.True(t, field.ContainsBox(c.circle().Bounds()))
			}
		}
	})
	t.Run("pushes apart the circles a burst puts on top of each other", func(t *testing.T) {
		g, s := started(t)
		g.Press(input.KeySpace)
		assert.Greater(t, deepest(s), float64(maxRadius))

		g.Step(2 * clock.TickRate)
		assert.Less(t, deepest(s), settled)
	})
	t.Run("counts the circles, the pairs the hash gives and those that touch", func(t *testing.T) {
		g, s := started(t)

		g.Step(1)
		expected := fmt.Sprintf("%d circles   %d pairs   %d contacts", crowd, len(s.pairs), len(s.contacts))
		assert.Equal(t, texts(g, s), []string{expected, help})
		assert.LessOrEqual(t, len(s.contacts), len(s.pairs))
	})
	t.Run("tints the circles that touch another", func(t *testing.T) {
		g, s := started(t)
		g.Press(input.KeySpace)

		assert.NotEmpty(t, g.CommandsOfOrder(orderTouching))
		assert.Equal(t, touching(s), 2*len(s.contacts)-shared(s))
	})
	t.Run("adds a burst of circles on Space, up to the most the field holds", func(t *testing.T) {
		g, s := started(t)

		g.Press(input.KeySpace)
		assert.Length(t, s.circles, crowd+burst)
		for range (most - crowd) / burst {
			g.Press(input.KeySpace)
		}
		assert.Length(t, s.circles, most)
	})
	t.Run("shows the broad phase on H and hides it again", func(t *testing.T) {
		g, _ := started(t)
		g.Step(1)
		assert.Empty(t, g.CommandsOfOrder(orderPair))

		g.Press(input.KeyH)
		assert.Length(t, g.CommandsOfOrder(orderCell), 1)
		assert.Length(t, g.CommandsOfOrder(orderPair), 1)
		assert.Length(t, g.CommandsOfOrder(orderContact), 1)
		g.Press(input.KeyH)
		assert.Empty(t, g.CommandsOfOrder(orderPair))
	})
	t.Run("ends a replay holding every value it recorded", func(t *testing.T) {
		enginetest.CheckReplay(t, config, setup, func(g *enginetest.Game) {
			g.Step(30)
			g.Press(input.KeySpace)
			g.Press(input.KeyH)
			g.Step(60)
			g.Press(input.KeySpace)
			g.Step(30)
		})
	})
	t.Run("allocates nothing to separate a crowd once grown", func(t *testing.T) {
		g, s := started(t)
		g.Press(input.KeySpace)
		g.Step(grown)

		assert.Allocates(t, func() {
			for i := range s.circles {
				s.circles[i].advance()
			}
			s.separate()
			for i := range s.circles {
				s.circles[i].settle()
			}
		}, 0)
	})
}

// started returns the game of the setup, its first frame run, and the scene it started with.
func started(t *testing.T) (*enginetest.Game, *scene) {
	return startedWith(t, config)
}

// scattered returns the circles of a game of the seed after its first tick.
func scattered(t *testing.T, seed uint64) []geom.Circle[float64] {
	seeded := config
	seeded.Seed = seed
	_, s := startedWith(t, seeded)

	circles := make([]geom.Circle[float64], len(s.circles))
	for i, c := range s.circles {
		circles[i] = c.circle()
	}

	return circles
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

// texts returns the texts the last frame drew in the font of the scene.
func texts(g *enginetest.Game, s *scene) []string {
	return slices.Collect(s.font.Texts(g.Annotations(), g.Commands()))
}

// deepest returns how far the two circles that overlap most overlap.
func deepest(s *scene) float64 {
	depth := 0.0
	for i := range s.circles {
		for j := i + 1; j < len(s.circles); j++ {
			if contact, ok := s.circles[i].circle().CollideCircle(s.circles[j].circle()); ok {
				depth = max(depth, contact.Depth)
			}
		}
	}

	return depth
}

// touching returns how many circles the last tick marked as touching another.
func touching(s *scene) int {
	count := 0
	for _, c := range s.circles {
		if c.touching {
			count++
		}
	}

	return count
}

// shared returns how many times a circle appears in the contacts beyond its first.
func shared(s *scene) int {
	seen := map[int]bool{}
	shared := 0
	for _, pair := range s.contacts {
		for _, i := range []int{pair.A, pair.B} {
			if seen[i] {
				shared++
			}
			seen[i] = true
		}
	}

	return shared
}
