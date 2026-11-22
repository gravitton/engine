package main

import (
	"math"
	"strconv"

	"github.com/gravitton/container"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/random"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

const (
	stepTicks   = 10
	startLength = 3
	frameWidth  = 2.0
)

var (
	boardSize   = geom.Sz(12, 7)
	boardOrigin = geom.Pt(40.0, 28.0)
	white       = draw.RGB(255, 255, 255)
	grey        = draw.RGB(150, 150, 150)
	black       = draw.RGB(0, 0, 0)
	shade       = draw.NRGBA(0, 0, 0, 190)
	unit        = draw.SolidSprite(geom.SzU(1))
)

// tile is what lies on a cell of the board.
type tile uint8

const (
	tileEmpty tile = iota
	tileSnake
	tileApple
)

// scene is the one scene of the game: a board that waits for the first arrow, plays, and stands
// frozen once the snake crashes or fills it.
type scene struct {
	sprites sprites
	heading text.Font
	font    text.Font

	board *grid.Grid[tile]
	// body holds the cells of the snake, its head first.
	body container.Deque[grid.Index]
	// facing is the direction of the last step, and turn the direction of the next.
	facing  geom.Direction
	turn    geom.Direction
	ticks   int
	score   int
	started bool
	result  string
}

// Enter lays the first board.
func (s *scene) Enter(context *engine.Context) error {
	s.restart(context.Random)

	return nil
}

func (s *scene) Tick(context *engine.Context) {
	keys := context.Input.Keys.Pressed
	switch {
	case keys.Contains(input.KeyEscape):
		context.Scenes.Pop()
		return
	case s.result != "":
		if keys.Contains(input.KeySpace) {
			s.restart(context.Random)
		}
		return
	}

	s.steer(keys)
	if !s.started {
		return
	}
	s.ticks++
	if s.ticks == stepTicks {
		s.ticks = 0
		s.step(context.Random)
	}
}

func (s *scene) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(black)
	playfield := s.fit(screen.Size())

	bounds := s.board.Bounds()
	s.fill(screen, playfield, bounds.Grow(frameWidth), white, orderBoard)
	s.fill(screen, playfield, bounds, black, orderBoard)
	for cell := range s.board.All() {
		if *cell.Value() == tileApple {
			screen.Sprite(s.sprites.apple, playfield.Multiply(s.at(cell.Center())), draw.Style{Order: orderApple})
		}
	}
	for i, index := range s.body.All() {
		transform := playfield.Multiply(s.at(s.board.Cell(index).Center()))
		if i == 0 {
			screen.Sprite(s.sprites.head, transform.Rotate(s.facing.Angle()), draw.Style{Order: orderSnake})
			continue
		}
		screen.Sprite(s.sprites.body, transform, draw.Style{Order: orderSnake})
	}

	score := "SCORE " + strconv.Itoa(s.score)
	s.font.Draw(screen, score, playfield.Translate(40, 10), draw.Style{Tint: white, Order: orderText})
	switch {
	case s.result != "":
		s.banner(screen, playfield, s.result, "SPACE TO PLAY AGAIN - SCORE "+strconv.Itoa(s.score))
	case !s.started:
		s.banner(screen, playfield, "SNAKE", "ARROWS TO START")
	}
}

// restart lays a new board: the snake in its middle, facing right, and an apple on a free cell
// drawn from rand.
func (s *scene) restart(rand *random.Rand) {
	s.board = grid.NewRect[tile](boardSize, grid.RectCellScale(cellSide))
	s.board.MoveTo(boardOrigin)

	head := geom.Pt(boardSize.Width/2, boardSize.Height/2)
	s.body.Clear()
	for i := range startLength {
		s.body.PushBack(head.AddXY(-i, 0))
		s.board.Cell(s.body.At(i)).Set(tileSnake)
	}
	s.facing, s.turn = geom.DirectionRight, geom.DirectionRight
	s.ticks = stepTicks - 1
	s.score, s.started, s.result = 0, false, ""
	s.place(rand)
}

