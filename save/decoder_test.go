package save_test

import (
	"encoding/binary"
	"hash/crc32"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/save"
	"github.com/gravitton/errors"
	"github.com/gravitton/errors/errorstest"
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
			name   string
			data   []byte
			reason string
			offset int
		}{
			{"no bytes", nil, "no header", 0},
			{"another header", changed(saveOf(1), 3), "no header", 0},
			{"a header cut short", saveOf(1)[:12], "no header", 0},
			{"sections longer than the save", changedSections(saveOf(1), 0xffffffff), "no sections", 13},
			{"another checksum", changed(saveOf(1), 5), "another checksum", 5},
			{"another version", changed(saveOf(1), 9), "another checksum", 5},
			{"a field changed", changed(saveOf(1, 1), 13), "another checksum", 5},
			{"fields cut short", saveOf(1, 1, 2)[:14], "another checksum", 5},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				d, err := save.NewDecoder(c.data)

				assert.Nil(t, d)
				assert.ErrorIs(t, err, save.ErrNotSave)
				assert.Equal(t, err.Error(), "save: not a save")
				errorstest.AssertFields(t, err, map[string]any{"reason": c.reason, "offset": c.offset})
			})
		}
	})
	t.Run("fails for a save of another format of encoding, naming it", func(t *testing.T) {
		data := saveOf(1)
		data[4] = 2
		d, err := save.NewDecoder(data)

		assert.Nil(t, d)
		assert.ErrorIs(t, err, save.ErrNotSave)
		errorstest.AssertFields(t, err, map[string]any{"reason": "another format", "offset": 4, "format": 2})
	})
	t.Run("fails for a save of another format whose header is shorter, naming it", func(t *testing.T) {
		_, err := save.NewDecoder([]byte("GRVS\x02"))

		errorstest.AssertFields(t, err, map[string]any{"reason": "another format", "offset": 4, "format": 2})
	})
}

func FuzzNewDecoder(f *testing.F) {
	whole, _ := encoded().AppendBinary(nil)
	f.Add(whole, []byte{0, 1, 2, 3, 4, 5})
	f.Add(saveOf(1, 0xff, 0xff), []byte{4, 4})
	f.Add([]byte("GRVS"), []byte{})
	f.Add([]byte("GRVS\x02"), []byte{})
	sections, _ := sectioned().AppendBinary(nil)
	f.Add(sections, []byte{0, 6, 5, 6, 2})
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

func TestReadFile(t *testing.T) {
	t.Run("reads the save of the file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "slot.save")
		assert.NoError(t, encoded().WriteFile(path))

		d, err := save.ReadFile(path)
		assert.NoError(t, err)
		assert.Equal(t, d.Version(), uint32(2))
		assert.True(t, d.Bool())
	})
	t.Run("fails with fs.ErrNotExist for no file", func(t *testing.T) {
		d, err := save.ReadFile(filepath.Join(t.TempDir(), "missing.save"))

		assert.Nil(t, d)
		assert.ErrorIs(t, err, fs.ErrNotExist)
	})
	t.Run("fails with ErrNotSave for a file that is not a save", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "text.save")
		assert.NoError(t, os.WriteFile(path, []byte("text"), 0o644))

		d, err := save.ReadFile(path)
		assert.Nil(t, d)
		assert.ErrorIs(t, err, save.ErrNotSave)
	})
}

func TestDecoder_Len(t *testing.T) {
	t.Run("counts the bytes left to read", func(t *testing.T) {
		d := decoderOf(t, encoded())
		before := d.Len()

		d.Bool()
		assert.Equal(t, d.Len(), before-1)
	})
	t.Run("is zero once a read has failed", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1, 2, 0))

		d.Bool()
		assert.Zero(t, d.Len())
	})
}

