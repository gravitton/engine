package ebitengine

import (
	"errors"
	"image"
	"image/color"
	"time"

	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// game is the ebiten.Game of a handler. With the TPS synced to the display, every Update is
// followed by one Draw, so Update runs the frame and Draw presents it.
type game struct {
	handler  driver.Handler
	last     time.Time
	input    driver.Input
	pressed  []ebiten.Key
	frame    driver.Frame
	fill     color.RGBA
	white    *ebiten.Image
	vertices []ebiten.Vertex
	options  ebiten.DrawTrianglesOptions
}

func newGame(handler driver.Handler) *game {
	return &game{
		handler: handler,
		options: ebiten.DrawTrianglesOptions{ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha},
	}
}

// Update measures the time since the previous Update on the monotonic clock, none for the first,
// samples the keys and mouse buttons held, the cursor, the wheel and whether the window is
// being closed, and runs the frame.
func (g *game) Update() error {
	now := time.Now()
	if !g.last.IsZero() {
		g.input.Elapsed = now.Sub(g.last)
	}
	g.last = now
	g.input.Keys = g.heldKeys()
	g.input.MouseButtons = g.heldMouseButtons()
	g.input.Cursor = geom.Pt(ebiten.CursorPositionF())
	g.input.Wheel = geom.Vec(ebiten.Wheel())
	g.input.Close = ebiten.IsWindowBeingClosed()

	err := g.handler.Frame(&g.input, &g.frame)
	if errors.Is(err, driver.ErrQuit) {
		return ebiten.Termination
	}

	return err
}

// Draw clears the screen itself, Ebitengine's own clear being off, so the frame's clears are the
// only pass over every pixel, and then draws the triangles. A clear's color is passed through the
// fill field, since a pointer boxes into a color.Color without the allocation the value would
// cost.
func (g *game) Draw(screen *ebiten.Image) {
	if len(g.frame.Clears) == 0 {
		screen.Clear()
	}
	for _, c := range g.frame.Clears {
		g.fill = c.Color
		screen.Fill(&g.fill)
	}

	for _, draw := range g.frame.Draws {
		g.vertices = g.appendVertices(g.vertices[:0], g.frame.Vertices[draw.Vertices.First:draw.Vertices.First+draw.Vertices.Count])
		screen.DrawTriangles(g.vertices, g.frame.Indices[draw.Indices.First:draw.Indices.First+draw.Indices.Count], g.whiteImage(), &g.options)
	}
}

// Layout is never called, Ebitengine calling LayoutF instead; it is LayoutF rounded up.
func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return geom.Sz(g.LayoutF(float64(outsideWidth), float64(outsideHeight))).Ceil().Int().XY()
}

// LayoutF makes the screen one pixel per pixel of the display, so nothing is scaled, and reports
// the size of the screen, rounded up as Ebitengine rounds it. It takes the outside size
// unrounded, which Layout cannot at a fractional scale.
func (g *game) LayoutF(outsideWidth, outsideHeight float64) (float64, float64) {
	screen := geom.Sz(outsideWidth, outsideHeight).Scale(g.deviceScaleFactor())
	g.input.Screen = screen.Ceil().Int()

	return screen.XY()
}

// heldKeys returns the keys Ebitengine reports held, through a buffer of the game so that it
// allocates nothing once it has room.
func (g *game) heldKeys() input.Set[input.Key] {
	g.pressed = inpututil.AppendPressedKeys(g.pressed[:0])

	var held input.Set[input.Key]
	for _, key := range g.pressed {
		held = held.Add(keys[key])
	}

	return held
}

// heldMouseButtons returns the mouse buttons Ebitengine reports held.
func (g *game) heldMouseButtons() input.Set[input.MouseButton] {
	var held input.Set[input.MouseButton]
	for ebitenButton, button := range mouseButtons {
		if ebiten.IsMouseButtonPressed(ebitenButton) {
			held = held.Add(button)
		}
	}

	return held
}

// appendVertices appends the vertices as Ebitengine takes them, every one sampling the middle of
// the white image, to dst and returns the extended slice.
func (g *game) appendVertices(dst []ebiten.Vertex, vertices []driver.Vertex) []ebiten.Vertex {
	for _, v := range vertices {
		dst = append(dst, ebiten.Vertex{
			DstX:   v.Position.X,
			DstY:   v.Position.Y,
			SrcX:   1.5,
			SrcY:   1.5,
			ColorR: float32(v.Color.R) / 255,
			ColorG: float32(v.Color.G) / 255,
			ColorB: float32(v.Color.B) / 255,
			ColorA: float32(v.Color.A) / 255,
		})
	}

	return dst
}

// whiteImage returns the plain white source of every draw, made on its first use, when the
// graphics are ready. Its texels are sampled at its middle, away from the edges a filter would
// blend.
func (g *game) whiteImage() *ebiten.Image {
	if g.white == nil {
		g.white = ebiten.NewImageWithOptions(image.Rect(0, 0, 3, 3), &ebiten.NewImageOptions{Unmanaged: true})
		g.white.Fill(image.White)
	}

	return g.white
}

// deviceScaleFactor returns the scale of the monitor of the window, or 1 when there is none.
func (g *game) deviceScaleFactor() float64 {
	monitor := ebiten.Monitor()
	if monitor == nil {
		return 1
	}

	return monitor.DeviceScaleFactor()
}
