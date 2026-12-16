package main

import (
	"bytes"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const botFrames = 900

func TestPlay(t *testing.T) {
	t.Run("starts the level, the hero on its start and the bodies on theirs", func(t *testing.T) {
		_, p := playing(t, 0)

		b := heroOf(p)
		assert.Equal(t, b.footAt(1), p.level().start)
		assert.True(t, b.grounded)
		assert.Equal(t, p.crawling.Len(), len(p.level().slimes))
		assert.Equal(t, p.turning.Len(), len(p.level().coins))
		assert.Equal(t, p.status.lives, lives)
	})
	t.Run("plays the tune of the caves looping on the music bus", func(t *testing.T) {
		_, p := playing(t, 0)

		assert.Equal(t, p.game.tune.clip, p.game.tunes.cave.clip)
		assert.NotEqual(t, p.game.tune.voice, 0)
	})
	t.Run("runs the hero the way held, facing it", func(t *testing.T) {
		g, p := playing(t, 0)
		x := heroOf(p).at.X

		g.Hold(input.KeyArrowLeft, 10)
		assert.EqualDelta(t, heroOf(p).at.X, x-10*runSpeed, 1e-9)
		assert.Equal(t, heroOf(p).facing, -1.0)
	})
	t.Run("jumps the hero higher the longer the jump is held", func(t *testing.T) {
		tapped := apex(t, 1)
		held := apex(t, 30)

		assert.Less(t, held, tapped-tileSize)
	})
	t.Run("jumps the hero a moment after it ran off the ground", func(t *testing.T) {
		g, p := playing(t, 0)
		place(p, geom.Pt(276.0, 160))

		g.Hold(input.KeyArrowRight, 4)
		assert.False(t, heroOf(p).grounded)
		g.Hold(input.KeySpace, 10)
		assert.Less(t, heroOf(p).velocity.Y, 0.0)
	})
	t.Run("fires a shot the way the hero faces, as often as it cools down", func(t *testing.T) {
		g, p := playing(t, 0)

		g.Hold(input.KeyX, 2*fireTicks+1)
		assert.Equal(t, p.flying.Len(), 3)
		for row := range p.flying.All() {
			b, _ := row.Get()
			assert.Greater(t, b.velocity.X, 0.0)
		}
	})
	t.Run("ends a shot at the ground it flies into", func(t *testing.T) {
		g, p := playing(t, 0)
		place(p, geom.Pt(200.0, 160))

		g.Press(input.KeyX)
		g.Step(10)
		assert.Equal(t, p.flying.Len(), 0)
	})
	t.Run("ends a slime and the shot that hits it", func(t *testing.T) {
		g, p := playing(t, 0)
		place(p, geom.Pt(344.0, 160))
		slimes := p.crawling.Len()

		g.Press(input.KeyX)
		g.Step(30)
		assert.Equal(t, p.crawling.Len(), slimes-1)
		assert.Equal(t, p.flying.Len(), 0)
	})
	t.Run("collects the coins the hero touches", func(t *testing.T) {
		g, p := playing(t, 0)
		coins := p.turning.Len()
		place(p, geom.Pt(168.0, 160))

		g.Step(1)
		assert.Equal(t, p.status.coins, 1)
		assert.Equal(t, p.turning.Len(), coins-1)
		assert.Equal(t, g.Plays(), []audio.Play{{Clip: p.game.sounds.coin.clip, Playback: audio.Playback{Volume: coinVolume, Bus: effectsBus}}})
	})
	t.Run("hurts the hero on a slime, on spikes and in a pit, standing it at the start", func(t *testing.T) {
		dangers := []struct {
			name string
			foot geom.Point[float64]
		}{
			{"a slime", geom.Pt(408.0, 160)},
			{"spikes", geom.Pt(616.0, 160)},
			{"a pit", geom.Pt(296.0, 160)},
		}
		for _, danger := range dangers {
			t.Run(danger.name, func(t *testing.T) {
				g, p := playing(t, 0)
				place(p, danger.foot)

				g.Step(30)
				assert.Equal(t, p.status.lives, lives-1)
				assert.Equal(t, heroOf(p).footAt(1), p.level().start)
			})
		}
	})
	t.Run("keeps a hero just hurt safe for a while", func(t *testing.T) {
		g, p := playing(t, 0)
		place(p, geom.Pt(616.0, 160))
		g.Step(1)

		place(p, geom.Pt(616.0, 160))
		g.Step(safeTicks / 2)
		assert.Equal(t, p.status.lives, lives-1)
		g.Step(safeTicks / 2)
		assert.Equal(t, p.status.lives, lives-2)
	})
	t.Run("begins the level again once the hero is out of lives", func(t *testing.T) {
		g, p := playing(t, 0)
		p.status.lives, p.status.coins = 1, 4
		place(p, geom.Pt(616.0, 160))

		g.Step(2)
		assert.Equal(t, p.status.lives, lives)
		assert.Equal(t, p.status.coins, 0)
		assert.Equal(t, p.status.number, 0)
		assert.Equal(t, p.turning.Len(), len(p.level().coins))
	})
	t.Run("begins the next level at the flag, the level cleared kept in the profile", func(t *testing.T) {
		g, p := playing(t, 0)
		place(p, geom.Pt(920.0, 160))

		g.Hold(input.KeyArrowRight, 4)
		assert.Equal(t, p.status.number, 1)
		assert.Equal(t, p.game.profile.cleared, 1)
		assert.True(t, shows(g, p.game, "CAVE 2"))
		closeGame(g)
		kept := newProfile()
		assert.NoError(t, kept.load(p.game.profileFile))
		assert.Equal(t, kept.cleared, 1)
	})
	t.Run("reaches the flag over its head", func(t *testing.T) {
		g, p := playing(t, 0)
		place(p, geom.Pt(936.0, 120))

		g.Step(1)
		assert.Equal(t, p.status.number, 1)
	})
	t.Run("returns to the title after the last level", func(t *testing.T) {
		g, p := playing(t, levelCount-1)
		place(p, geom.Pt(1048.0, 160))

		g.Hold(input.KeyArrowRight, 4)
		assert.True(t, shows(g, p.game, "EVERY CAVE CLEARED"))
	})
	t.Run("follows the hero with the camera, within the level", func(t *testing.T) {
		g, p := playing(t, 0)

		assert.Equal(t, p.status.camera.Current().X, view.Width()/2)
		place(p, geom.Pt(600.0, 160))
		g.Step(20)
		assert.EqualDelta(t, p.status.camera.Current().X, heroOf(p).box().Center().X, 1e-3)
	})
	t.Run("pauses on Escape, the play standing still", func(t *testing.T) {
		g, p := playing(t, 0)

		g.Press(input.KeyEscape)
		x := heroOf(p).at.X
		g.Hold(input.KeyArrowRight, 10)
		assert.True(t, shows(g, p.game, "Paused"))
		assert.Equal(t, heroOf(p).at.X, x)
	})
	t.Run("begins the level the console asks for, and sets the lives", func(t *testing.T) {
		g, p := playing(t, 0)

		typed(g, "level 3")
		assert.Equal(t, p.status.number, 2)
		typed(g, "lives 9")
		assert.Equal(t, p.status.lives, 9)
		typed(g, "level 4")
		typed(g, "lives none")
		lines := p.game.tools.console.Lines()
		assert.Equal(t, lines[len(lines)-3], "level takes a number from 1 to 3")
		assert.Equal(t, lines[len(lines)-1], "lives takes a number of lives")
	})
	t.Run("shows the level, the bodies and the pairs on the overlay", func(t *testing.T) {
		g, p := playing(t, 0)

		g.Press(input.KeyF3)
		g.Step(1)
		lines := slices.Collect(p.game.font.Texts(g.Annotations(), g.Commands()))
		bodies := 1 + len(p.level().slimes) + len(p.level().coins)
		assert.Contains(t, lines, "level 1")
		assert.Contains(t, lines, "bodies "+strconv.Itoa(bodies))
		assert.Contains(t, lines, "pairs 0")
	})
	t.Run("outlines the bodies in the canvas of the cave, through the camera it was drawn through", func(t *testing.T) {
		g, p := playing(t, 0)

		g.Press(input.KeyF3)
		g.Step(1)
		outlined := false
		for _, command := range g.CommandsOfOrder(orderText) {
			if command.Kind == draw.KindStroke {
				outlined = true
				assert.Equal(t, command.Target, p.game.canvas.ID)
			}
		}
		assert.True(t, outlined, "the overlay strokes the boxes: ")
	})
	t.Run("plays on a level changed while it runs", func(t *testing.T) {
		files := watched()
		reloading := config
		reloading.Files, reloading.HotReload = files, true
		g, p := playingWith(t, reloading, 0)
		pit := geom.Pt(18, 10)
		assert.False(t, p.level().isSolid(pit))

		level := files["level-1.txt"].Data
		rows := bytes.Split(level, []byte("\n"))
		rows[10] = bytes.Repeat([]byte("#"), len(rows[10]))
		touch(files, "level-1.txt", bytes.Join(rows, []byte("\n")))
		g.Input.Elapsed = time.Second / 2
		g.Step(1)
		assert.True(t, p.level().isSolid(pit))
	})
	t.Run("draws the level at its pixel size, scaled up whole onto the screen", func(t *testing.T) {
		g, p := playing(t, 0)

		g.Step(1)
		commands := g.Commands()
		last := commands[len(commands)-1]
		assert.Equal(t, last.Sprite.Texture, p.game.canvas)
		assert.Equal(t, last.Transform.A, float32(3))
		assert.Equal(t, enginetest.Center(last), geom.Pt[float32](480, 270))
	})
	t.Run("lights the cave by a canvas multiplied over the level", func(t *testing.T) {
		g, p := playing(t, 0)

		g.Step(1)
		lit := g.CommandsOfOrder(orderLight)
		assert.Length(t, lit, 1)
		assert.Equal(t, lit[0].Sprite.Texture, p.game.lights)
		assert.Equal(t, lit[0].Style.Blend, draw.BlendMultiply)
	})
	t.Run("allocates nothing to run its systems once grown", func(t *testing.T) {
		g, p := playing(t, 0)
		g.Hold(input.KeyX, fireTicks+1)

		assert.Allocates(t, func() {
			p.patrol()
			p.fall()
			p.fly()
			p.collide()
			p.endanger()
			p.animate()
			p.follow()
		}, 0)
	})
}

func TestPlay_Finish(t *testing.T) {
	t.Run("lets a bot clear every level by running, jumping and firing", func(t *testing.T) {
		for number := range levelCount {
			t.Run("cave "+strconv.Itoa(number+1), func(t *testing.T) {
				t.Parallel()
				g, p := playing(t, number)

				for frame := 0; p.game.profile.cleared <= number && frame < botFrames; frame++ {
					pilot(g, p)
				}
				assert.Greater(t, p.game.profile.cleared, number, "the bot reaches the flag: ")
			})
		}
	})
}

// apex returns the highest the hero reaches in a jump held for the number of frames.
func apex(t *testing.T, frames int) float64 {
	t.Helper()
	g, p := playing(t, 0)

	highest := heroOf(p).at.Y
	g.Input.Keys = input.SetOf(input.KeySpace)
	for frame := range 40 {
		if frame == frames {
			g.Input.Keys = input.Set[input.Key]{}
		}
		g.Step(1)
		highest = min(highest, heroOf(p).at.Y)
	}

	return highest
}

// pilot plays the level for a frame: running right, firing, and jumping where a pit, spikes or a
// wall lie ahead, for as long as the hero rises.
func pilot(g *enginetest.Game, p *play) {
	b, l := heroOf(p), p.level()
	keys := input.SetOf(input.KeyArrowRight, input.KeyX)
	ahead := b.at.X + b.size.Width + 6
	feet := b.at.Y + b.size.Height
	pit := !l.isSolidAt(geom.Pt(ahead, feet+1))
	wall := l.isSolidAt(geom.Pt(ahead, feet-1))
	spikes := l.spikes(b.box().Translate(geom.Vec(12.0, 0)))
	held := g.Input.Keys.Contains(input.KeySpace)
	switch {
	case !b.grounded && held && b.velocity.Y < 0:
		keys = keys.Add(input.KeySpace)
	case b.grounded && !held && (pit || wall || spikes):
		keys = keys.Add(input.KeySpace)
	}
	g.Input.Keys = keys
	g.Step(1)
}

// heroOf returns the body of the hero of the play.
func heroOf(p *play) *body {
	b, _, _ := p.player.Get(p.status.hero)

	return b
}

// place stands the hero of the play on the point of the ground, still.
func place(p *play, foot geom.Point[float64]) {
	heroOf(p).place(foot)
}

// closeGame closes the window of the game, so the game ends and the files it asked to write land.
func closeGame(g *enginetest.Game) {
	g.Input.Close = true
	g.Step(1)
}