// steer takes an arrow pressed as the turn of the next step, unless it would turn the snake back
// into itself. The first starts the game, and the snake steps at once.
func (s *scene) steer(keys input.Set[input.Key]) {
	direction := geom.DirectionFromAxes(
		keys.Contains(input.KeyArrowLeft),
		keys.Contains(input.KeyArrowRight),
		keys.Contains(input.KeyArrowUp),
		keys.Contains(input.KeyArrowDown),
	)
	if !direction.IsCardinal() || direction == s.facing.Opposite() {
		return
	}

	s.turn = direction
	s.started = true
}

// step moves the head into the cell ahead: off the board or into the snake it crashes, onto an
// apple it grows, and anywhere else the tail follows. The cell the tail leaves in this step is free
// for the head.
func (s *scene) step(rand *random.Rand) {
	s.facing = s.turn
	head, _ := s.body.Front()
	tail, _ := s.body.Back()
	ahead := s.board.Cell(head.Add(s.facing.Offset[int]()))
	if !ahead.IsContained() || *ahead.Value() == tileSnake && ahead.Index() != tail {
		s.result = "GAME OVER"
		return
	}

	eating := *ahead.Value() == tileApple
	if !eating {
		s.board.Cell(tail).Set(tileEmpty)
		s.body.PopBack()
	}
	ahead.Set(tileSnake)
	s.body.PushFront(ahead.Index())

	if eating {
		s.score++
		s.place(rand)
	}
}

// place puts an apple on a free cell drawn from rand; on a board with none left, the game
// is won.
func (s *scene) place(rand *random.Rand) {
	free := s.board.Select(func(cell grid.Cell[tile]) bool {
		return *cell.Value() == tileEmpty
	})
	if free.IsEmpty() {
		s.result = "BOARD FULL"
		return
	}

	s.board.Cell(free.At(rand.IntN(free.Len()))).Set(tileApple)
}

// fit returns the matrix that draws the playfield in the middle of a screen of the size, at the
// largest whole zoom that shows it all, so its pixels stay square.
func (s *scene) fit(screen geom.Size[int]) geom.Matrix[float64] {
	zoom := max(1, math.Floor(field.Size().FitFactor(screen.Float())))
	corner := screen.Float().Vector().Subtract(field.Size().Vector().Multiply(zoom)).Divide(2).Round()

	return geom.TranslationMatrix(corner.XY()).Scale(zoom, zoom)
}

// at returns the transform that draws a sprite centered on the point, at twice its size so it
// fills a cell.
func (s *scene) at(point geom.Point[float64]) geom.Matrix[float64] {
	return geom.TranslationMatrix(point.XY()).Scale(cellSide/spriteSide, cellSide/spriteSide)
}

// fill draws the box of the playfield, which the matrix puts on the screen, in the color.
func (s *scene) fill(screen *engine.Screen, playfield geom.Matrix[float64], box geom.Box[float64], tint draw.Color, order int32) {
	screen.Sprite(unit, playfield.Multiply(box.Matrix()), draw.Style{Tint: tint, Order: order})
}

// banner shades the board and draws the heading over it, with the line under it.
func (s *scene) banner(screen *engine.Screen, playfield geom.Matrix[float64], heading, line string) {
	s.fill(screen, playfield, s.board.Bounds(), shade, orderShade)
	s.centered(screen, playfield, s.heading, heading, 60, white)
	s.centered(screen, playfield, s.font, line, 105, grey)
}

// centered draws the line in the font centered across the playfield, its top at y.
func (s *scene) centered(screen *engine.Screen, playfield geom.Matrix[float64], font text.Font, line string, y float64, tint draw.Color) {
	x := math.Round((field.Width() - font.Measure(line).Width) / 2)
	font.Draw(screen, line, playfield.Translate(x, y), draw.Style{Tint: tint, Order: orderText})
}
