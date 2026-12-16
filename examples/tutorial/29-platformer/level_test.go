package main

import (
	"io/fs"
	"strconv"
	"testing"

	"github.com/gravitton/assert"
	geom "github.com/gravitton/geometry"
)

// jumpReach is how many columns across a jump carries the hero while it rises to a ledge.
const jumpReach = 3

func TestLoadLevel(t *testing.T) {
	t.Run("reads the tiles and where the bodies start, each on the ground of its cell", func(t *testing.T) {
		l := parsed(t, " P oE^F\n#######\n")

		assert.Equal(t, l.tiles.Size(), geom.Sz(7, 2))
		assert.Equal(t, l.flag, geom.Pt(104.0, 16))
		assert.Equal(t, l.start, geom.Pt(24.0, 16))
		assert.Equal(t, l.coins, []geom.Point[float64]{geom.Pt(56.0, 16)})
		assert.Equal(t, l.slimes, []geom.Point[float64]{geom.Pt(72.0, 16)})
		assert.Equal(t, *l.tiles.Cell(geom.Pt(5, 0)).Value(), tileSpike)
		assert.True(t, l.isSolid(geom.Pt(0, 1)))
		assert.False(t, l.isSolid(geom.Pt(0, 0)))
	})
	t.Run("reads a level whose rows end in a carriage return and a newline", func(t *testing.T) {
		l := parsed(t, "P F\r\n###\r\n")

		assert.Equal(t, l.tiles.Size(), geom.Sz(3, 2))
		assert.True(t, l.isSolid(geom.Pt(2, 1)))
	})
	t.Run("takes the end of a short row for air", func(t *testing.T) {
		l := parsed(t, "P  F\n#\n")

		assert.Equal(t, l.tiles.Size(), geom.Sz(4, 2))
		assert.False(t, l.isSolid(geom.Pt(3, 1)))
	})
	t.Run("refuses a rune it does not know", func(t *testing.T) {
		_, err := loadLevel(nil, "level.txt", []byte("P F?\n"))

		assert.ErrorContains(t, err, "platformer: unknown tile")
	})
	t.Run("refuses a level of no start or no flag", func(t *testing.T) {
		for _, text := range []string{"  F\n###\n", " P \n###\n"} {
			_, err := loadLevel(nil, "level.txt", []byte(text))

			assert.ErrorContains(t, err, "platformer: a level of no start or no flag")
		}
	})
	t.Run("reads every level of the game", func(t *testing.T) {
		for number := range levelCount {
			data, err := fs.ReadFile(files(), "level-"+strconv.Itoa(number+1)+".txt")
			assert.NoError(t, err)

			_, err = loadLevel(nil, "level.txt", data)
			assert.NoError(t, err)
		}
	})
}

func TestLevel_Ledges(t *testing.T) {
	for number := range levelCount {
		name := "level-" + strconv.Itoa(number+1) + ".txt"
		t.Run("keeps every ledge of "+name+" within a jump of a lower one beside it", func(t *testing.T) {
			data, err := fs.ReadFile(files(), name)
			assert.NoError(t, err)
			ledges := ledgesOf(parsed(t, string(data)))

			for _, high := range ledges {
				assert.True(t, high.isFloor(ledges) || high.isReachable(ledges), "a ledge out of reach, "+high.String()+": ")
			}
		})
	}
}

func TestLevel_Goal(t *testing.T) {
	l := parsed(t, "   \nP F\n###\n")

	assert.Equal(t, l.goal(), geom.Bx(geom.Pt(32.0, 0), geom.Pt(48.0, 32)))
}

func TestLevel_IsSolid(t *testing.T) {
	t.Run("is ground alone, no cell outside the level", func(t *testing.T) {
		l := parsed(t, "P^F\n###\n")

		assert.False(t, l.isSolid(geom.Pt(1, 0)))
		assert.True(t, l.isSolid(geom.Pt(1, 1)))
		assert.False(t, l.isSolid(geom.Pt(-1, 1)))
		assert.False(t, l.isSolid(geom.Pt(1, 2)))
	})
	t.Run("is the ground of the cell a point lies in", func(t *testing.T) {
		l := parsed(t, "P F\n###\n")

		assert.True(t, l.isSolidAt(geom.Pt(40.0, 20)))
		assert.False(t, l.isSolidAt(geom.Pt(40.0, 12)))
	})
}

