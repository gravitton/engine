package main

import (
	"math/rand/v2"
	"slices"
	"strconv"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

const (
	stepTicks   = 10
	startLength = 3
)

var (
	boardSize   = geom.Sz(12, 7)
	boardOrigin = geom.Pt(40.0, 28.0)
	white       = draw.RGB(255, 255, 255)
	grey        = draw.RGB(150, 150, 150)
	black       = draw.RGB(0, 0, 0)
	veil        = draw.NRGBA(0, 0, 0, 190)
	frameWidth  = 2.0
)

// tile is what lies on a cell of the board.
type tile uint8

const (
	tileEmpty tile = iota
	tileSnake
	tileApple
)

// snake is the one scene of the game: a board that waits for the first arrow, plays, and stands
// frozen once the snake crashes or fills it.
type snake struct {
	sprites sprites
	heading text.Font
	font    text.Font
	source  rand.PCG

	board *grid.Grid[tile]
	// body holds the cells of the snake, its head first.
	body []grid.Index
	// facing is the direction of the last step, and turn the direction of the next.
	facing  geom.Direction
	turn    geom.Direction
	ticks   int
	score   int
	started bool
	result  string
}

// restart lays a new board: the snake in its middle, facing right, and an apple on a free cell.
func (s *snake) restart() {
	s.board = grid.NewRect[tile](boardSize, grid.RectCellScale(cellSide))
	s.board.MoveTo(boardOrigin)

	head := geom.Pt(boardSize.Width/2, boardSize.Height/2)
	s.body = s.body[:0]
	for i := range startLength {
		s.body = append(s.body, head.AddXY(-i, 0))
		s.board.Cell(s.body[i]).Set(tileSnake)
	}
	s.facing, s.turn = geom.DirectionRight, geom.DirectionRight
	s.ticks = stepTicks - 1
	s.score, s.started, s.result = 0, false, ""
	s.place()
}

func (s *snake) Tick(context *engine.Context) {
	keys := context.Input.Keys.Pressed
	switch {
	case keys.Contains(input.KeyEscape):
		context.Scenes.Pop()
		return
	case s.result != "":
		if keys.Contains(input.KeySpace) {
			s.restart()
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
		s.step()
	}
}

// steer takes an arrow pressed as the turn of the next step, unless it would turn the snake back
// into itself. The first starts the game, and the snake steps at once.
func (s *snake) steer(keys input.Set[input.Key]) {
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
func (s *snake) step() {
	s.facing = s.turn
	tail := s.body[len(s.body)-1]
	ahead := s.board.Cell(s.body[0].Add(s.facing.Offset[int]()))
	if !ahead.IsContained() || *ahead.Value() == tileSnake && ahead.Index() != tail {
		s.result = "GAME OVER"
		return
	}

	eating := *ahead.Value() == tileApple
	if !eating {
		s.board.Cell(tail).Set(tileEmpty)
		s.body = s.body[:len(s.body)-1]
	}
	ahead.Set(tileSnake)
	s.body = slices.Insert(s.body, 0, ahead.Index())

	if eating {
		s.score++
		s.place()
	}
}

// place puts an apple on a free cell drawn from the source; on a board with none left, the game
// is won.
func (s *snake) place() {
	free := s.board.Select(func(cell grid.Cell[tile]) bool {
		return *cell.Value() == tileEmpty
	})
	if free.IsEmpty() {
		s.result = "BOARD FULL"
		return
	}

	s.board.Cell(free.At(rand.New(&s.source).IntN(free.Len()))).Set(tileApple)
}

func (s *snake) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)
	playfield := fit(screen.Size())

	bounds := s.board.Bounds()
	screen.Sprite(draw.SolidSprite(geom.SzU(1)), playfield.Multiply(bounds.Grow(frameWidth).Matrix().Cast[float32]()), draw.Style{Tint: white, Order: orderBoard})
	screen.Sprite(draw.SolidSprite(geom.SzU(1)), playfield.Multiply(bounds.Matrix().Cast[float32]()), draw.Style{Tint: black, Order: orderBoard})
	for cell := range s.board.All() {
		if *cell.Value() == tileApple {
			screen.Sprite(s.sprites.apple, playfield.Multiply(at(cell.Center())), draw.Style{Order: orderApple})
		}
	}
	for i, index := range s.body {
		center := s.board.Cell(index).Center()
		if i == 0 {
			screen.Sprite(s.sprites.head, playfield.Multiply(at(center).Rotate(s.facing.Angle())), draw.Style{Order: orderSnake})
			continue
		}
		screen.Sprite(s.sprites.body, playfield.Multiply(at(center)), draw.Style{Order: orderSnake})
	}

	s.font.Draw(screen, "SCORE "+strconv.Itoa(s.score), playfield.Translate(40, 10), draw.Style{Tint: white, Order: orderText})
	switch {
	case s.result != "":
		s.banner(screen, playfield, s.result, "SPACE TO PLAY AGAIN - SCORE "+strconv.Itoa(s.score))
	case !s.started:
		s.banner(screen, playfield, "SNAKE", "ARROWS TO START")
	}
}

// banner veils the board and draws the heading over it, with the line under it.
func (s *snake) banner(screen *engine.Screen, playfield geom.Matrix[float32], heading, line string) {
	screen.Sprite(draw.SolidSprite(geom.SzU(1)), playfield.Multiply(s.board.Bounds().Matrix().Cast[float32]()), draw.Style{Tint: veil, Order: orderShade})
	centered(screen, playfield, s.heading, heading, 60, white)
	centered(screen, playfield, s.font, line, 105, grey)
}
