package drivertest

import (
	"fmt"
	"image/color"

	"github.com/gravitton/engine/driver"
)

// tolerance is the largest difference of a channel from what the contract says that passes.
const tolerance = 2

// pixels checks the capture of a case, keeping every pixel that is not what the contract says.
type pixels struct {
	capture  driver.Capture
	failures []string
}

// expect checks that the pixel of the capture is the color, its alpha aside.
func (p *pixels) expect(what string, x, y int, expected color.RGBA) {
	actual := p.at(x, y)
	if !p.near(actual.R, expected.R) || !p.near(actual.G, expected.G) || !p.near(actual.B, expected.B) {
		p.failures = append(p.failures, fmt.Sprintf("%s: the pixel (%d, %d) is %v, not the color of %v", what, x, y, actual, expected))
	}
}

// expectLast checks that the bottom-right pixel of the capture is the color, its alpha aside.
func (p *pixels) expectLast(what string, expected color.RGBA) {
	p.expect(what, p.capture.Size.Width-1, p.capture.Size.Height-1, expected)
}

// at returns the pixel of the capture.
func (p *pixels) at(x, y int) color.RGBA {
	i := 4 * (y*p.capture.Size.Width + x)

	return color.RGBA{R: p.capture.Pixels[i], G: p.capture.Pixels[i+1], B: p.capture.Pixels[i+2], A: p.capture.Pixels[i+3]}
}

// near reports whether the channels are within the tolerance.
func (p *pixels) near(a, b uint8) bool {
	return max(a, b)-min(a, b) <= tolerance
}
