package storage_test

import (
	"encoding/base64"
	"strconv"
	"syscall/js"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/internal/storage"
	"github.com/gravitton/engine/save"
	"github.com/gravitton/errors/errorstest"
)

// testRead runs the sections of Store.Read that only the local storage has.
func testRead(t *testing.T) {
	t.Run("fails with save.ErrNotSave for an item that is not base64", func(t *testing.T) {
		items := localStorage(t, memory)
		items.Call("setItem", "game/slot", "not base64!")

		_, err := storage.At("game").Read("slot")
		assert.ErrorIs(t, err, save.ErrNotSave)
		errorstest.AssertFields(t, err, map[string]any{"reason": "not base64", "name": "slot"})
	})
	t.Run("fails with save.ErrNotSave for an item that is not a save", func(t *testing.T) {
		items := localStorage(t, memory)
		items.Call("setItem", "game/slot", "c2xvdA==")

		_, err := storage.At("game").Read("slot")
		assert.ErrorIs(t, err, save.ErrNotSave)
	})
	t.Run("fails with ErrNoStorage in a page of no local storage", func(t *testing.T) {
		localStorage(t, "undefined")

		_, err := storage.At("game").Read("slot")
		assert.ErrorIs(t, err, storage.ErrNoStorage)
		errorstest.AssertFields(t, err, map[string]any{"name": "slot"})
	})
	t.Run("fails with the exception the local storage throws", func(t *testing.T) {
		localStorage(t, throwing)

		_, err := storage.At("game").Read("slot")
		assert.ErrorContains(t, err, "storage is not allowed")
		errorstest.AssertFields(t, err, map[string]any{"name": "slot"})
	})
	t.Run("fails with the exception a page that may not use its local storage throws", func(t *testing.T) {
		js.Global().Call("eval", "Object.defineProperty(globalThis, 'localStorage', {get() { throw new Error('access is denied') }, configurable: true})")
		t.Cleanup(func() {
			js.Global().Call("eval", "delete globalThis.localStorage")
		})

		_, err := storage.At("game").Read("slot")
		assert.ErrorContains(t, err, "access is denied")
		errorstest.AssertFields(t, err, map[string]any{"name": "slot"})
	})
	t.Run("fails with the error of a local storage that is not an object", func(t *testing.T) {
		localStorage(t, "1")

		_, err := storage.At("game").Read("slot")
		assert.Error(t, err)
		errorstest.AssertFields(t, err, map[string]any{"name": "slot"})
	})
}

// testWrite runs the sections of Store.Write that only the local storage has.
func testWrite(t *testing.T) {
	t.Run("keeps the bytes of the save in base64 under the place and the name", func(t *testing.T) {
		items := localStorage(t, memory)
		assert.NoError(t, storage.At("game").Write("slot", encoded(3)))

		data, _ := encoded(3).AppendBinary(nil)
		assert.Equal(t, items.Call("getItem", "game/slot").String(), base64.StdEncoding.EncodeToString(data))
	})
	t.Run("fails with ErrNoStorage in a page of no local storage", func(t *testing.T) {
		localStorage(t, "undefined")

		assert.ErrorIs(t, storage.At("game").Write("slot", encoded(1)), storage.ErrNoStorage)
	})
	t.Run("fails with the exception the local storage throws", func(t *testing.T) {
		localStorage(t, throwing)

		assert.ErrorContains(t, storage.At("game").Write("slot", encoded(1)), "storage is full")
	})
}

// testDelete runs the sections of Store.Delete that only the local storage has.
func testDelete(t *testing.T) {
	t.Run("fails with ErrNoStorage in a page of no local storage", func(t *testing.T) {
		localStorage(t, "undefined")

		assert.ErrorIs(t, storage.At("game").Delete("slot"), storage.ErrNoStorage)
	})
	t.Run("fails with the exception the local storage throws", func(t *testing.T) {
		localStorage(t, throwing)

		assert.ErrorContains(t, storage.At("game").Delete("slot"), "storage is not allowed")
	})
}

// localStorage makes the value of the JavaScript expression the local storage of the page while
// the test runs, and returns it.
func localStorage(t *testing.T, expression string) js.Value {
	t.Helper()
	define := "Object.defineProperty(globalThis, 'localStorage', {value: " + expression + ", configurable: true, writable: true}).localStorage"
	value := js.Global().Call("eval", define)
	t.Cleanup(func() {
		js.Global().Call("eval", "delete globalThis.localStorage")
	})

	return value
}

// place returns a place of the test no save is kept in yet, in a local storage of its own.
func place(t *testing.T) string {
	localStorage(t, memory)
	places++

	return "game-" + strconv.Itoa(places)
}

// places counts the places the tests have kept saves in.
var places int

const (
	// memory is a local storage that keeps its items while the test runs.
	memory = "(() => { const items = new Map(); return {getItem: (key) => items.has(key) ? items.get(key) : null, setItem: (key, value) => { items.set(key, String(value)) }, removeItem: (key) => { items.delete(key) }} })()"
	// throwing is a local storage that throws on every call.
	throwing = "{getItem() { throw new Error('storage is not allowed') }, removeItem() { throw new Error('storage is not allowed') }, setItem() { throw new Error('storage is full') }}"
)
