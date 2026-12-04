package save_test

import (
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/internal/errorstest"
	"github.com/gravitton/engine/save"
)

func TestNewDecoder(t *testing.T) {
	t.Run("reads the version the save was written with", func(t *testing.T) {
		d, err := save.NewDecoder(saveOf(0x0102))

		assert.NoError(t, err)
		assert.Equal(t, d.Version(), uint32(0x0102))
		assert.NoError(t, d.Err())
	})
	t.Run("fails for bytes that are not a whole save, with the offset as a field", func(t *testing.T) {
		changed := func(data []byte, at int) []byte {
			data[at]++
			return data
		}
		cases := []struct {
			name    string
			data    []byte
			message string
			offset  int
		}{
			{"no bytes", nil, "save: not a save: no header", 0},
			{"another header", changed(saveOf(1), 3), "save: not a save: no header", 0},
			{"a header cut short", saveOf(1)[:11], "save: not a save: no header", 0},
			{"another checksum", changed(saveOf(1), 4), "save: not a save: another checksum", 4},
			{"another version", changed(saveOf(1), 8), "save: not a save: another checksum", 4},
			{"a field changed", changed(saveOf(1, 1), 12), "save: not a save: another checksum", 4},
			{"fields cut short", saveOf(1, 1, 2)[:13], "save: not a save: another checksum", 4},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				d, err := save.NewDecoder(c.data)

				assert.Nil(t, d)
				assert.ErrorIs(t, err, save.ErrNotSave)
				assert.Equal(t, err.Error(), c.message)
				errorstest.AssertFields(t, err, map[string]any{"offset": c.offset})
			})
		}
	})
}

func FuzzNewDecoder(f *testing.F) {
	whole, _ := encoded().AppendBinary(nil)
	f.Add(whole, []byte{0, 1, 2, 3, 4})
	f.Add(saveOf(1, 0xff, 0xff), []byte{4, 4})
	f.Add([]byte("GRVS"), []byte{})
	f.Fuzz(func(t *testing.T, data, reads []byte) {
		d, err := save.NewDecoder(data)
		if err != nil {
			assert.Nil(t, d)
			return
		}

		for _, read := range reads {
			value := readOf(d, read)
			if d.Err() != nil && !isLeftOver(d) {
				assert.Zero(t, value)
			}
		}
	})
}

func TestDecoder_Bool(t *testing.T) {
	t.Run("reads back the booleans written", func(t *testing.T) {
		e := save.NewEncoder(1)
		e.Bool(true)
		e.Bool(false)

		d := decoderOf(t, e)
		assert.True(t, d.Bool())
		assert.False(t, d.Bool())
		assert.NoError(t, d.Err())
	})
	t.Run("fails for a byte other than zero and one", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1, 2, 1))

		assert.False(t, d.Bool())
		assert.False(t, d.Bool())
		assertFailed(t, d, "save: not a save: a boolean of another value", 12)
	})
	t.Run("fails past the end", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1))

		assert.False(t, d.Bool())
		assertFailed(t, d, "save: not a save: cut short", 12)
	})
}

func TestDecoder_Int(t *testing.T) {
	t.Run("reads back the integers written", func(t *testing.T) {
		values := []int64{0, 1, -1, 63, -64, 64, math.MaxInt64, math.MinInt64}
		e := save.NewEncoder(1)
		for _, value := range values {
			e.Int(value)
		}

		d := decoderOf(t, e)
		for _, value := range values {
			assert.Equal(t, d.Int(), value)
		}
		assert.NoError(t, d.Err())
	})
	t.Run("fails past the end", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1, 0x80))

		assert.Zero(t, d.Int())
		assertFailed(t, d, "save: not a save: cut short", 12)
	})
	t.Run("fails for a number too long", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01))

		assert.Zero(t, d.Int())
		assertFailed(t, d, "save: not a save: a number too long", 12)
	})
}

