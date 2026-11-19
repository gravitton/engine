// Collide is a ball bouncing round the screen, off its edges and off boxes, and a left click puts
// another box where it is. Every tick the ball moves, and geom.Collide tells it how it overlaps
// each box: the normal pointing out of the box and how deep the ball went in. The ball is moved
// back out along the normal and its velocity mirrored across it.
package main

import (
	"image"
	"image/color"
	"log"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const (
	ballRadius    float64 = 10
	boxSide       float64 = 60
	wallThickness float64 = 100
)

func main() {
	if err := engine.Run(engine.Config{Title: "Collide"}, setup, window.New()); err != nil {
		log.Fatal(err)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	ball := geom.Circ(geom.Pt(110.0, 110.0), ballRadius)
	boxes := []geom.Box[float64]{
		geom.Bx(geom.Pt(230.0, 150.0), geom.Pt(410.0, 210.0)),
		geom.Bx(geom.Pt(110.0, 250.0), geom.Pt(170.0, 310.0)),
		geom.Bx(geom.Pt(470.0, 50.0), geom.Pt(530.0, 110.0)),
	}

	c := &court{disc: services.Textures.CreateFromImage(disc(ballRadius)), velocity: geom.Vec(5.0, 3.0), boxes: boxes}
	c.ball.Reset(ball)

	return c, nil
}

func disc(radius float64) image.Image {
	side := int(2 * radius)
	picture := image.NewAlpha(image.Rect(0, 0, side, side))
	edge := geom.Circ(geom.Pt(radius, radius), radius-0.5)
	for y := range side {
		for x := range side {
			outside := edge.DistanceTo(geom.Pt(float64(x)+0.5, float64(y)+0.5))
			picture.SetAlpha(x, y, color.Alpha{A: uint8(255 * max(0, 1-outside))})
		}
	}

	return picture
}

type court struct {
	disc     draw.Texture
	ball     engine.Interpolated[geom.Circle[float64]]
	velocity geom.Vector[float64]
	boxes    []geom.Box[float64]
}

func (c *court) Tick(context *engine.Context) {
	mouse := context.Input.Mouse
	if mouse.Buttons.Pressed.Contains(input.MouseButtonLeft) {
		c.boxes = append(c.boxes, geom.BoxFromSize(geom.SzU(boxSide)).MoveTo(mouse.Cursor))
	}

	ball := c.ball.Current().Translate(c.velocity)
	for _, edge := range c.edges(context.Screen) {
		ball = c.bounce(ball, edge)
	}
	for _, box := range c.boxes {
		ball = c.bounce(ball, box)
	}
	c.ball.Set(ball)
}

func (c *court) edges(screen geom.Size[int]) [4]geom.Box[float64] {
	width, height := float64(screen.Width), float64(screen.Height)

	return [4]geom.Box[float64]{
		geom.Bx(geom.Pt(-wallThickness, -wallThickness), geom.Pt(width+wallThickness, 0)),
		geom.Bx(geom.Pt(-wallThickness, height), geom.Pt(width+wallThickness, height+wallThickness)),
		geom.Bx(geom.Pt(-wallThickness, 0), geom.Pt(0, height)),
		geom.Bx(geom.Pt(width, 0), geom.Pt(width+wallThickness, height)),
	}
}

func (c *court) bounce(ball geom.Circle[float64], obstacle geom.Box[float64]) geom.Circle[float64] {
	contact, ok := geom.Collide[float64](ball, obstacle)
	if !ok {
		return ball
	}

	if c.velocity.Dot(contact.Normal) < 0 {
		c.velocity = c.velocity.Reflect(contact.Normal)
	}

	return ball.Translate(contact.Separation())
}

func (c *court) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(color.NRGBA{R: 24, G: 24, B: 40, A: 255})

	for _, box := range c.boxes {
		c.fill(screen, box, draw.RGB(90, 170, 250))
	}
	ball := c.ball.At(alpha, geom.Circle[float64].Lerp).Center
	transform := geom.TranslationMatrix(float32(ball.X), float32(ball.Y))
	screen.Sprite(c.disc.Sprite(), transform, draw.Style{Tint: draw.RGB(240, 130, 60)})
}

func (c *court) fill(screen *engine.Screen, box geom.Box[float64], tint draw.Tint) {
	screen.Sprite(draw.SolidSprite(geom.SzU(1)), box.Matrix().Cast[float32](), draw.Style{Tint: tint})
}
