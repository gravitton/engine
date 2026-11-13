package render

import (
	"image/color"

	"github.com/gravitton/engine/driver"
)

// List is the clears of the screen recorded in one display frame, in the order recorded.
type List struct {
	clears []driver.Clear
}

// Clear records a fill of the screen with the color. Of several clears, the last one recorded
// shows.
func (l *List) Clear(c color.NRGBA) {
	l.clears = append(l.clears, driver.Clear{Color: premultiplied(c)})
}

func (l *List) reset() {
	l.clears = l.clears[:0]
}
