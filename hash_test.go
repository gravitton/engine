package engine_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/snapshot"
)

func TestHash(t *testing.T) {
	t.Run("is the same for equal state", func(t *testing.T) {
		first, second := &tracked{count: 3}, &tracked{count: 3}

		assert.Equal(t, engine.Hash(first.Snapshot), engine.Hash(second.Snapshot))
	})
	t.Run("differs for the same values passed in another order", func(t *testing.T) {
		first, second := int64(1), int64(2)
		hash := func(values ...*int64) uint64 {
			return engine.Hash(func(visit func(pointer any)) {
				for _, value := range values {
					visit(value)
				}
			})
		}

		assert.NotEqual(t, hash(&first, &second), hash(&second, &first))
	})
	t.Run("differs for other state", func(t *testing.T) {
		assert.NotEqual(t, engine.Hash((&tracked{count: 3}).Snapshot), engine.Hash((&tracked{count: 4}).Snapshot))
	})
	t.Run("tells a negative zero from a zero", func(t *testing.T) {
		zero, negative := 0.0, math.Copysign(0, -1)
		hash := func(value *float64) uint64 {
			return engine.Hash(func(visit func(pointer any)) {
				visit(value)
			})
		}

		assert.NotEqual(t, hash(&zero), hash(&negative))
	})
	t.Run("is the sum of a stream that visits the same values", func(t *testing.T) {
		value := &tracked{count: 7}
		var stream snapshot.Stream
		value.Snapshot(stream.Visit)

		assert.Equal(t, engine.Hash(value.Snapshot), stream.Sum())
	})
	t.Run("panics with snapshot.ErrNotPlain for a value that is no plain data", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			engine.Hash(func(visit func(pointer any)) {
				visit(&map[int]int{})
			})
		}, snapshot.ErrNotPlain)
	})
	t.Run("allocates the stream and its visitor", func(t *testing.T) {
		value := &tracked{count: 7}

		assert.Allocates(t, func() {
			hashSink = engine.Hash(value.Snapshot)
		}, 2)
	})
}

func ExampleHash() {
	count := int64(3)
	hash := engine.Hash(func(visit func(pointer any)) {
		visit(&count)
	})
	fmt.Println(hash == engine.Hash(func(visit func(pointer any)) {
		visit(&count)
	}))
	// Output: true
}

var hashSink uint64
