package main

import (
	"strings"

	"github.com/gravitton/engine"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

// The tiles of a level.
const (
	// tileAir is a tile a body moves through.
	tileAir tile = iota
	// tileGround is a solid tile, which a body stands on and stops at.
	tileGround
	// tileSpike is a tile a body moves through, which hurts the hero that touches its spikes.
	tileSpike
)

// spikeInset is how far the spikes of a tile lie within it, from its sides and its top.
var spikeInset = geom.Pad(3.0, 3, 8, 0)

// tile is what a cell of a level holds.
type tile uint8

// level is a cave: its tiles, a grid of cells a tile in size, and where the bodies of a run start
// in it, each the point of the ground a body stands on.
type level struct {
	tiles  *grid.Grid[tile]
	start  geom.Point[float64]
	flag   geom.Point[float64]
	coins  []geom.Point[float64]
	slimes []geom.Point[float64]
}

// loadLevel returns the level drawn in the text of the file, a rune a cell: # is ground, ^ spikes,
// o a coin, E a slime, P where the hero starts, F the flag that ends the level, and a space or the
// end of a row air, a row ending in a newline or a carriage return and a newline. It returns an
// error for a rune it does not know, and for a level of no start or no flag.
func loadLevel(_ *engine.Assets, _ string, data []byte) (level, error) {
	rows := strings.Split(strings.TrimRight(string(data), "\r\n"), "\n")
	for i, row := range rows {
		rows[i] = strings.TrimSuffix(row, "\r")
	}
	width := 0
	for _, row := range rows {
		width = max(width, len(row))
	}

	l := level{tiles: grid.NewRect[tile](geom.Sz(width, len(rows)), geom.SzU(float64(tileSize)))}
	started, flagged := false, false
	for y, row := range rows {
		for x, symbol := range row {
			cell := l.tiles.Cell(geom.Pt(x, y))
			foot := cell.Bounds().Anchor(geom.Bottom)
			switch symbol {
			case ' ':
			case '#':
				cell.Set(tileGround)
			case '^':
				cell.Set(tileSpike)
			case 'o':
				l.coins = append(l.coins, foot)
			case 'E':
				l.slimes = append(l.slimes, foot)
			case 'P':
				l.start, started = foot, true
			case 'F':
				l.flag, flagged = foot, true
			default:
				return level{}, errors.New("platformer: unknown tile").WithField("name", string(symbol))
			}
		}
	}
	if !started || !flagged {
		return level{}, errors.New("platformer: a level of no start or no flag")
	}

	return l, nil
}

// bounds returns the box of the level, in pixels.
//
//engine:simulation
func (l level) bounds() geom.Box[float64] {
	return l.tiles.Bounds()
}

// flagAt returns the center of the cell the flag stands in.
//
//engine:simulation
func (l level) flagAt() geom.Point[float64] {
	return l.flag.AddXY(0, -tileSize/2)
}

// goal returns where the hero ends the level: the column of the flag at any height, so a hero who
// jumps over the flag still reaches it.
//
//engine:simulation
func (l level) goal() geom.Box[float64] {
	flag := l.tiles.CellAt(l.flagAt()).Bounds()

	return geom.Bx(geom.Pt(flag.Min.X, l.bounds().Min.Y), flag.Max)
}

// isSolid reports whether the cell at the index is ground; no cell outside the level is.
//
//engine:simulation
func (l level) isSolid(index grid.Index) bool {
	cell := l.tiles.Cell(index)

	return cell.IsContained() && *cell.Value() == tileGround
}

// isSolidAt reports whether the point lies in a cell of ground.
//
//engine:simulation
func (l level) isSolidAt(point geom.Point[float64]) bool {
	return l.isSolid(l.tiles.IndexAt(point))
}

// move moves the body by its velocity, across and then down, each stopped at the ground it runs
// into and at the sides of the level, and tells the body whether it was blocked across and whether
// it stands on ground. One axis is moved at a time, so the ground a body is pushed out of is
// always the ground it moved into, and the seam between two tiles of a floor stops nothing.
//
//engine:simulation
func (l level) move(b *body) {
	b.at.X += b.velocity.X
	b.blocked = l.clamp(b)
	for index := range l.tiles.CoverBoxSeq(b.box()) {
		ground, overlapped := l.overlap(b, index)
		if !overlapped {
			continue
		}

		b.blocked = true
		if b.velocity.X > 0 {
			b.at.X = ground.Min.X - b.size.Width
			continue
		}
		b.at.X = ground.Max.X
	}
	if b.blocked {
		b.velocity.X = 0
	}

	b.at.Y += b.velocity.Y
	b.grounded = false
	stopped := false
	for index := range l.tiles.CoverBoxSeq(b.box()) {
		ground, overlapped := l.overlap(b, index)
		if !overlapped {
			continue
		}

		stopped = true
		if b.velocity.Y > 0 {
			b.at.Y = ground.Min.Y - b.size.Height
			b.grounded = true
			continue
		}
		b.at.Y = ground.Max.Y
	}
	if stopped {
		b.velocity.Y = 0
	}

	b.shown.Set(b.at)
}

// clamp keeps the body between the sides of the level, and reports whether it moved it.
//
//engine:simulation
func (l level) clamp(b *body) bool {
	bounds := l.bounds()
	clamped := min(max(b.at.X, bounds.Min.X), bounds.Max.X-b.size.Width)
	if clamped == b.at.X {
		return false
	}

	b.at.X = clamped

	return true
}

// overlap returns the box of the cell at the index where it is ground the body overlaps, and false
// for any other cell and for ground the body only touches.
//
//engine:simulation
func (l level) overlap(b *body, index grid.Index) (geom.Box[float64], bool) {
	if !l.isSolid(index) {
		return geom.Box[float64]{}, false
	}

	ground := l.tiles.Cell(index).Bounds()

	return ground, l.shares(b.box(), ground)
}

// shares reports whether the boxes share an area, more than the side or the corner two boxes that
// only touch do.
//
//engine:simulation
func (l level) shares(a, b geom.Box[float64]) bool {
	shared, ok := a.ClipBox(b)

	return ok && shared.Width() > 0 && shared.Height() > 0
}

// spikes reports whether the box reaches into the spikes of a tile.
//
//engine:simulation
func (l level) spikes(box geom.Box[float64]) bool {
	for index := range l.tiles.CoverBoxSeq(box) {
		cell := l.tiles.Cell(index)
		if !cell.IsContained() || *cell.Value() != tileSpike {
			continue
		}

		if l.shares(box, cell.Bounds().Inset(spikeInset)) {
			return true
		}
	}

	return false
}
