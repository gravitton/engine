package main

import (
	"strconv"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/random"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

const (
	columns     = 14
	rows        = 6
	waves       = 3
	startLives  = 3
	paddleY     = 164.0
	paddleSpeed = 4.0
	startSpeed  = 3.0
	waveSpeedUp = 0.5
	maxLean     = 0.6
	maxBounces  = 4
	brickGap    = 2.0
	wallDepth   = 100.0
	ballRadius  = 3.0
)

var (
	brickCell  = geom.Sz(22.0, 10.0)
	wallOrigin = geom.Pt(6.0, 23.0)
	paddleSize = geom.Sz(40.0, 6.0)
	rowColors  = [rows]draw.Color{
		draw.RGB(235, 90, 90),
		draw.RGB(240, 150, 80),
		draw.RGB(240, 215, 90),
		draw.RGB(120, 210, 110),
		draw.RGB(100, 170, 240),
		draw.RGB(170, 130, 235),
	}
	walls = [3]geom.Box[float64]{
		geom.Bx(geom.Pt(-wallDepth, -wallDepth), geom.Pt(0, field.Max.Y+wallDepth)),
		geom.Bx(geom.Pt(field.Max.X, -wallDepth), geom.Pt(field.Max.X+wallDepth, field.Max.Y+wallDepth)),
		geom.Bx(geom.Pt(-wallDepth, -wallDepth), geom.Pt(field.Max.X+wallDepth, 0)),
	}
)

// play is a game under way: the wall of bricks, each standing or broken, the paddle at the bottom
// and the ball resting on it until it is launched.
type play struct {
	game     *game
	bricks   *grid.Grid[bool]
	standing int
	wave     int
	paddle   engine.Interpolated[float64]
	ball     engine.Interpolated[geom.Point[float64]]
	velocity geom.Vector[float64]
	speed    float64
	launched bool
	score    int
	lives    int
	tune     audio.Voice
}

func newPlay(g *game) *play {
	p := &play{
		game: g,
		bricks: grid.NewRect[bool](geom.Sz(columns, rows), brickCell, func(options *grid.SquareOptions) {
			options.Origin = wallOrigin
		}),
		wave:  1,
		speed: startSpeed,
		lives: startLives,
	}
	p.paddle.Reset(field.Center().X)
	p.stand()

	return p
}

// Enter starts the tune, looping as long as the play lasts.
func (p *play) Enter(*engine.Context) error {
	p.tune = p.game.audio.Play(p.game.sounds.music, audio.Playback{Volume: musicVolume, Loop: true})

	return nil
}

// Exit stops the tune.
func (p *play) Exit(*engine.Context) {
	p.game.audio.Stop(p.tune)
	p.tune = 0
}

func (p *play) Tick(context *engine.Context) {
	keys, mouse := context.Input.Keys, context.Input.Mouse
	p.game.turnVolume(keys.Pressed)
	if keys.Pressed.Contains(input.KeyEscape) || keys.Pressed.Contains(input.KeyP) {
		context.Scenes.Push(pause{play: p}, engine.KeepBelowDrawn)
		return
	}

	p.steer(context)
	if !p.launched {
		p.ball.Set(p.resting())
		if keys.Pressed.Contains(input.KeySpace) || mouse.Buttons.Pressed.Contains(input.MouseButtonLeft) {
			p.launch(context.Random)
		}
		return
	}

	p.fly(p.shoved(p.ballCircle()))
	switch {
	case p.ball.Current().Y > field.Max.Y:
		p.miss(context)
	case p.standing == 0:
		p.clear(context)
	}
}

func (p *play) Draw(screen *engine.Screen, alpha float64) {
	g := p.game
	screen.Clear(background)
	playfield := g.fit(screen.Size())

	for cell := range p.bricks.All() {
		if *cell.Value() {
			transform := playfield.Translate(cell.Center().XY())
			screen.Sprite(g.brick, transform, draw.Style{Tint: rowColors[cell.Index().Y], Order: orderBricks})
		}
	}

	paddle := geom.Pt(p.paddle.At(alpha, geom.Lerp), paddleY+paddleSize.Height/2)
	screen.Sprite(g.paddle, playfield.Translate(paddle.XY()), draw.Style{Order: orderPaddle})
	ball := p.ball.At(alpha, geom.Point[float64].Lerp)
	screen.Sprite(g.ball, playfield.Translate(ball.XY()), draw.Style{Order: orderBall})

	hud := "SCORE " + strconv.Itoa(p.score) + "   LIVES " + strconv.Itoa(p.lives) + "   WAVE " + strconv.Itoa(p.wave)
	g.font.Draw(screen, hud, playfield.Translate(8, 4), draw.Style{Order: orderText})
}

// steer moves the paddle a step along the arrows held, or under the cursor where it moved, and
// keeps it inside the playfield.
func (p *play) steer(context *engine.Context) {
	keys, mouse := context.Input.Keys.Held, context.Input.Mouse
	x := p.paddle.Current()

	if keys.Contains(input.KeyArrowLeft) || keys.Contains(input.KeyA) {
		x -= paddleSpeed
	}
	if keys.Contains(input.KeyArrowRight) || keys.Contains(input.KeyD) {
		x += paddleSpeed
	}
	if !mouse.Delta.IsZero() {
		x = mouse.Cursor.Transform(p.game.fit(context.Screen).Inverse()).X
	}

	half := paddleSize.Width / 2
	p.paddle.Set(geom.Clamp(x, field.Min.X+half, field.Max.X-half))
}

// launch sends the ball up off the paddle, leaning left or right at random.
func (p *play) launch(rand *random.Rand) {
	lean := rand.Range(-maxLean, maxLean)
	p.velocity = geom.Vec(lean, -1).Resize(p.speed)
	p.launched = true
}

// shoved returns the ball pushed back out of the paddle where the paddle slid into it, sent up
// off the paddle if it was falling.
func (p *play) shoved(ball geom.Circle[float64]) geom.Circle[float64] {
	contact, ok := geom.Collide[float64](ball, p.paddleBox())
	if !ok || contact.Depth == 0 {
		return ball
	}

	ball = ball.Translate(contact.Separation())
	if p.velocity.Y > 0 {
		p.leavePaddle(ball.Center.X)
	}

	return ball
}

// fly moves the ball by its velocity, bouncing off what it reaches on the way. A tick of more
// bounces than maxBounces ends where the last one left it.
func (p *play) fly(ball geom.Circle[float64]) {
	motion := p.velocity
	for range maxBounces {
		reached, ok := p.reach(ball, motion)
		if !ok {
			ball = ball.Translate(motion)
			break
		}

		ball = ball.Translate(motion.Multiply(reached.Fraction))
		p.bounce(reached, ball)
		motion = p.velocity.Multiply(1 - reached.Fraction)
	}
	p.ball.Set(ball.Center)
}

// reach returns the first thing the ball reaches moving by the motion: a wall, the paddle on the
// way down, or a standing brick of those its sweep covers.
func (p *play) reach(ball geom.Circle[float64], motion geom.Vector[float64]) (collision, bool) {
	s := sweep{ball: ball, motion: motion}
	for _, wall := range walls {
		s.against(wall, collision{obstacle: obstacleWall})
	}
	if motion.Y > 0 {
		s.against(p.paddleBox(), collision{obstacle: obstaclePaddle})
	}
	for index := range p.bricks.CoverBoxSeq(ball.Bounds().Union(ball.Translate(motion).Bounds())) {
		cell := p.bricks.Cell(index)
		if *cell.Value() {
			s.against(cell.Bounds().Shrink(brickGap), collision{obstacle: obstacleBrick, brick: index})
		}
	}

	return s.first, s.found
}

// bounce turns the ball away from what it reached, breaking a brick it reached: off the paddle at
// a lean of where along it the ball landed, off anything else mirrored across the normal.
func (p *play) bounce(reached collision, ball geom.Circle[float64]) {
	x := ball.Center.X
	switch reached.obstacle {
	case obstacleWall:
		p.velocity = p.velocity.Reflect(reached.Normal)
		p.game.sound(p.game.sounds.wall, x)
	case obstaclePaddle:
		p.leavePaddle(x)
	case obstacleBrick:
		p.velocity = p.velocity.Reflect(reached.Normal)
		p.breakBrick(reached.brick, x)
	}
}

// leavePaddle sends the ball up off the paddle, leaning toward the side of it at x.
func (p *play) leavePaddle(x float64) {
	lean := geom.Clamp((x-p.paddle.Current())/(paddleSize.Width/2), -1, 1)
	p.velocity = geom.Vec(lean, -1).Resize(p.speed)
	p.game.sound(p.game.sounds.paddle, x)
}

// breakBrick takes the brick out of the wall, scored by its row.
func (p *play) breakBrick(index grid.Index, x float64) {
	p.bricks.Cell(index).Set(false)
	p.standing--
	p.score += 10 * (rows - index.Y)
	p.game.sound(p.game.sounds.brick, x)
}

// miss takes a life for the ball lost below the paddle, and ends the game with the last one.
func (p *play) miss(context *engine.Context) {
	p.lives--
	p.game.sound(p.game.sounds.lose, p.ball.Current().X)
	p.launched = false
	p.ball.Reset(p.resting())

	if p.lives == 0 {
		p.end(context, "GAME OVER")
		return
	}

	p.announce(context, "BALL LOST - "+strconv.Itoa(p.lives)+" LEFT")
}

// clear stands the next wave, faster, or wins the game after the last.
func (p *play) clear(context *engine.Context) {
	if p.wave == waves {
		p.end(context, "YOU WON")
		return
	}

	p.wave++
	p.speed += waveSpeedUp
	p.stand()
	p.announce(context, "WAVE "+strconv.Itoa(p.wave))
}

// announce shows the line on a banner over the play, which goes on beneath it.
func (p *play) announce(context *engine.Context, line string) {
	context.Scenes.Push(&banner{play: p, line: line}, engine.KeepBelowDrawn|engine.KeepBelowTicking)
}

// end leaves the play and whatever is above it for the title, which shows how it ended.
func (p *play) end(context *engine.Context, outcome string) {
	result := outcome + " - SCORE " + strconv.Itoa(p.score)
	context.Scenes.Reset(&title{game: p.game, result: result})
}

// stand stands every brick and puts the ball back on the paddle.
func (p *play) stand() {
	p.bricks.Fill(true)
	p.standing = columns * rows
	p.launched = false
	p.ball.Reset(p.resting())
}

// resting returns the center of the ball lying on the middle of the paddle.
func (p *play) resting() geom.Point[float64] {
	return geom.Pt(p.paddle.Current(), paddleY-ballRadius)
}

func (p *play) ballCircle() geom.Circle[float64] {
	return geom.Circ(p.ball.Current(), ballRadius)
}

func (p *play) paddleBox() geom.Box[float64] {
	return geom.BoxFromSize(paddleSize).AlignTo(geom.DirectionUp, geom.Pt(p.paddle.Current(), paddleY))
}

// obstacle is what the ball can reach.
type obstacle uint8

const (
	obstacleWall obstacle = iota
	obstaclePaddle
	obstacleBrick
)

// collision is where the ball reaches an obstacle, and which brick where it is one.
type collision struct {
	geom.Hit[float64]
	obstacle obstacle
	brick    grid.Index
}

// sweep is the ball moving by the motion, and the first obstacle it reaches of those it is
// swept against.
type sweep struct {
	ball   geom.Circle[float64]
	motion geom.Vector[float64]
	first  collision
	found  bool
}

// against sweeps the ball against the box of the obstacle, which becomes the first where the ball
// reaches it sooner.
func (s *sweep) against(box geom.Box[float64], obstacle collision) {
	hit, ok := geom.Sweep[float64](s.ball, s.motion, box)
	if !ok || s.found && hit.Fraction >= s.first.Fraction {
		return
	}

	obstacle.Hit = hit
	s.first, s.found = obstacle, true
}
