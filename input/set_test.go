package input_test

import (
	"strconv"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestSetOf(t *testing.T) {
	t.Run("holds the given elements, with any repeats", func(t *testing.T) {
		assert.Equal(t, input.SetOf(input.KeyB, input.KeyA, input.KeyB), input.SetOf(input.KeyA).Add(input.KeyB))
	})
	t.Run("is empty for none", func(t *testing.T) {
		assert.Equal(t, input.SetOf[input.Key](), input.Set[input.Key]{})
	})
}

func TestSet_Add(t *testing.T) {
	t.Run("adds the element", func(t *testing.T) {
		assert.True(t, input.Set[input.Key]{}.Add(input.KeySpace).Contains(input.KeySpace))
	})
	t.Run("adds an element to every word", func(t *testing.T) {
		for _, key := range []input.Key{63, 64, 127, 128, 255} {
			assert.True(t, input.Set[input.Key]{}.Add(key).Contains(key))
		}
	})
	t.Run("leaves the receiver as it was", func(t *testing.T) {
		empty := input.Set[input.Key]{}
		_ = empty.Add(input.KeySpace)

		assert.Equal(t, empty, input.Set[input.Key]{})
	})
	t.Run("changes nothing for an element held", func(t *testing.T) {
		set := input.SetOf(input.KeyA)

		assert.Equal(t, set.Add(input.KeyA), set)
	})
	t.Run("changes nothing for none", func(t *testing.T) {
		assert.Equal(t, input.Set[input.Key]{}.Add(input.KeyNone), input.Set[input.Key]{})
	})
}

func TestSet_Union(t *testing.T) {
	t.Run("holds the elements of either set", func(t *testing.T) {
		union := input.SetOf(input.KeyA, input.KeyB).Union(input.SetOf(input.KeyB, 200))

		assert.Equal(t, union, input.SetOf(input.KeyA, input.KeyB, 200))
	})
	t.Run("is the same either way", func(t *testing.T) {
		a, b := input.SetOf(input.KeyA, 70), input.SetOf(input.KeyZ, 200)

		assert.Equal(t, a.Union(b), b.Union(a))
	})
}

func TestSet_Difference(t *testing.T) {
	t.Run("holds the elements of this set alone", func(t *testing.T) {
		difference := input.SetOf(input.KeyA, input.KeyB, 200).Difference(input.SetOf(input.KeyB, input.KeyC))

		assert.Equal(t, difference, input.SetOf(input.KeyA, 200))
	})
	t.Run("undoes a union with a set it shares nothing with", func(t *testing.T) {
		a, b := input.SetOf(input.KeyA, 70), input.SetOf(input.KeyZ, 200)

		assert.Equal(t, a.Union(b).Difference(b), a)
	})
}

func TestSet_Contains(t *testing.T) {
	t.Run("is true for an element held", func(t *testing.T) {
		assert.True(t, input.SetOf(input.KeyA, 200).Contains(200))
	})
	t.Run("is false for any other", func(t *testing.T) {
		assert.False(t, input.SetOf(input.KeyA, 200).Contains(input.KeyB))
	})
	t.Run("is false for none", func(t *testing.T) {
		assert.False(t, input.SetOf(input.KeyA).Contains(input.KeyNone))
	})
}

func TestSet_ContainsAny(t *testing.T) {
	set := input.SetOf(input.KeyA, 200)
	t.Run("is true for elements one of which is held", func(t *testing.T) {
		assert.True(t, set.ContainsAny(input.KeyB, 200))
	})
	t.Run("is false for elements none of which is", func(t *testing.T) {
		assert.False(t, set.ContainsAny(input.KeyB, input.KeyC))
	})
	t.Run("is false for no elements", func(t *testing.T) {
		assert.False(t, set.ContainsAny())
	})
	t.Run("agrees with Contains for one element", func(t *testing.T) {
		for _, key := range []input.Key{input.KeyNone, input.KeyA, input.KeyB, 200} {
			assert.Equal(t, set.ContainsAny(key), set.Contains(key), key.String()+": ")
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		assert.Allocates(t, func() {
			containsSink = set.ContainsAny(input.KeyB, input.KeyC, 200)
		}, 0)
	})
}

func TestSet_Sign(t *testing.T) {
	cases := []struct {
		name string
		set  input.Set[input.Key]
		sign float64
	}{
		{"is zero while neither is in the set", input.SetOf(input.KeyA), 0},
		{"is minus one while the negative alone is", input.SetOf(input.KeyArrowLeft, input.KeyA), -1},
		{"is one while the positive alone is", input.SetOf(input.KeyArrowRight), 1},
		{"is zero while both are", input.SetOf(input.KeyArrowLeft, input.KeyArrowRight), 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.set.Sign(input.KeyArrowLeft, input.KeyArrowRight), c.sign)
			assert.Equal(t, c.set.Sign(input.KeyArrowRight, input.KeyArrowLeft), -c.sign)
		})
	}
}

func TestSet_Direction(t *testing.T) {
	arrows := []input.Key{input.KeyArrowLeft, input.KeyArrowRight, input.KeyArrowUp, input.KeyArrowDown}
	cases := []struct {
		name      string
		set       input.Set[input.Key]
		direction geom.Direction
	}{
		{"is none while none is in the set", input.SetOf(input.KeyA), geom.DirectionNone},
		{"is the direction of one", input.SetOf(input.KeyArrowUp), geom.DirectionUp},
		{"is the diagonal of two across", input.SetOf(input.KeyArrowLeft, input.KeyArrowDown), geom.DirectionDownLeft},
		{"cancels two opposite", input.SetOf(input.KeyArrowLeft, input.KeyArrowRight), geom.DirectionNone},
		{"keeps what is left of three", input.SetOf(input.KeyArrowLeft, input.KeyArrowRight, input.KeyArrowDown), geom.DirectionDown},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.set.Direction(arrows[0], arrows[1], arrows[2], arrows[3]), c.direction)
		})
	}
	t.Run("agrees with the signs of its axes for every arrows in the set", func(t *testing.T) {
		for mask := range 16 {
			var set input.Set[input.Key]
			for i, arrow := range arrows {
				if mask&(1<<i) != 0 {
					set = set.Add(arrow)
				}
			}
			offset := geom.Vec(set.Sign(arrows[0], arrows[1]), set.Sign(arrows[2], arrows[3]))
			assert.Equal(t, set.Direction(arrows[0], arrows[1], arrows[2], arrows[3]).Offset[float64](), offset, strconv.Itoa(mask)+": ")
		}
	})
}

func TestSet_IsEmpty(t *testing.T) {
	t.Run("is true for the zero set", func(t *testing.T) {
		assert.True(t, input.Set[input.Key]{}.IsEmpty())
	})
	t.Run("is true for a set of the none alone", func(t *testing.T) {
		assert.True(t, input.SetOf(input.KeyNone).IsEmpty())
	})
	t.Run("is false for a set of any element", func(t *testing.T) {
		for _, key := range input.Keys() {
			assert.False(t, input.SetOf(key).IsEmpty(), key.String()+": ")
		}
	})
	t.Run("is true once every element is taken away", func(t *testing.T) {
		set := input.SetOf(input.KeyA, input.KeyNumpadEqual)

		assert.True(t, set.Difference(set).IsEmpty())
	})
}

// containsSink keeps the result of a run measured for its allocations.
var containsSink bool
