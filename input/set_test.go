package input_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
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