func TestLevel_Move(t *testing.T) {
	t.Run("stands a falling body on the ground", func(t *testing.T) {
		l := parsed(t, "P   F\n     \n#####\n")
		b := bodyOn(geom.Pt(24.0, 16), heroSize)

		for range 4 {
			b.velocity = geom.Vec(0.0, terminal)
			l.move(&b)
		}
		assert.Equal(t, b.at.Y, 32-heroSize.Height)
		assert.True(t, b.grounded)
		assert.Equal(t, b.velocity.Y, 0.0)
	})
	t.Run("runs along the ground across the seams of its tiles", func(t *testing.T) {
		l := parsed(t, "P   F\n#####\n")
		b := bodyOn(geom.Pt(10.0, 16), heroSize)

		for range 20 {
			b.velocity = geom.Vec(runSpeed, gravity)
			l.move(&b)
			assert.True(t, b.grounded)
			assert.False(t, b.blocked)
		}
		assert.EqualDelta(t, b.at.X, 5+20*runSpeed, 1e-9)
	})
	t.Run("stops a body at a wall, which blocks it", func(t *testing.T) {
		l := parsed(t, "P #F\n####\n")
		b := bodyOn(geom.Pt(26.0, 16), heroSize)
		b.velocity = geom.Vec(runSpeed, 0)

		l.move(&b)
		assert.Equal(t, b.at.X, 32-heroSize.Width)
		assert.True(t, b.blocked)
		assert.Equal(t, b.velocity.X, 0.0)
	})
	t.Run("stops a body rising into the ground above it", func(t *testing.T) {
		l := parsed(t, "####\nP  F\n####\n")
		b := bodyOn(geom.Pt(24.0, 32), heroSize)
		b.velocity = geom.Vec(0.0, -jumpSpeed)

		l.move(&b)
		assert.Equal(t, b.at.Y, 16.0)
		assert.Equal(t, b.velocity.Y, 0.0)
		assert.False(t, b.grounded)
	})
	t.Run("keeps a body within the sides of the level", func(t *testing.T) {
		l := parsed(t, "P F\n###\n")
		b := bodyOn(geom.Pt(6.0, 16), heroSize)
		b.velocity = geom.Vec(-runSpeed, 0)

		l.move(&b)
		assert.Equal(t, b.at.X, 0.0)
		assert.True(t, b.blocked)
	})
	t.Run("lets a body fall through a pit and out of the level", func(t *testing.T) {
		l := parsed(t, "P F\n# #\n")
		b := bodyOn(geom.Pt(24.0, 16), heroSize)

		for range 20 {
			b.velocity.Y = min(b.velocity.Y+gravity, terminal)
			l.move(&b)
		}
		assert.Greater(t, b.at.Y, l.bounds().Max.Y)
		assert.False(t, b.grounded)
	})
}

func TestLevel_Spikes(t *testing.T) {
	l := parsed(t, "P^F\n###\n")
	cases := []struct {
		name   string
		foot   geom.Point[float64]
		inside bool
	}{
		{"on the spikes", geom.Pt(24.0, 16), true},
		{"beside them", geom.Pt(8.0, 16), false},
		{"above them", geom.Pt(24.0, 4), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b := bodyOn(c.foot, heroSize)

			assert.Equal(t, l.spikes(b.box()), c.inside)
		})
	}
}

// parsed returns the level of the text, failing the test where it holds none.
func parsed(t *testing.T, text string) level {
	t.Helper()
	l, err := loadLevel(nil, "level.txt", []byte(text))
	assert.NoError(t, err)

	return l
}

// ledge is a run of ground along a row, from its left column to its right one, with air above it.
type ledge struct {
	row   int
	left  int
	right int
}

// isFloor reports whether no other of the ledges lies lower: the ground the hero starts from.
func (l ledge) isFloor(ledges []ledge) bool {
	for _, other := range ledges {
		if other.row > l.row {
			return false
		}
	}

	return true
}

// isReachable reports whether a jump from a lower ledge within the reach of a jump across lands
// the hero on the ledge.
func (l ledge) isReachable(ledges []ledge) bool {
	for _, low := range ledges {
		lower := low.row > l.row && float64((low.row-l.row)*tileSize) <= rise()
		near := low.left <= l.right+jumpReach && low.right >= l.left-jumpReach
		if lower && near {
			return true
		}
	}

	return false
}

// String returns the ledge as its row and its columns.
func (l ledge) String() string {
	return "row " + strconv.Itoa(l.row) + " columns " + strconv.Itoa(l.left) + " to " + strconv.Itoa(l.right)
}

// ledgesOf returns the ledges of the level: each run of ground along a row with air above it.
func ledgesOf(l level) []ledge {
	var ledges []ledge
	size := l.tiles.Size()
	for y := range size.Height {
		for x := range size.Width {
			if !l.isSolid(geom.Pt(x, y)) || l.isSolid(geom.Pt(x, y-1)) {
				continue
			}
			if last := len(ledges) - 1; last >= 0 && ledges[last].row == y && ledges[last].right == x-1 {
				ledges[last].right = x
				continue
			}
			ledges = append(ledges, ledge{row: y, left: x, right: x})
		}
	}

	return ledges
}

// rise returns how high the feet of the hero rise in a jump held to its top.
func rise() float64 {
	height := 0.0
	for velocity := -jumpSpeed + gravity; velocity < 0; velocity += gravity {
		height -= velocity
	}

	return height
}