func TestDecoder_Section(t *testing.T) {
	t.Run("reads the fields of each section by its name, skipping one not asked for", func(t *testing.T) {
		d := decoderOf(t, sectioned())

		assert.True(t, d.Bool())
		assert.Equal(t, d.Section("score").Uint(), uint64(7))
		assert.NoError(t, d.Err())
	})
	t.Run("reads zero past the fields of a section, failing nothing", func(t *testing.T) {
		d := decoderOf(t, sectioned())
		d.Bool()
		player := d.Section("player")

		assert.Equal(t, player.Text(), "ada")
		assert.Zero(t, player.Uint())
		assert.False(t, player.Bool())
		assert.Zero(t, player.Float())
		assert.Equal(t, player.Text(), "")
		assert.NoError(t, player.Err())
		assert.NoError(t, d.Err())
	})
	t.Run("reads no field of a section the save does not hold, leaving the others to read", func(t *testing.T) {
		d := decoderOf(t, sectioned())
		d.Bool()

		assert.Zero(t, d.Section("missing").Uint())
		assert.Equal(t, d.Section("player").Text(), "ada")
		assert.Equal(t, d.Section("score").Uint(), uint64(7))
		assert.NoError(t, d.Err())
	})
	t.Run("leaves fields of a section a reader did not read", func(t *testing.T) {
		d := decoderOf(t, sectioned())
		d.Bool()
		d.Section("player")

		assert.NoError(t, d.Err())
	})
	t.Run("reads each section of one name in turn", func(t *testing.T) {
		e := save.NewEncoder(1)
		for _, score := range []uint64{1, 2} {
			e.Section("score")
			e.Uint(score)
		}
		d := decoderOf(t, e)

		assert.Equal(t, d.Section("score").Uint(), uint64(1))
		assert.Equal(t, d.Section("score").Uint(), uint64(2))
		assert.Zero(t, d.Section("score").Uint())
	})
	t.Run("reads a section of no field as zero", func(t *testing.T) {
		e := save.NewEncoder(1)
		e.Section("empty")
		section := decoderOf(t, e).Section("empty")

		assert.Zero(t, section.Len())
		assert.Zero(t, section.Uint())
		assert.NoError(t, section.Err())
	})
	t.Run("measures what is left of a section", func(t *testing.T) {
		section := decoderOf(t, sectioned()).Section("player")

		assert.Equal(t, section.Len(), 4)
	})
	t.Run("holds no section within a section", func(t *testing.T) {
		section := decoderOf(t, sectioned()).Section("player")

		assert.Zero(t, section.Section("score").Uint())
	})
	t.Run("reads no section once the decoder has failed", func(t *testing.T) {
		d := decoderOf(t, sectioned())
		d.Float()
		d.Float()

		assert.Equal(t, d.Section("player").Text(), "")
	})
	t.Run("fails the save for a section whose name is cut short", func(t *testing.T) {
		d, _ := save.NewDecoder(sectionedSaveOf(1, nil, 5, 'a'))
		d.Section("a")

		assertFailed(t, d, "section cut short", 13)
	})
	t.Run("fails the save for a section cut short", func(t *testing.T) {
		d, _ := save.NewDecoder(sectionedSaveOf(1, nil, 1, 'a', 9, 0, 0, 0, 1))
		d.Section("a")

		assertFailed(t, d, "section cut short", 13)
	})
	t.Run("fails the save for a field of a section of a value its kind does not take", func(t *testing.T) {
		d, _ := save.NewDecoder(sectionedSaveOf(1, nil, 1, 'a', 1, 0, 0, 0, 2))
		section := d.Section("a")

		assert.False(t, section.Bool())
		assertFailed(t, section, "a boolean of another value", 19)
		assertFailed(t, d, "a boolean of another value", 19)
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
		assertFailed(t, d, "a boolean of another value", 13)
	})
	t.Run("fails past the end", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1))

		assert.False(t, d.Bool())
		assertFailed(t, d, "cut short", 13)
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
		assertFailed(t, d, "cut short", 13)
	})
	t.Run("fails for a number too long", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01))

		assert.Zero(t, d.Int())
		assertFailed(t, d, "a number too long", 13)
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
		assertFailed(t, d, "cut short", 13)
	})
	t.Run("fails for a number too long", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01))

		assert.Zero(t, d.Uint())
		assertFailed(t, d, "a number too long", 13)
	})
}