func TestDecoder_Uint(t *testing.T) {
	t.Run("reads back the integers written", func(t *testing.T) {
		values := []uint64{0, 1, 127, 128, 300, math.MaxUint64}
		e := save.NewEncoder(1)
		for _, value := range values {
			e.Uint(value)
		}

		d := decoderOf(t, e)
		for _, value := range values {
			assert.Equal(t, d.Uint(), value)
		}
		assert.NoError(t, d.Err())
	})
	t.Run("fails past the end", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1, 0x80))

		assert.Zero(t, d.Uint())
		assertFailed(t, d, "save: not a save: cut short", 12)
	})
	t.Run("fails for a number too long", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01))

		assert.Zero(t, d.Uint())
		assertFailed(t, d, "save: not a save: a number too long", 12)
	})
}

func TestDecoder_Float(t *testing.T) {
	t.Run("reads back every bit of the numbers written", func(t *testing.T) {
		values := []float64{0, math.Copysign(0, -1), 2.5, -1e-300, math.Inf(1), math.NaN()}
		e := save.NewEncoder(1)
		for _, value := range values {
			e.Float(value)
		}

		d := decoderOf(t, e)
		for _, value := range values {
			assert.Equal(t, math.Float64bits(d.Float()), math.Float64bits(value))
		}
		assert.NoError(t, d.Err())
	})
	t.Run("fails past the end", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1, 0, 0, 0, 0, 0, 0, 0))

		assert.Zero(t, d.Float())
		assertFailed(t, d, "save: not a save: cut short", 12)
	})
}

func TestDecoder_Text(t *testing.T) {
	t.Run("reads back the strings written", func(t *testing.T) {
		values := []string{"", "slot", "Příliš žluťoučký kůň"}
		e := save.NewEncoder(1)
		for _, value := range values {
			e.Text(value)
		}

		d := decoderOf(t, e)
		for _, value := range values {
			assert.Equal(t, d.Text(), value)
		}
		assert.NoError(t, d.Err())
	})
	t.Run("fails for a length past the end", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1, 3, 'o', 'k'))

		assert.Equal(t, d.Text(), "")
		assertFailed(t, d, "save: not a save: cut short", 12)
	})
	t.Run("fails for a length cut short", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1, 0x80))

		assert.Equal(t, d.Text(), "")
		assertFailed(t, d, "save: not a save: cut short", 12)
	})
}

func TestDecoder_Err(t *testing.T) {
	t.Run("fails for fields left over, with their size", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1, 1, 2, 3))
		d.Bool()

		err := d.Err()
		assert.ErrorIs(t, err, save.ErrNotSave)
		assert.Equal(t, err.Error(), "save: not a save: fields left over")
		errorstest.AssertFields(t, err, map[string]any{"offset": 13, "size": 2})
	})
	t.Run("keeps the first failure, every read after it zero", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1, 2, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0))

		assert.False(t, d.Bool())
		assert.False(t, d.Bool())
		assert.Zero(t, d.Int())
		assert.Zero(t, d.Uint())
		assert.Zero(t, d.Float())
		assert.Equal(t, d.Text(), "")
		assertFailed(t, d, "save: not a save: a boolean of another value", 12)
	})
}

// assertFailed checks that the decoder failed with the message at the offset.
func assertFailed(t *testing.T, d *save.Decoder, message string, offset int) {
	t.Helper()

	err := d.Err()
	assert.ErrorIs(t, err, save.ErrNotSave)
	assert.Equal(t, err.Error(), message)
	errorstest.AssertFields(t, err, map[string]any{"offset": offset})
}

// decoderOf returns the decoder of the save of the encoder.
func decoderOf(t *testing.T, e *save.Encoder) *save.Decoder {
	t.Helper()

	data, _ := e.AppendBinary(nil)
	d, err := save.NewDecoder(data)
	assert.NoError(t, err)

	return d
}

// readOf reads a field of the kind the byte picks, and returns its value.
func readOf(d *save.Decoder, kind byte) any {
	switch kind % 5 {
	case 0:
		return d.Bool()
	case 1:
		return d.Int()
	case 2:
		return d.Uint()
	case 3:
		return d.Float()
	default:
		return d.Text()
	}
}

// isLeftOver reports whether the decoder has failed no read, only having fields left to read.
func isLeftOver(d *save.Decoder) bool {
	err := d.Err()

	return err != nil && err.Error() == "save: not a save: fields left over"
}
