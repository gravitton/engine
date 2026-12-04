// Collide is a ball bouncing round the screen, off its edges and off boxes, and a left click puts
// another box where it is.
package main

import (
	"bytes"
	_ "embed"
	"image/png"
	"log/slog"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

//go:embed assets/ball.png
var ballPNG []byte

const (
	ballRadius    float64 = 10
	boxSide       float64 = 60
	wallThickness float64 = 100
)

var (
	background = draw.RGB(24, 24, 40)
	orange     = draw.RGB(240, 130, 60)
	blue       = draw.RGB(90, 170, 250)
	unit       = draw.SolidSprite(geom.SzU(1))
)

func main() {
	if err := engine.Run(engine.Config{Title: "Collide"}, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	ball := geom.Circ(geom.Pt(110.0, 110.0), ballRadius)
	boxes := []geom.Box[float64]{
		geom.Bx(geom.Pt(230.0, 150.0), geom.Pt(410.0, 210.0)),
		geom.Bx(geom.Pt(110.0, 250.0), geom.Pt(170.0, 310.0)),
		geom.Bx(geom.Pt(470.0, 50.0), geom.Pt(530.0, 110.0)),
	}

	picture, err := png.Decode(bytes.NewReader(ballPNG))
	if err != nil {
		return nil, err
	}

	s := &scene{disc: services.Textures.CreateFromImage(picture), velocity: geom.Vec(5.0, 3.0), boxes: boxes}
	s.ball.Reset(ball)

	return s, nil
}

type scene struct {
	disc     draw.Texture
	ball     engine.Interpolated[geom.Circle[float64]]
	velocity geom.Vector[float64]
	boxes    []geom.Box[float64]
}

func (s *scene) Tick(context *engine.Context) {
	mouse := context.Input.Mouse
	if mouse.Buttons.Pressed.Contains(input.MouseButtonLeft) {
		s.boxes = append(s.boxes, geom.BoxFromSize(geom.SzU(boxSide)).MoveTo(mouse.Cursor))
	}

	ball := s.ball.Current().Translate(s.velocity)
	for _, edge := range s.edges(context.Screen) {
		ball = s.bounce(ball, edge)
	}
	for _, box := range s.boxes {
		ball = s.bounce(ball, box)
	}
	s.ball.Set(ball)
}

func (s *scene) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(background)

	for _, box := range s.boxes {
		screen.Sprite(unit, box.Matrix(), draw.Style{Tint: blue})
	}
	ball := s.ball.At(alpha, geom.Circle[float64].Lerp).Center
	screen.Sprite(s.disc.Sprite(), geom.TranslationMatrix(ball.XY()), draw.Style{Tint: orange})
}

func (s *scene) edges(screen geom.Size[int]) [4]geom.Box[float64] {
	width, height := float64(screen.Width), float64(screen.Height)

	return [4]geom.Box[float64]{
		geom.Bx(geom.Pt(-wallThickness, -wallThickness), geom.Pt(width+wallThickness, 0)),
		geom.Bx(geom.Pt(-wallThickness, height), geom.Pt(width+wallThickness, height+wallThickness)),
		geom.Bx(geom.Pt(-wallThickness, 0), geom.Pt(0, height)),
		geom.Bx(geom.Pt(width, 0), geom.Pt(width+wallThickness, height)),
	}
}

func (s *scene) bounce(ball geom.Circle[float64], obstacle geom.Box[float64]) geom.Circle[float64] {
	contact, ok := geom.Collide[float64](ball, obstacle)
	if !ok {
		return ball
	}

	if s.velocity.Dot(contact.Normal) < 0 {
		s.velocity = s.velocity.Reflect(contact.Normal)
	}

	return ball.Translate(contact.Separation())
}