func TestDecoder_Uint64(t *testing.T) {
	t.Run("reads back the integers written", func(t *testing.T) {
		values := []uint64{0, 1, 0x0807060504030201, math.MaxUint64}
		e := save.NewEncoder(1)
		for _, value := range values {
			e.Uint64(value)
		}

		d := decoderOf(t, e)
		for _, value := range values {
			assert.Equal(t, d.Uint64(), value)
		}
		assert.NoError(t, d.Err())
	})
	t.Run("fails past the end", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1, 0, 0, 0, 0, 0, 0, 0))

		assert.Zero(t, d.Uint64())
		assertFailed(t, d, "cut short", 13)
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
		assertFailed(t, d, "cut short", 13)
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
		assertFailed(t, d, "cut short", 13)
	})
	t.Run("fails for a length cut short", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1, 0x80))

		assert.Equal(t, d.Text(), "")
		assertFailed(t, d, "cut short", 13)
	})
}

func TestDecoder_Err(t *testing.T) {
	t.Run("fails for fields left over, with their size", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1, 1, 2, 3))
		d.Bool()

		err := d.Err()
		assert.ErrorIs(t, err, save.ErrNotSave)
		assert.Equal(t, err.Error(), "save: not a save")
		errorstest.AssertFields(t, err, map[string]any{"reason": "fields left over", "offset": 14, "size": 2})
	})
	t.Run("skips the sections no reader asked for", func(t *testing.T) {
		d := decoderOf(t, sectioned())
		d.Bool()

		assert.NoError(t, d.Err())
	})
	t.Run("fails for fields left over that would read as sections", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1, 0, 0, 0, 0, 0))

		errorstest.AssertFields(t, d.Err(), map[string]any{"reason": "fields left over", "offset": 13, "size": 5})
	})
	t.Run("keeps the first failure, every read after it zero", func(t *testing.T) {
		d, _ := save.NewDecoder(saveOf(1, 2, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0))

		assert.False(t, d.Bool())
		assert.False(t, d.Bool())
		assert.Zero(t, d.Int())
		assert.Zero(t, d.Uint())
		assert.Zero(t, d.Float())
		assert.Equal(t, d.Text(), "")
		assertFailed(t, d, "a boolean of another value", 13)
	})
}

// assertFailed checks that the decoder failed for the reason at the offset.
func assertFailed(t *testing.T, d *save.Decoder, reason string, offset int) {
	t.Helper()

	err := d.Err()
	assert.ErrorIs(t, err, save.ErrNotSave)
	assert.Equal(t, err.Error(), "save: not a save")
	errorstest.AssertFields(t, err, map[string]any{"reason": reason, "offset": offset})
}

// changedSections returns the save of the bytes with the length of its sections set to the one
// given, its checksum computed again.
func changedSections(data []byte, length uint32) []byte {
	binary.LittleEndian.PutUint32(data[len(data)-4:], length)
	binary.LittleEndian.PutUint32(data[5:], crc32.ChecksumIEEE(data[9:]))

	return data
}

// sectioned returns an encoder of a save of a boolean, then a section of the player, its name, and
// one of the score.
func sectioned() *save.Encoder {
	e := save.NewEncoder(1)
	e.Bool(true)
	e.Section("player")
	e.Text("ada")
	e.Section("score")
	e.Uint(7)

	return e
}

// decoderOf returns the decoder of the save of the encoder.
func decoderOf(t *testing.T, e *save.Encoder) *save.Decoder {
	t.Helper()

	data, _ := e.AppendBinary(nil)
	d, err := save.NewDecoder(data)
	assert.NoError(t, err)

	return d
}

// readOf reads a field of the kind the byte picks, or a section and its first field, and returns
// the value, of a section only where the decoder failed.
func readOf(d *save.Decoder, kind byte) any {
	switch kind % 7 {
	case 0:
		return d.Bool()
	case 1:
		return d.Int()
	case 2:
		return d.Uint()
	case 3:
		return d.Uint64()
	case 4:
		return d.Float()
	case 5:
		return d.Text()
	default:
		section := d.Section("player")
		text := section.Text()
		if d.Err() != nil {
			return text
		}

		return ""
	}
}

// isLeftOver reports whether the decoder has failed no read, only having fields left to read.
func isLeftOver(d *save.Decoder) bool {
	var failed *errors.Error
	if !errors.As(d.Err(), &failed) {
		return false
	}

	return maps.Collect(failed.Fields())["reason"] == "fields left over"
}
