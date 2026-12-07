package snapshot_test

import (
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/internal/errorstest"
	"github.com/gravitton/engine/snapshot"
)

func TestCaptureTo(t *testing.T) {
	t.Run("captures the values visited, to be restored in the order captured", func(t *testing.T) {
		count, at := state{Count: 3, Speed: 1.5, flag: true, Cells: [3]int16{1, 2, 3}}, kinds{Int8: -8, Complex64: complex(1, 2)}
		var capture snapshot.Capture
		captured := snapshot.CaptureTo(&capture)
		captured.Value(&count)
		captured.Value(&at)

		var restoredCount state
		var restoredAt kinds
		restored := snapshot.RestoreFrom(&capture)
		restored.Value(&restoredCount)
		restored.Value(&restoredAt)
		assert.NoError(t, restored.Err())
		assert.Equal(t, restoredCount, count)
		assert.Equal(t, restoredAt, at)
	})
	t.Run("empties the capture first", func(t *testing.T) {
		first, second := int32(1), int64(2)
		var capture snapshot.Capture
		captured := snapshot.CaptureTo(&capture)
		captured.Value(&first)
		captured = snapshot.CaptureTo(&capture)
		captured.Value(&second)

		var restoredSecond int64
		restored := snapshot.RestoreFrom(&capture)
		restored.Value(&restoredSecond)
		assert.NoError(t, restored.Err())
		assert.Equal(t, restoredSecond, second)
	})
	t.Run("allocates nothing once the capture has room", func(t *testing.T) {
		value := state{Count: 1}
		var capture snapshot.Capture
		captured := snapshot.CaptureTo(&capture)
		captured.Value(&value)
		assert.Allocates(t, func() {
			captured := snapshot.CaptureTo(&capture)
			captured.Value(&value)
			errSink = captured.Err()
		}, 0)
	})
}

