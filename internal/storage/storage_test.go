package storage_test

import (
	"io/fs"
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
	testWrite(t)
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
