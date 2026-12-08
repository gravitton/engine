package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/geometry/geomtest"
)

func TestPlay(t *testing.T) {
	t.Run("rests the ball on the paddle until it is launched", func(t *testing.T) {
		g, _, p := playing(t, nil)

		g.Hold(input.KeyArrowRight, 10)
		assert.Equal(t, p.ball.Current(), p.resting())
		g.Press(input.KeySpace)
		g.Step(1)
		assert.Less(t, p.ball.Current().Y, p.resting().Y)
	})
	t.Run("moves the paddle along the arrows and stops it at the walls", func(t *testing.T) {
		g, _, p := playing(t, nil)

		g.Hold(input.KeyArrowLeft, 5)
		assert.Equal(t, p.paddle.Current(), field.Center().X-5*paddleSpeed)
		g.Hold(input.KeyArrowRight, 100)
		assert.Equal(t, p.paddle.Current(), field.Max.X-paddleSize.Width/2)
	})
	t.Run("moves the paddle under the cursor", func(t *testing.T) {
		g, _, p := playing(t, nil)

		g.Step(1)
		g.Input.Cursor = geom.Pt(300.0, 500.0)
		g.Step(1)
		assert.EqualDelta(t, p.paddle.Current(), 100, 1e-9)
	})
	t.Run("never passes through a brick, however fast it goes", func(t *testing.T) {
		g, _, p := playing(t, func(p *play) {
			fly(p, geom.Pt(149.0, 140.0), geom.Vec(0.0, -24.0))
		})

		for range 5 {
			g.Step(1)
			for cell := range p.bricks.All() {
				if *cell.Value() {
					assert.False(t, overlaps(p.ballCircle(), cell.Bounds().Shrink(brickGap)), cell.Index().String()+": ")
				}
			}
		}
		assert.False(t, *p.bricks.Cell(geom.Pt(6, 5)).Value())
		assert.Equal(t, p.standing, columns*rows-1)
		assert.Greater(t, p.velocity.Y, 0)
	})
	t.Run("breaks a brick, scores it by its row and knocks where it was", func(t *testing.T) {
		g, shared, p := playing(t, func(p *play) {
			fly(p, geom.Pt(149.0, 90.0), geom.Vec(0.0, -6.0))
		})

		g.Step(1)
		assert.Equal(t, p.score, 10)
		assert.Contains(t, g.Plays(), played(shared.sounds.brick, 149))
		assert.Contains(t, texts(g, shared.font), "SCORE 10   LIVES 3   WAVE 1")
	})
	t.Run("scores a brick of the top row the most", func(t *testing.T) {
		g, _, p := playing(t, func(p *play) {
			p.bricks.Fill(false)
			p.bricks.Cell(geom.Pt(6, 0)).Set(true)
			p.standing = 1
			fly(p, geom.Pt(149.0, 90.0), geom.Vec(0.0, -6.0))
		})

		g.Step(20)
		assert.Equal(t, p.score, 60)
	})
	t.Run("bounces off a wall mirrored, and knocks there", func(t *testing.T) {
		g, shared, p := playing(t, func(p *play) {
			fly(p, geom.Pt(5.0, 120.0), geom.Vec(-4.0, -3.0))
		})

		g.Step(1)
		geomtest.AssertVector(t, p.velocity, geom.Vec(4.0, -3.0))
		assert.Contains(t, g.Plays(), played(shared.sounds.wall, 3))
	})
	t.Run("bounces off the paddle leaning toward the side it lands on", func(t *testing.T) {
		g, shared, p := playing(t, func(p *play) {
			fly(p, geom.Pt(field.Center().X+10, 150.0), geom.Vec(0.0, 5.0))
		})

		g.Step(3)
		assert.Greater(t, p.velocity.X, 0)
		assert.Less(t, p.velocity.Y, 0)
		assert.EqualDelta(t, p.velocity.Length(), p.speed, 1e-9)
		assert.Equal(t, g.Plays()[0].Clip, shared.sounds.paddle)
	})
	t.Run("loses a life for the ball below the paddle and rests the next on it", func(t *testing.T) {
		g, shared, p := playing(t, func(p *play) {
			fly(p, geom.Pt(20.0, 176.0), geom.Vec(0.0, 5.0))
		})

		g.Step(1)
		assert.Equal(t, p.lives, startLives-1)
		assert.False(t, p.launched)
		assert.Contains(t, g.Plays(), played(shared.sounds.lose, 20))
	})
	t.Run("ends the game with the last life, how it ended on the title", func(t *testing.T) {
		g, shared, _ := playing(t, func(p *play) {
			p.lives, p.score = 1, 70
			fly(p, geom.Pt(20.0, 176.0), geom.Vec(0.0, 5.0))
		})

		g.Step(2)
		assert.Contains(t, texts(g, shared.font), "GAME OVER - SCORE 70")
	})
	t.Run("stands a faster wave once the last brick breaks", func(t *testing.T) {
		g, shared, p := playing(t, lastBrick)

		g.Step(2)
		assert.Equal(t, p.standing, columns*rows)
		assert.Equal(t, p.speed, startSpeed+waveSpeedUp)
		assert.False(t, p.launched)
		assert.Contains(t, texts(g, shared.font), "WAVE 2")
	})
	t.Run("wins the game with the last brick of the last wave", func(t *testing.T) {
		g, shared, p := playing(t, func(p *play) {
			lastBrick(p)
			p.wave, p.score = waves, 1200
		})

		g.Step(2)
		assert.Contains(t, texts(g, shared.font), "YOU WON - SCORE 1210")
		assert.Equal(t, p.tune, 0)
	})
	t.Run("pushes the ball out of the paddle sliding into it, and sends it up", func(t *testing.T) {
		g, _, p := playing(t, func(p *play) {
			fly(p, geom.Pt(184.0, 166.0), geom.Vec(0.0, 0.5))
		})

		g.Hold(input.KeyArrowRight, 1)
		assert.False(t, overlaps(p.ballCircle(), p.paddleBox()))
		assert.Less(t, p.velocity.Y, 0)
		assert.Greater(t, p.velocity.X, 0)
	})
	t.Run("pushes the ball out of the paddle allocating nothing", func(t *testing.T) {
		_, _, p := playing(t, func(p *play) {
			fly(p, geom.Pt(160.0, 166.0), geom.Vec(0.0, -1.0))
		})
		ball := p.ballCircle()

		assert.Allocates(t, func() {
			sinkCircle = p.shoved(ball)
		}, 0)
	})
	t.Run("sweeps the ball across the walls, the paddle and the bricks allocating nothing", func(t *testing.T) {
		_, _, p := playing(t, func(p *play) {
			fly(p, geom.Pt(20.0, 176.0), geom.Vec(0.0, -200.0))
		})
		ball := p.ballCircle()

		assert.Allocates(t, func() {
			sinkCollision, sinkFound = p.reach(ball, p.velocity)
		}, 0)
	})
	t.Run("shows a banner over a lost ball while the play goes on beneath, until the launch", func(t *testing.T) {
		g, shared, p := playing(t, func(p *play) {
			fly(p, geom.Pt(20.0, 176.0), geom.Vec(0.0, 5.0))
		})

		g.Step(1)
		assert.Contains(t, texts(g, shared.font), "BALL LOST - 2 LEFT")
		g.Hold(input.KeyArrowLeft, 5)
		assert.Less(t, p.paddle.Current(), field.Center().X)
		assert.Contains(t, texts(g, shared.font), "BALL LOST - 2 LEFT")
		g.Press(input.KeySpace)
		assert.NotContains(t, texts(g, shared.font), "BALL LOST - 2 LEFT")
	})
	t.Run("takes the banner down once it has been read", func(t *testing.T) {
		g, shared, _ := playing(t, func(p *play) {
			fly(p, geom.Pt(20.0, 176.0), geom.Vec(0.0, 5.0))
		})

		g.Step(bannerTicks + 1)
		assert.NotContains(t, texts(g, shared.font), "BALL LOST - 2 LEFT")
	})
	t.Run("starts the tune looping with the play", func(t *testing.T) {
		g, shared, p := playing(t, nil)

		g.Step(1)
		assert.Equal(t, g.Plays(), []audio.Play{{Clip: shared.sounds.music, Playback: audio.Playback{Volume: musicVolume, Loop: true}}})
		assert.NotEqual(t, p.tune, 0)
	})
	t.Run("stops the tune when the game ends", func(t *testing.T) {
		g, _, p := playing(t, func(p *play) {
			p.lives = 1
			fly(p, geom.Pt(20.0, 176.0), geom.Vec(0.0, 5.0))
		})

		g.Step(1)
		assert.Equal(t, p.tune, 0)
	})
	t.Run("pauses on Escape, the ball frozen beneath", func(t *testing.T) {
		g, shared, p := playing(t, func(p *play) {
			fly(p, geom.Pt(149.0, 140.0), geom.Vec(0.0, -2.0))
		})

		g.Press(input.KeyEscape)
		at := p.ball.Current()
		g.Step(10)
		assert.Equal(t, p.ball.Current(), at)
		assert.Contains(t, texts(g, shared.font), "PAUSED")
	})
}

