package snapshot_test

import (
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/snapshot"
	"github.com/gravitton/errors/errorstest"
)

func TestHashLayout(t *testing.T) {
	t.Run("is the same for values of one type whatever they hold", func(t *testing.T) {
		assert.Equal(t, layoutOf(state{Count: 3, Speed: 1.5}), layoutOf(state{}))
	})
	t.Run("differs for a type laid out otherwise", func(t *testing.T) {
		type named struct{ A, B int32 }
		type renamed struct{ A, B int32 }
		type fieldRenamed struct{ A, C int32 }
		type reordered struct{ B, A int32 }
		type widened struct {
			A int32
			B int64
		}
		type grown struct{ A, B, C int32 }
		cases := []struct {
			name   string
			layout uint64
		}{
			{"of another name", layoutOf(renamed{})},
			{"of a field of another name", layoutOf(fieldRenamed{})},
			{"of its fields in another order", layoutOf(reordered{})},
			{"of a field of another kind", layoutOf(widened{})},
			{"of a field more", layoutOf(grown{})},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				assert.NotEqual(t, c.layout, layoutOf(named{}))
			})
		}
	})
	t.Run("differs for an array of another length", func(t *testing.T) {
		assert.NotEqual(t, layoutOf([3]int8{}), layoutOf([2]int8{}))
	})
	t.Run("tells an int from an int64, whatever their size", func(t *testing.T) {
		assert.NotEqual(t, layoutOf(int(0)), layoutOf(int64(0)))
	})
	t.Run("hashes a slice by the layout of its elements, whatever its length", func(t *testing.T) {
		short, long, other := []state{{}}, []state{{}, {}, {}}, []kinds{{}}
		first, second, third := snapshot.HashLayout(), snapshot.HashLayout(), snapshot.HashLayout()
		first.Slice(&short)
		second.Slice(&long)
		third.Slice(&other)

		assert.Equal(t, first.Sum(), second.Sum())
		assert.NotEqual(t, first.Sum(), third.Sum())
		assert.NotEqual(t, first.Sum(), layoutOf(state{}))
	})
	t.Run("hashes the layouts in the order visited", func(t *testing.T) {
		first, second := uint8(1), int8(2)
		forward, backward := snapshot.HashLayout(), snapshot.HashLayout()
		forward.Value(&first)
		forward.Value(&second)
		backward.Value(&second)
		backward.Value(&first)

		assert.NotEqual(t, forward.Sum(), backward.Sum())
	})
	t.Run("is the hash of nothing for no value visited", func(t *testing.T) {
		stream, untouched := snapshot.HashLayout(), snapshot.Stream{}

		assert.Equal(t, stream.Sum(), untouched.Sum())
	})
	t.Run("is the same on every architecture", func(t *testing.T) {
		assert.Equal(t, layoutOf(kinds{}), uint64(0xcc613fd03c645a7b))
	})
	t.Run("panics for a type that is not plain data, naming the field", func(t *testing.T) {
		stream := snapshot.HashLayout()

		errorstest.AssertPanicsWith(t, func() {
			visitOf[withString](&stream)
		}, snapshot.ErrNotPlain, map[string]any{"path": "snapshot_test.withString.S", "kind": "string"})
	})
	t.Run("allocates nothing", func(t *testing.T) {
		value := state{Count: 1}
		layoutOf(value)
		assert.Allocates(t, func() {
			stream := snapshot.HashLayout()
			stream.Value(&value)
			sumSink = stream.Sum()
		}, 0)
	})
}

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
				errorstest.AssertPanicsWith(t, func() {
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

func TestStream_Slice(t *testing.T) {
	t.Run("restores the length and the elements captured", func(t *testing.T) {
		values := []state{{Count: 1, Speed: 1.5}, {Count: 2, flag: true, Cells: [3]int16{4, 5, 6}}}
		capture := captureOfSlice(values)

		restoredValues := []state{{Count: 9}}
		restored := snapshot.RestoreFrom(&capture)
		restored.Slice(&restoredValues)
		assert.NoError(t, restored.Err())
		assert.Equal(t, restoredValues, values)
	})
	t.Run("restores within the capacity, in the memory the slice has", func(t *testing.T) {
		capture := captureOfSlice([]int32{1, 2})

		memory := make([]int32, 0, 4)
		values := memory[:3]
		restored := snapshot.RestoreFrom(&capture)
		restored.Slice(&values)
		assert.Equal(t, values, []int32{1, 2})
		assert.Same(t, &values[0], &memory[:1][0])
	})
	t.Run("restores past the capacity, in new memory", func(t *testing.T) {
		capture := captureOfSlice([]int32{1, 2, 3})

		values := make([]int32, 1)
		restored := snapshot.RestoreFrom(&capture)
		restored.Slice(&values)
		assert.NoError(t, restored.Err())
		assert.Equal(t, values, []int32{1, 2, 3})
	})
	t.Run("restores an empty slice, leaving a nil one nil", func(t *testing.T) {
		capture := captureOfSlice([]int32{})

		emptied := []int32{7}
		var none []int32
		for _, values := range []*[]int32{&emptied, &none} {
			restored := snapshot.RestoreFrom(&capture)
			restored.Slice(values)
			assert.NoError(t, restored.Err())
		}
		assert.Empty(t, emptied)
		assert.Nil(t, none)
	})
	t.Run("hashes the elements as values", func(t *testing.T) {
		assert.NotEqual(t, sumOfSlice([]int32{1, 2}), sumOfSlice([]int32{1, 3}))
		assert.NotEqual(t, sumOfSlice([]int32{1, 2}), sumOfSlice([]int32{2, 1}))
	})
	t.Run("hashes the length", func(t *testing.T) {
		var first, second snapshot.Stream
		one, none := []uint8{1}, []uint8(nil)
		first.Slice(&one)
		first.Slice(&none)
		second.Slice(&none)
		second.Slice(&one)

		assert.NotEqual(t, first.Sum(), second.Sum())
		assert.NotEqual(t, sumOfSlice([]struct{}{{}}), sumOfSlice([]struct{}{}))
	})
	t.Run("hashes a nil slice as an empty one", func(t *testing.T) {
		assert.Equal(t, sumOfSlice([]int32(nil)), sumOfSlice([]int32{}))
	})
	t.Run("hashes the length as a 64-bit number before the elements", func(t *testing.T) {
		assert.Equal(t, sumOfSlice([]uint8{5, 6}), sum(struct {
			Length   uint64
			Elements [2]uint8
		}{2, [2]uint8{5, 6}}))
	})
	t.Run("fails a restore into a value of the slice's elements, and a slice from a value", func(t *testing.T) {
		fromSlice := captureOfSlice([]int64{1})
		value := int64(9)
		restored := snapshot.RestoreFrom(&fromSlice)
		restored.Value(&value)
		assert.ErrorIs(t, restored.Err(), snapshot.ErrMismatch)
		assert.Equal(t, value, int64(9))

		fromValue := captureOf(int64(1))
		values := []int64{9}
		restored = snapshot.RestoreFrom(&fromValue)
		restored.Slice(&values)
		assert.ErrorIs(t, restored.Err(), snapshot.ErrMismatch)
		assert.Equal(t, values, []int64{9})
	})
	t.Run("panics for elements that are not plain data, naming the field", func(t *testing.T) {
		var stream snapshot.Stream
		values := []withString{{}}
		errorstest.AssertPanicsWith(t, func() {
			stream.Slice(&values)
		}, snapshot.ErrNotPlain, map[string]any{"path": "snapshot_test.withString.S", "kind": "string"})
	})
	t.Run("allocates nothing as it hashes", func(t *testing.T) {
		values := []state{{Count: 1}, {Count: 2}}
		assert.Allocates(t, func() {
			var stream snapshot.Stream
			stream.Slice(&values)
			sumSink = stream.Sum()
		}, 0)
	})
	t.Run("allocates nothing as it captures once the capture has room", func(t *testing.T) {
		values := []state{{Count: 1}, {Count: 2}}
		capture := captureOfSlice(values)
		assert.Allocates(t, func() {
			captured := snapshot.CaptureTo(&capture)
			captured.Slice(&values)
			errSink = captured.Err()
		}, 0)
	})
	t.Run("allocates nothing as it restores within the capacity", func(t *testing.T) {
		values := []state{{Count: 1}, {Count: 2}}
		capture := captureOfSlice(values)
		assert.Allocates(t, func() {
			restored := snapshot.RestoreFrom(&capture)
			restored.Slice(&values)
			errSink = restored.Err()
		}, 0)
	})
}

func TestStream_Text(t *testing.T) {
	t.Run("restores the text captured", func(t *testing.T) {
		text := "héllo"
		var capture snapshot.Capture
		captured := snapshot.CaptureTo(&capture)
		captured.Text(&text)

		restoredText := "other"
		restored := snapshot.RestoreFrom(&capture)
		restored.Text(&restoredText)
		assert.NoError(t, restored.Err())
		assert.Equal(t, restoredText, "héllo")
	})
	t.Run("hashes the length as a 64-bit number before the bytes, as a slice of them", func(t *testing.T) {
		assert.Equal(t, sumOfText("ab"), sumOfSlice([]uint8{'a', 'b'}))
		assert.NotEqual(t, sumOfText("ab"), sumOfText("ba"))
	})
	t.Run("hashes the layout of a string, whatever it holds", func(t *testing.T) {
		long, short := "long", ""
		bytes := []uint8{}
		first, second, sliced := snapshot.HashLayout(), snapshot.HashLayout(), snapshot.HashLayout()
		first.Text(&long)
		second.Text(&short)
		sliced.Slice(&bytes)

		assert.Equal(t, first.Sum(), second.Sum())
		assert.NotEqual(t, first.Sum(), sliced.Sum())
	})
	t.Run("fails a restore into a slice of bytes, leaving it as it was", func(t *testing.T) {
		text := "ab"
		var capture snapshot.Capture
		captured := snapshot.CaptureTo(&capture)
		captured.Text(&text)

		bytes := []uint8{7}
		restored := snapshot.RestoreFrom(&capture)
		restored.Slice(&bytes)
		assert.ErrorIs(t, restored.Err(), snapshot.ErrMismatch)
		assert.Equal(t, bytes, []uint8{7})
	})
	t.Run("allocates nothing as it hashes, captures once the capture has room, and restores an equal text", func(t *testing.T) {
		text := "hello"
		var stream snapshot.Stream
		var capture snapshot.Capture
		captured := snapshot.CaptureTo(&capture)
		captured.Text(&text)

		assert.Allocates(t, func() {
			stream.Text(&text)
			captured = snapshot.CaptureTo(&capture)
			captured.Text(&text)
			restored := snapshot.RestoreFrom(&capture)
			restored.Text(&text)
		}, 0)
	})
}

func TestStream_Visit(t *testing.T) {
	t.Run("hashes a value as Value does and a slice as Slice does", func(t *testing.T) {
		value, values := state{Count: 1, Speed: 1.5}, []int32{1, 2}
		var visited snapshot.Stream
		visited.Visit(&value)
		visited.Visit(&values)

		var typed snapshot.Stream
		typed.Value(&value)
		typed.Slice(&values)
		assert.Equal(t, visited.Sum(), typed.Sum())
	})
	t.Run("restores what Value and Slice captured, and they what it captured", func(t *testing.T) {
		value, values := state{Count: 1, flag: true}, []int32{1, 2}
		var typed snapshot.Capture
		captured := snapshot.CaptureTo(&typed)
		captured.Value(&value)
		captured.Slice(&values)
		var visited snapshot.Capture
		captured = snapshot.CaptureTo(&visited)
		captured.Visit(&value)
		captured.Visit(&values)

		var restoredValue state
		restoredValues := []int32{9, 9, 9}
		restored := snapshot.RestoreFrom(&typed)
		restored.Visit(&restoredValue)
		restored.Visit(&restoredValues)
		assert.NoError(t, restored.Err())
		assert.Equal(t, restoredValue, value)
		assert.Equal(t, restoredValues, values)

		restoredValue, restoredValues = state{}, nil
		restored = snapshot.RestoreFrom(&visited)
		restored.Value(&restoredValue)
		restored.Slice(&restoredValues)
		assert.NoError(t, restored.Err())
		assert.Equal(t, restoredValue, value)
		assert.Equal(t, restoredValues, values)
	})
	t.Run("hashes a string as Text does", func(t *testing.T) {
		text := "hello"
		var visited, typed snapshot.Stream
		visited.Visit(&text)
		typed.Text(&text)

		assert.Equal(t, visited.Sum(), typed.Sum())
	})
	t.Run("restores a string Text captured", func(t *testing.T) {
		text := "hello"
		var capture snapshot.Capture
		captured := snapshot.CaptureTo(&capture)
		captured.Text(&text)
		restoredText := "other"
		restored := snapshot.RestoreFrom(&capture)
		restored.Visit(&restoredText)
		assert.NoError(t, restored.Err())
		assert.Equal(t, restoredText, text)
	})
	t.Run("fails a restore into a string of a type of its own from one Text captured", func(t *testing.T) {
		text := "hello"
		var capture snapshot.Capture
		captured := snapshot.CaptureTo(&capture)
		captured.Text(&text)

		type name string
		restoredName := name("other")
		restored := snapshot.RestoreFrom(&capture)
		restored.Visit(&restoredName)
		assert.ErrorIs(t, restored.Err(), snapshot.ErrMismatch)
		assert.Equal(t, restoredName, name("other"))
	})
	t.Run("restores within the capacity, in the memory the slice has", func(t *testing.T) {
		capture := captureOfSlice([]int32{1, 2})

		memory := make([]int32, 0, 4)
		values := memory[:3]
		restored := snapshot.RestoreFrom(&capture)
		restored.Visit(&values)
		assert.Equal(t, values, []int32{1, 2})
		assert.Same(t, &values[0], &memory[:1][0])
	})
	t.Run("restores past the capacity, in new memory", func(t *testing.T) {
		capture := captureOfSlice([]int32{1, 2, 3})

		values := make([]int32, 1)
		restored := snapshot.RestoreFrom(&capture)
		restored.Visit(&values)
		assert.NoError(t, restored.Err())
		assert.Equal(t, values, []int32{1, 2, 3})
	})
	t.Run("fails a restore into a slice from a value, leaving it as it was", func(t *testing.T) {
		capture := captureOf(int64(1))

		values := []int64{9}
		restored := snapshot.RestoreFrom(&capture)
		restored.Visit(&values)
		assert.ErrorIs(t, restored.Err(), snapshot.ErrMismatch)
		assert.Equal(t, values, []int64{9})
	})
	t.Run("panics for anything but a pointer, naming its kind", func(t *testing.T) {
		cases := []struct {
			name  string
			value any
			kind  string
		}{
			{"a value", int32(1), "int32"},
			{"a slice", []int32{1}, "slice"},
			{"nil", nil, "invalid"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				var stream snapshot.Stream
				errorstest.AssertPanicsWith(t, func() {
					stream.Visit(c.value)
				}, snapshot.ErrNotPointer, map[string]any{"kind": c.kind})
			})
		}
	})
	t.Run("panics for a value or elements that are not plain data, naming the field", func(t *testing.T) {
		var stream snapshot.Stream
		value, values := withString{}, []withMap{{}}
		errorstest.AssertPanicsWith(t, func() {
			stream.Visit(&value)
		}, snapshot.ErrNotPlain, map[string]any{"path": "snapshot_test.withString.S", "kind": "string"})
		errorstest.AssertPanicsWith(t, func() {
			stream.Visit(&values)
		}, snapshot.ErrNotPlain, map[string]any{"path": "snapshot_test.withMap.M", "kind": "map"})
	})
	t.Run("allocates nothing as it hashes", func(t *testing.T) {
		value, values := state{Count: 1}, []state{{Count: 1}, {Count: 2}}
		assert.Allocates(t, func() {
			var stream snapshot.Stream
			stream.Visit(&value)
			stream.Visit(&values)
			sumSink = stream.Sum()
		}, 0)
	})
	t.Run("allocates nothing as it captures once the capture has room", func(t *testing.T) {
		value, values := state{Count: 1}, []state{{Count: 1}, {Count: 2}}
		var capture snapshot.Capture
		captured := snapshot.CaptureTo(&capture)
		captured.Visit(&value)
		captured.Visit(&values)
		assert.Allocates(t, func() {
			captured := snapshot.CaptureTo(&capture)
			captured.Visit(&value)
			captured.Visit(&values)
			errSink = captured.Err()
		}, 0)
	})
	t.Run("allocates nothing as it restores within the capacity", func(t *testing.T) {
		values := []state{{Count: 1}, {Count: 2}}
		capture := captureOfSlice(values)
		assert.Allocates(t, func() {
			restored := snapshot.RestoreFrom(&capture)
			restored.Visit(&values)
			errSink = restored.Err()
		}, 0)
	})
	t.Run("hashes the values of a group as it hashes them outside one", func(t *testing.T) {
		first, second := int32(3), "text"
		var group snapshot.Group
		var grouped, bare snapshot.Stream
		grouped.Visit(&group)
		grouped.Visit(&first)
		grouped.Visit(&second)
		grouped.Visit(&group)
		bare.Visit(&first)
		bare.Visit(&second)

		assert.Equal(t, grouped.Sum(), bare.Sum())
	})
	t.Run("hashes the layout of a group as one value, whatever it holds", func(t *testing.T) {
		count, speed := int32(3), 1.5
		layout := func(values ...any) uint64 {
			var group snapshot.Group
			stream := snapshot.HashLayout()
			stream.Visit(&group)
			for _, value := range values {
				stream.Visit(value)
			}
			stream.Visit(&group)
			stream.Visit(&count)

			return stream.Sum()
		}

		assert.Equal(t, layout(&count, &speed), layout(&speed))
		assert.NotEqual(t, layout(), layoutOf(count))
	})
	t.Run("restores a group into values laid out as those captured", func(t *testing.T) {
		count, text, after := int32(3), "text", 1.5
		capture := capturedGroup(&count, &text, &after)

		var restoredCount int32
		var restoredText string
		var restoredAfter float64
		var group snapshot.Group
		restored := snapshot.RestoreFrom(&capture)
		restored.Visit(&group)
		restored.Visit(&restoredCount)
		restored.Visit(&restoredText)
		restored.Visit(&group)
		restored.Visit(&restoredAfter)
		assert.NoError(t, restored.Err())
		assert.Equal(t, restoredCount, count)
		assert.Equal(t, restoredText, text)
		assert.Equal(t, restoredAfter, after)
	})
	t.Run("restores the values of a group while they match, skips the rest and goes on after it", func(t *testing.T) {
		count, text, after := int32(3), "text", 1.5
		capture := capturedGroup(&count, &text, &after)

		var restoredCount int32
		restoredSpeed, restoredAfter := 7.0, 0.0
		var group snapshot.Group
		restored := snapshot.RestoreFrom(&capture)
		restored.Visit(&group)
		restored.Visit(&restoredCount)
		restored.Visit(&restoredSpeed)
		restored.Visit(&group)
		restored.Visit(&restoredAfter)
		assert.NoError(t, restored.Err())
		assert.Equal(t, restoredCount, count)
		assert.Equal(t, restoredSpeed, 7.0)
		assert.Equal(t, restoredAfter, after)
	})
	t.Run("restores a group grown or shrunk as far as it matches", func(t *testing.T) {
		count, text, after := int32(3), "text", 1.5
		capture := capturedGroup(&count, &text, &after)

		var restoredCount, extra int32
		var restoredText string
		var restoredAfter float64
		var group snapshot.Group
		restored := snapshot.RestoreFrom(&capture)
		restored.Visit(&group)
		restored.Visit(&restoredCount)
		restored.Visit(&restoredText)
		restored.Visit(&extra)
		restored.Visit(&group)
		restored.Visit(&restoredAfter)
		assert.NoError(t, restored.Err())
		assert.Equal(t, restoredText, text)
		assert.Equal(t, restoredAfter, after)

		restoredCount, restoredAfter = 0, 0
		restored = snapshot.RestoreFrom(&capture)
		restored.Visit(&group)
		restored.Visit(&restoredCount)
		restored.Visit(&group)
		restored.Visit(&restoredAfter)
		assert.NoError(t, restored.Err())
		assert.Equal(t, restoredCount, count)
		assert.Equal(t, restoredAfter, after)
	})
	t.Run("restores a group within a group", func(t *testing.T) {
		outer, inner, after := int32(1), int32(2), int32(3)
		var outside, inside snapshot.Group
		var capture snapshot.Capture
		captured := snapshot.CaptureTo(&capture)
		captured.Visit(&outside)
		captured.Visit(&outer)
		captured.Visit(&inside)
		captured.Visit(&inner)
		captured.Visit(&inside)
		captured.Visit(&outside)
		captured.Visit(&after)

		var restoredOuter, restoredAfter int32
		restoredSpeed := 7.0
		restored := snapshot.RestoreFrom(&capture)
		restored.Visit(&outside)
		restored.Visit(&restoredOuter)
		restored.Visit(&inside)
		restored.Visit(&restoredSpeed)
		restored.Visit(&inside)
		restored.Visit(&outside)
		restored.Visit(&restoredAfter)
		assert.NoError(t, restored.Err())
		assert.Equal(t, restoredOuter, outer)
		assert.Equal(t, restoredSpeed, 7.0)
		assert.Equal(t, restoredAfter, after)
	})
	t.Run("fails a restore of a group where the capture holds another value, and of a value where it holds a group", func(t *testing.T) {
		count := int32(3)
		restoredCount := int32(0)
		var group snapshot.Group
		plain := captureOf(count)
		restored := snapshot.RestoreFrom(&plain)
		restored.Visit(&group)
		restored.Visit(&restoredCount)
		restored.Visit(&group)
		assert.ErrorIs(t, restored.Err(), snapshot.ErrMismatch)

		grouped := capturedGroup(&count)
		restored = snapshot.RestoreFrom(&grouped)
		restored.Visit(&restoredCount)
		assert.ErrorIs(t, restored.Err(), snapshot.ErrMismatch)
	})
	t.Run("keeps a restore that failed before a group failed past it", func(t *testing.T) {
		count, after := int32(3), int32(4)
		capture := capturedGroup(&count, &after)

		var wrong float64
		var restoredCount, restoredAfter int32
		var group snapshot.Group
		restored := snapshot.RestoreFrom(&capture)
		restored.Visit(&wrong)
		restored.Visit(&group)
		restored.Visit(&restoredCount)
		restored.Visit(&group)
		restored.Visit(&restoredAfter)
		assert.ErrorIs(t, restored.Err(), snapshot.ErrMismatch)
		assert.Equal(t, restoredAfter, int32(0))
	})
	t.Run("captures a group into a capture with room, allocating nothing", func(t *testing.T) {
		count := int32(3)
		var group snapshot.Group
		var capture snapshot.Capture
		capturing := func() {
			captured := snapshot.CaptureTo(&capture)
			captured.Visit(&group)
			captured.Visit(&count)
			captured.Visit(&group)
		}
		capturing()

		assert.Allocates(t, capturing, 0)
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
	t.Run("is the same for every NaN", func(t *testing.T) {
		assert.Equal(t, sum(math.Float64frombits(0xfff8000000000000)), sum(math.NaN()))
		assert.Equal(t, sum(math.Float32frombits(0xffc00000)), sum(float32(math.NaN())))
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

// capturedGroup returns the capture of the values within a group, the last after it.
func capturedGroup(values ...any) snapshot.Capture {
	var group snapshot.Group
	var capture snapshot.Capture
	captured := snapshot.CaptureTo(&capture)
	captured.Visit(&group)
	for _, value := range values[:len(values)-1] {
		captured.Visit(value)
	}
	captured.Visit(&group)
	captured.Visit(values[len(values)-1])

	return capture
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

// sumOfSlice returns the hash of the slice alone.
func sumOfSlice[E any](values []E) uint64 {
	var stream snapshot.Stream
	stream.Slice(&values)

	return stream.Sum()
}

// sumOfText returns the hash of the text alone.
func sumOfText(text string) uint64 {
	var stream snapshot.Stream
	stream.Text(&text)

	return stream.Sum()
}

// layoutOf returns the hash of the layout of the value alone.
func layoutOf[T any](value T) uint64 {
	stream := snapshot.HashLayout()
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

// captureOfSlice returns the capture of the slice alone.
func captureOfSlice[E any](values []E) snapshot.Capture {
	var capture snapshot.Capture
	captured := snapshot.CaptureTo(&capture)
	captured.Slice(&values)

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
