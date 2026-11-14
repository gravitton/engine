package render

import (
	"image/color"

	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

// List is what a game records in one display frame: clears of the screen and sprites.
type List struct {
	clears   []driver.Clear
	commands []command
	screen   geom.Size[int]
	layer    uint32
}

// Screen returns the size of the screen in pixels, the space a transform maps into.
func (l *List) Screen() geom.Size[int] {
	return l.screen
}

// Raise starts a new layer: every sprite recorded after it draws above every sprite recorded
// before it, whatever their orders.
func (l *List) Raise() {
	l.layer++
}

// Clear records a fill of the screen with the color, which lands before anything is drawn this
// frame. Of several clears, the last one recorded shows.
func (l *List) Clear(c color.NRGBA) {
	l.clears = append(l.clears, driver.Clear{Color: premultiplied(c)})
}

// Sprite records a draw of the sprite, mapped onto the screen by the transform.
func (l *List) Sprite(sprite Sprite, transform geom.Matrix[float32], style Style) {
	l.commands = append(l.commands, command{sprite: sprite, transform: transform, style: style, layer: l.layer})
}

func (l *List) reset() {
	l.clears = l.clears[:0]
	l.commands = l.commands[:0]
	l.layer = 0
}