// played returns the play of the clip the game sounds at x.
func played(clip audio.Clip, x float64) audio.Play {
	return audio.Play{Clip: clip, Playback: audio.Playback{Volume: soundVolume, Pan: float32(x/field.Width()*2 - 1)}}
}

// overlaps reports whether the ball and the box share more than a point of their edges.
func overlaps(ball geom.Circle[float64], box geom.Box[float64]) bool {
	contact, ok := ball.CollideBox(box)

	return ok && contact.Depth > 0
}

// lastBrick leaves the brick of the bottom row in the seventh column the last one standing, the
// ball flying up into it.
func lastBrick(p *play) {
	p.bricks.Fill(false)
	p.bricks.Cell(geom.Pt(6, 5)).Set(true)
	p.standing = 1
	fly(p, geom.Pt(149.0, 90.0), geom.Vec(0.0, -6.0))
}

// fly launches the ball of the play from the point by the velocity.
func fly(p *play, from geom.Point[float64], velocity geom.Vector[float64]) {
	p.launched = true
	p.velocity = velocity
	p.ball.Reset(from)
}

// playing returns a game started on a play of the shared game, arranged by the function where it
// is not nil, the shared game and the play.
func playing(t *testing.T, arrange func(p *play)) (*enginetest.Game, *game, *play) {
	t.Helper()

	var p *play
	g, shared := start(t, seed, func(shared *game) engine.Scene {
		p = newPlay(shared)
		if arrange != nil {
			arrange(p)
		}

		return p
	})

	return g, shared, p
}

var (
	sinkCircle    geom.Circle[float64]
	sinkCollision collision
	sinkFound     bool
)
