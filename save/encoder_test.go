package save_test

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/save"
)

func TestEncoder_Section(t *testing.T) {
	t.Run("writes each section as its name, the length of its fields and its fields, after the save's", func(t *testing.T) {
		e := save.NewEncoder(1)
		e.Bool(true)
		e.Section("a")
		e.Bool(true)
		e.Section("b")
		e.Uint(5)

		data, _ := e.AppendBinary(nil)
		assert.Equal(t, string(data), string(sectionedSaveOf(1, []byte{1}, 1, 'a', 1, 0, 0, 0, 1, 1, 'b', 1, 0, 0, 0, 5)))
	})
	t.Run("writes a section of no field", func(t *testing.T) {
		e := save.NewEncoder(1)
		e.Section("a")

		data, _ := e.AppendBinary(nil)
		assert.Equal(t, string(data), string(sectionedSaveOf(1, nil, 1, 'a', 0, 0, 0, 0)))
	})
	t.Run("measures the last section again as it grows after a save is appended", func(t *testing.T) {
		e := save.NewEncoder(1)
		e.Section("a")
		_, _ = e.AppendBinary(nil)
		e.Bool(true)

		data, _ := e.AppendBinary(nil)
		assert.Equal(t, string(data), string(sectionedSaveOf(1, nil, 1, 'a', 1, 0, 0, 0, 1)))
	})
}

func TestEncoder_AppendBinary(t *testing.T) {
	t.Run("opens with the header, the checksum of the rest and the version", func(t *testing.T) {
		data, err := save.NewEncoder(0x0102).AppendBinary(nil)

		assert.NoError(t, err)
		assert.Equal(t, string(data), string(saveOf(0x0102)))
	})
	t.Run("writes every field in as few bytes as its kind takes, in the order written", func(t *testing.T) {
		e := save.NewEncoder(1)
		e.Bool(true)
		e.Bool(false)
		e.Int(-2)
		e.Uint(300)
		e.Uint64(0x0807060504030201)
		e.Float(1)
		e.Text("ok")

		data, _ := e.AppendBinary(nil)
		assert.Equal(t, string(data), string(saveOf(1, 1, 0, 0x03, 0xac, 0x02, 1, 2, 3, 4, 5, 6, 7, 8, 0, 0, 0, 0, 0, 0, 0xf0, 0x3f, 2, 'o', 'k')))
	})
	t.Run("appends to the bytes given", func(t *testing.T) {
		data, _ := save.NewEncoder(1).AppendBinary([]byte{7})

		assert.Equal(t, string(data), string(append([]byte{7}, saveOf(1)...)))
	})
}

func TestEncoder_WriteFile(t *testing.T) {
	t.Run("writes the save, creating its directory", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "game", "slot.save")

		assert.NoError(t, encoded().WriteFile(path))
		assertFile(t, path, encoded())
	})
	t.Run("replaces the save the file held, leaving no other file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "slot.save")
		assert.NoError(t, save.NewEncoder(1).WriteFile(path))

		assert.NoError(t, encoded().WriteFile(path))
		assertFile(t, path, encoded())
		entries, _ := os.ReadDir(filepath.Dir(path))
		assert.Length(t, entries, 1)
	})
	t.Run("fails where the directory cannot be made", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "file")
		assert.NoError(t, os.WriteFile(file, nil, 0o644))

		assert.Error(t, encoded().WriteFile(filepath.Join(file, "slot.save")))
	})
	t.Run("fails where the save cannot be written, leaving the file as it was", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "slot.save")
		assert.NoError(t, save.NewEncoder(1).WriteFile(path))
		assert.NoError(t, os.Mkdir(path+".tmp", 0o755))

		assert.Error(t, encoded().WriteFile(path))
		assertFile(t, path, save.NewEncoder(1))
	})
	t.Run("fails where the file cannot be replaced, leaving no other file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "slot.save")
		assert.NoError(t, os.MkdirAll(filepath.Join(path, "taken"), 0o755))

		assert.Error(t, encoded().WriteFile(path))
		_, err := os.Stat(path + ".tmp")
		assert.ErrorIs(t, err, os.ErrNotExist)
	})
}

func ExampleEncoder_Section() {
	e := save.NewEncoder(1)
	e.Uint(3)
	e.Section("player")
	e.Text("ada")
	data, _ := e.AppendBinary(nil)

	d, _ := save.NewDecoder(data)
	level := d.Uint()
	player := d.Section("player")
	name, lives := player.Text(), player.Uint()
	fmt.Println(level, name, lives, d.Err())
	// Output: 3 ada 0 <nil>
}

// assertFile checks that the file of the path holds the save of the encoder.
func assertFile(t *testing.T, path string, e *save.Encoder) {
	t.Helper()

	data, err := os.ReadFile(path)
	want, _ := e.AppendBinary(nil)
	assert.NoError(t, err)
	assert.Equal(t, string(data), string(want))
}

// saveOf returns the bytes of a save of the version holding the bytes of fields.
func saveOf(version uint32, fields ...byte) []byte {
	return sectionedSaveOf(version, fields)
}

// sectionedSaveOf returns the bytes of a save of the version, the fields and the sections given.
func sectionedSaveOf(version uint32, fields []byte, sections ...byte) []byte {
	rest := binary.LittleEndian.AppendUint32(nil, version)
	rest = append(rest, fields...)
	rest = append(rest, sections...)
	rest = binary.LittleEndian.AppendUint32(rest, uint32(len(sections)))

	data := binary.LittleEndian.AppendUint32([]byte("GRVS\x01"), crc32.ChecksumIEEE(rest))

	return append(data, rest...)
}

// encoded returns an encoder of a save of version two with a field of every kind written.
func encoded() *save.Encoder {
	e := save.NewEncoder(2)
	e.Bool(true)
	e.Int(-5)
	e.Uint(7)
	e.Uint64(9)
	e.Float(2.5)
	e.Text("slot")

	return e
}
