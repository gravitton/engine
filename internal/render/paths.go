package render

import (
	"slices"

	"github.com/gravitton/engine/draw"
)

// Paths keeps copies of the paths of one frame in paths it reuses for the next, so copying as many
// paths as a frame has held before allocates nothing. The zero value holds none.
type Paths struct {
	kept []draw.Path
}

// Copy returns a copy of the path in the next path kept, its memory the copies', which a later
// copy never writes before Reset.
func (p *Paths) Copy(path *draw.Path) draw.Path {
	p.kept = slices.Grow(p.kept, 1)[:len(p.kept)+1]
	kept := &p.kept[len(p.kept)-1]
	kept.Reset()
	kept.Path(path)

	return *kept
}

// Reset gives the paths kept back for the copies of the next frame, which write over them.
func (p *Paths) Reset() {
	p.kept = p.kept[:0]
}
