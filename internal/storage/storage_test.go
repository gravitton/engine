package storage_test

import (
	"io/fs"
	"strconv"
	"strings"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/internal/storage"
	"github.com/gravitton/engine/save"
	"github.com/gravitton/errors/errorstest"
)

func TestStore_Read(t *testing.T) {
	t.Run("reads back the save kept under the name", func(t *testing.T) {
		s := storage.At(place(t))
		assert.NoError(t, s.Write("slot", encoded(7)))

		assert.Equal(t, number(t, s, "slot"), uint64(7))
	})
	t.Run("fails with fs.ErrNotExist for a name of no save", func(t *testing.T) {
		_, err := storage.At(place(t)).Read("slot")

		assert.ErrorIs(t, err, fs.ErrNotExist)
		errorstest.AssertFields(t, err, map[string]any{"name": "slot"})
	})
	t.Run("fails with fs.ErrNotExist in a store of none", func(t *testing.T) {
		_, err := storage.Store{}.Read("slot")

		assert.ErrorIs(t, err, fs.ErrNotExist)
		errorstest.AssertFields(t, err, map[string]any{"name": "slot"})
	})
	testRead(t)
}

func TestStore_Write(t *testing.T) {
	t.Run("keeps the save in place of the one kept under the name", func(t *testing.T) {
		s := storage.At(place(t))
		assert.NoError(t, s.Write("slot", encoded(1)))
		assert.NoError(t, s.Write("slot", encoded(2)))

		assert.Equal(t, number(t, s, "slot"), uint64(2))
	})
	t.Run("keeps each name apart", func(t *testing.T) {
		s := storage.At(place(t))
		assert.NoError(t, s.Write("first", encoded(1)))
		assert.NoError(t, s.Write("second", encoded(2)))

		assert.Equal(t, number(t, s, "first"), uint64(1))
		assert.Equal(t, number(t, s, "second"), uint64(2))
	})
	t.Run("keeps each place apart", func(t *testing.T) {
		first, second := storage.At(place(t)), storage.At(place(t))
		assert.NoError(t, first.Write("slot", encoded(1)))

		_, err := second.Read("slot")
		assert.ErrorIs(t, err, fs.ErrNotExist)
	})
	t.Run("fails with ErrNoStorage in a store of none", func(t *testing.T) {
		err := storage.Store{}.Write("slot", encoded(1))

		assert.ErrorIs(t, err, storage.ErrNoStorage)
		errorstest.AssertFields(t, err, map[string]any{"name": "slot"})
	})
	t.Run("keeps a save of every letter, digit, hyphen and underscore a name may hold", func(t *testing.T) {
		s := storage.At(place(t))
		name := "abcdefghijklmnopqrstuvwxyz-0123456789_"

		assert.NoError(t, s.Write(name, encoded(3)))
		assert.Equal(t, number(t, s, name), uint64(3))
	})
	for _, name := range invalidNames {
		t.Run("fails with ErrInvalidName to write or read "+strconv.Quote(name), func(t *testing.T) {
			s := storage.At(place(t))

			err := s.Write(name, encoded(1))
			assert.ErrorIs(t, err, storage.ErrInvalidName)
			errorstest.AssertFields(t, err, map[string]any{"name": name})
			_, err = s.Read(name)
			assert.ErrorIs(t, err, storage.ErrInvalidName)
		})
	}
	t.Run("keeps a save of a name of the most bytes, and of one that only begins as a device", func(t *testing.T) {
		s := storage.At(place(t))
		for _, name := range []string{strings.Repeat("a", 64), "console", "com10", "com0"} {
			assert.NoError(t, s.Write(name, encoded(4)))
		}
	})
	testWrite(t)
}

func TestStore_Delete(t *testing.T) {
	t.Run("deletes the save kept under the name alone", func(t *testing.T) {
		s := storage.At(place(t))
		assert.NoError(t, s.Write("first", encoded(1)))
		assert.NoError(t, s.Write("second", encoded(2)))
		assert.NoError(t, s.Delete("first"))

		_, err := s.Read("first")
		assert.ErrorIs(t, err, fs.ErrNotExist)
		assert.Equal(t, number(t, s, "second"), uint64(2))
	})
	t.Run("deletes nothing of a name of no save", func(t *testing.T) {
		assert.NoError(t, storage.At(place(t)).Delete("slot"))
	})
	t.Run("deletes nothing in a store of none", func(t *testing.T) {
		assert.NoError(t, storage.Store{}.Delete("slot"))
	})
	t.Run("fails with ErrInvalidName for a name no save is kept under", func(t *testing.T) {
		err := storage.At(place(t)).Delete("../slot")

		assert.ErrorIs(t, err, storage.ErrInvalidName)
		errorstest.AssertFields(t, err, map[string]any{"name": "../slot"})
	})
	testDelete(t)
}

// number returns the number the save kept under the name holds.
func number(t *testing.T, s storage.Store, name string) uint64 {
	t.Helper()
	d, err := s.Read(name)
	assert.NoError(t, err)
	n := d.Uint()
	assert.NoError(t, d.Err())

	return n
}

// encoded returns the encoder of a save of the number.
func encoded(number uint64) *save.Encoder {
	e := save.NewEncoder(1)
	e.Uint(number)

	return e
}

// invalidNames are names no save is kept under: none, of an upper-case letter, a separator, a dot,
// a colon, a question mark, a space or a letter past ASCII, a device name Windows reserves, and one
// byte too long.
var invalidNames = []string{
	"", "Slot", "../slot", "a/b", "a.b", "slot:1", "slot?", "slot 1", "slót",
	"con", "nul", "com1", "lpt9", strings.Repeat("a", 65),
}