func TestRestoreFrom(t *testing.T) {
	t.Run("puts back what the values held when captured", func(t *testing.T) {
		value := state{Count: 3, Speed: math.Copysign(0, -1), Cells: [3]int16{4, 5, 6}}
		capture := captureOf(value)

		value = state{Count: 9, Speed: 2, flag: true}
		restored := snapshot.RestoreFrom(&capture)
		restored.Value(&value)
		assert.NoError(t, restored.Err())
		assert.Equal(t, math.Float64bits(value.Speed), math.Float64bits(math.Copysign(0, -1)))
		assert.Equal(t, value, state{Count: 3, Speed: math.Copysign(0, -1), Cells: [3]int16{4, 5, 6}})
	})
	t.Run("restores a capture any number of times", func(t *testing.T) {
		capture := captureOf(int64(7))
		for range 2 {
			value := int64(0)
			restored := snapshot.RestoreFrom(&capture)
			restored.Value(&value)
			assert.Equal(t, value, int64(7))
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		value := state{Count: 1}
		capture := captureOf(value)
		assert.Allocates(t, func() {
			restored := snapshot.RestoreFrom(&capture)
			restored.Value(&value)
			errSink = restored.Err()
		}, 0)
	})
}

func TestStream_Value(t *testing.T) {
	t.Run("hashes every kind of plain data, by each of its fields", func(t *testing.T) {
		base := kinds{true, -1, 2, -3, 4, -5, 6, 7, 8, 9, 10, 1.5, 2.5, complex(1, 2), complex(3, 4)}
		changed := []kinds{base, base, base, base}
		changed[0].Bool = false
		changed[1].Int16 = 0
		changed[2].Float32 = 0
		changed[3].Complex128 = complex(3, 5)

		for _, other := range changed {
			assert.NotEqual(t, sum(other), sum(base))
		}
	})
	t.Run("hashes nothing of an empty value", func(t *testing.T) {
		var empty struct{}
		var stream, untouched snapshot.Stream

		stream.Value(&empty)
		assert.Equal(t, stream.Sum(), untouched.Sum())
	})
	t.Run("hashes the values in the order visited", func(t *testing.T) {
		first, second := uint8(1), uint8(2)
		var forward, backward snapshot.Stream
		forward.Value(&first)
		forward.Value(&second)
		backward.Value(&second)
		backward.Value(&first)

		assert.NotEqual(t, forward.Sum(), backward.Sum())
	})
	t.Run("panics for a type that is not plain data, naming the field", func(t *testing.T) {
		cases := []struct {
			name  string
			visit func(stream *snapshot.Stream)
			path  string
			kind  string
		}{
			{"a pointer", visitOf[withPointer], "snapshot_test.withPointer.P", "ptr"},
			{"a slice", visitOf[withSlice], "snapshot_test.withSlice.S", "slice"},
			{"a string", visitOf[withString], "snapshot_test.withString.S", "string"},
			{"a map", visitOf[withMap], "snapshot_test.withMap.M", "map"},
			{"an interface", visitOf[withInterface], "snapshot_test.withInterface.I", "interface"},
			{"a channel", visitOf[withChannel], "snapshot_test.withChannel.C", "chan"},
			{"a function", visitOf[withFunction], "snapshot_test.withFunction.F", "func"},
			{"an address", visitOf[withAddress], "snapshot_test.withAddress.U", "uintptr"},
			{"one within an array", visitOf[[2]withString], "[2]snapshot_test.withString[].S", "string"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				var stream snapshot.Stream
				errorstest.AssertPanics(t, func() {
					c.visit(&stream)
				}, snapshot.ErrNotPlain, map[string]any{"path": c.path, "kind": c.kind})
			})
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		value := state{Count: 1}
		assert.Allocates(t, func() {
			var stream snapshot.Stream
			stream.Value(&value)
			sumSink = stream.Sum()
		}, 0)
	})
}

func TestStream_Sum(t *testing.T) {
	t.Run("is the same for equal values", func(t *testing.T) {
		assert.Equal(t, sum(state{Count: 3, Speed: 1.5}), sum(state{Count: 3, Speed: 1.5}))
	})
	t.Run("differs for values that differ in any field", func(t *testing.T) {
		base := state{Count: 3, Speed: 1.5, Cells: [3]int16{1, 2, 3}}
		changed := []state{
			{Count: 4, Speed: 1.5, Cells: [3]int16{1, 2, 3}},
			{Count: 3, Speed: 2.5, Cells: [3]int16{1, 2, 3}},
			{Count: 3, Speed: 1.5, Cells: [3]int16{1, 2, 3}, flag: true},
			{Count: 3, Speed: 1.5, Cells: [3]int16{1, 2, 4}},
		}
		for _, other := range changed {
			assert.NotEqual(t, sum(other), sum(base))
		}
	})
	t.Run("tells zero from negative zero", func(t *testing.T) {
		assert.NotEqual(t, sum(math.Copysign(0, -1)), sum(0.0))
	})
	t.Run("reads the values, not the bytes between them", func(t *testing.T) {
		padded := struct {
			A uint8
			B uint64
		}{A: 1, B: 2}
		packed := struct {
			A uint8
			B [8]uint8
		}{A: 1, B: [8]uint8{2}}

		assert.Equal(t, sum(padded), sum(packed))
	})
	t.Run("mixes the bytes of a number lowest first", func(t *testing.T) {
		assert.Equal(t, sum(uint32(0x04030201)), sum([4]uint8{1, 2, 3, 4}))
		assert.Equal(t, sum(uint16(0x0201)), sum([2]uint8{1, 2}))
		assert.Equal(t, sum(uint64(0x0807060504030201)), sum([8]uint8{1, 2, 3, 4, 5, 6, 7, 8}))
	})
	t.Run("mixes an int and a uint as 64 bits whatever their size", func(t *testing.T) {
		assert.Equal(t, sum(int(-5)), sum(int64(-5)))
		assert.Equal(t, sum(uint(5)), sum(uint64(5)))
	})
	t.Run("is the FNV-1a hash of the bytes", func(t *testing.T) {
		assert.Equal(t, sum([1]uint8{'a'}), uint64(0xaf63dc4c8601ec8c))
		var empty snapshot.Stream
		assert.Equal(t, empty.Sum(), uint64(14695981039346656037))
	})
}

func TestStream_Err(t *testing.T) {
	t.Run("is nil for a stream that hashes or captures", func(t *testing.T) {
		value := int64(1)
		var hashed snapshot.Stream
		hashed.Value(&value)
		var capture snapshot.Capture
		captured := snapshot.CaptureTo(&capture)
		captured.Value(&value)

		assert.NoError(t, hashed.Err())
		assert.NoError(t, captured.Err())
	})
	t.Run("is ErrMismatch for a restore of a value of another type, which it leaves with the rest", func(t *testing.T) {
		first, second := int64(1), int64(2)
		var capture snapshot.Capture
		captured := snapshot.CaptureTo(&capture)
		captured.Value(&first)
		captured.Value(&second)

		other, after := uint64(5), int64(6)
		restored := snapshot.RestoreFrom(&capture)
		restored.Value(&other)
		restored.Value(&after)
		assert.ErrorIs(t, restored.Err(), snapshot.ErrMismatch)
		assert.Equal(t, other, uint64(5))
		assert.Equal(t, after, int64(6))
	})
	t.Run("is ErrMismatch for a restore of more values than captured", func(t *testing.T) {
		capture := captureOf(int64(1))
		first, more := int64(0), int64(9)
		restored := snapshot.RestoreFrom(&capture)
		restored.Value(&first)
		restored.Value(&more)

		assert.ErrorIs(t, restored.Err(), snapshot.ErrMismatch)
		assert.Equal(t, first, int64(1))
		assert.Equal(t, more, int64(9))
	})
	t.Run("is ErrMismatch for a restore of fewer values than captured", func(t *testing.T) {
		var capture snapshot.Capture
		first, second := int64(1), int64(2)
		captured := snapshot.CaptureTo(&capture)
		captured.Value(&first)
		captured.Value(&second)

		restored := snapshot.RestoreFrom(&capture)
		restored.Value(&first)
		assert.ErrorIs(t, restored.Err(), snapshot.ErrMismatch)
	})
	t.Run("is ErrMismatch for a restore of the zero capture", func(t *testing.T) {
		value := int64(1)
		restored := snapshot.RestoreFrom(&snapshot.Capture{})
		restored.Value(&value)

		assert.ErrorIs(t, restored.Err(), snapshot.ErrMismatch)
		assert.Equal(t, value, int64(1))
	})
}

// visitOf visits the zero value of the type.
func visitOf[T any](stream *snapshot.Stream) {
	var value T
	stream.Value(&value)
}

// sum returns the hash of the value alone.
func sum[T any](value T) uint64 {
	var stream snapshot.Stream
	stream.Value(&value)

	return stream.Sum()
}

// captureOf returns the capture of the value alone.
func captureOf[T any](value T) snapshot.Capture {
	var capture snapshot.Capture
	captured := snapshot.CaptureTo(&capture)
	captured.Value(&value)

	return capture
}

// kinds holds one field of every kind of number.
type kinds struct {
	Bool       bool
	Int        int
	Int8       int8
	Int16      int16
	Int32      int32
	Int64      int64
	Uint       uint
	Uint8      uint8
	Uint16     uint16
	Uint32     uint32
	Uint64     uint64
	Float32    float32
	Float64    float64
	Complex64  complex64
	Complex128 complex128
}

// The types that are not plain data, by what they hold.
type (
	withPointer   struct{ P *int }
	withSlice     struct{ S []int }
	withString    struct{ S string }
	withMap       struct{ M map[int]int }
	withInterface struct{ I any }
	withChannel   struct{ C chan int }
	withFunction  struct{ F func() }
	withAddress   struct{ U uintptr }
)

// state is plain data of numbers, an array and a field not exported, with padding between them.
type state struct {
	Count int32
	Speed float64
	flag  bool
	Cells [3]int16
}

// sumSink and errSink keep the results of the runs measured for their allocations.
var (
	sumSink uint64
	errSink error
)
