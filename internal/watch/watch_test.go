package watch_test

import (
	"testing"
	"testing/fstest"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/internal/watch"
)

func TestEvery(t *testing.T) {
	w := watch.Every(time.Second, fixtures())
	w.Add("a.png")

	assert.Empty(t, w.Advance(999*time.Millisecond))
}

func TestWatch_Add(t *testing.T) {
	t.Run("watches the file from its time now", func(t *testing.T) {
		files := fixtures()
		w := watch.Every(time.Second, files)
		w.Add("a.png")

		assert.Empty(t, w.Advance(time.Second))
	})
	t.Run("watches a path added twice once", func(t *testing.T) {
		files := fixtures()
		w := watch.Every(time.Second, files)
		w.Add("a.png")
		w.Add("a.png")
		touch(files, "a.png", 2)

		assert.Equal(t, w.Advance(time.Second), []string{"a.png"})
	})
	t.Run("watches a file that does not exist yet", func(t *testing.T) {
		files := fixtures()
		w := watch.Every(time.Second, files)
		w.Add("c.png")
		touch(files, "c.png", 1)

		assert.Equal(t, w.Advance(time.Second), []string{"c.png"})
	})
}

func TestWatch_Advance(t *testing.T) {
	t.Run("returns the files changed, in the order added", func(t *testing.T) {
		files := fixtures()
		w := watch.Every(time.Second, files)
		w.Add("b.wav")
		w.Add("a.png")
		touch(files, "a.png", 2)
		touch(files, "b.wav", 2)

		assert.Equal(t, w.Advance(time.Second), []string{"b.wav", "a.png"})
	})
	t.Run("returns a file once for one change", func(t *testing.T) {
		files := fixtures()
		w := watch.Every(time.Second, files)
		w.Add("a.png")
		touch(files, "a.png", 2)
		w.Advance(time.Second)

		assert.Empty(t, w.Advance(time.Second))
	})
	t.Run("looks once the elapsed time adds up to the interval", func(t *testing.T) {
		files := fixtures()
		w := watch.Every(time.Second, files)
		w.Add("a.png")
		touch(files, "a.png", 2)

		assert.Empty(t, w.Advance(600*time.Millisecond))
		assert.Empty(t, w.Advance(-time.Hour))
		assert.Equal(t, w.Advance(400*time.Millisecond), []string{"a.png"})
	})
	t.Run("counts the interval again from a look", func(t *testing.T) {
		files := fixtures()
		w := watch.Every(time.Second, files)
		w.Add("a.png")
		w.Advance(3 * time.Second)
		touch(files, "a.png", 2)

		assert.Empty(t, w.Advance(999*time.Millisecond))
		assert.Equal(t, w.Advance(time.Millisecond), []string{"a.png"})
	})
	t.Run("returns a file removed, and again as it returns", func(t *testing.T) {
		files := fixtures()
		w := watch.Every(time.Second, files)
		w.Add("a.png")
		delete(files, "a.png")

		assert.Equal(t, w.Advance(time.Second), []string{"a.png"})
		touch(files, "a.png", 3)
		assert.Equal(t, w.Advance(time.Second), []string{"a.png"})
	})
	t.Run("returns nothing of a file system that reports no time", func(t *testing.T) {
		files := fstest.MapFS{"a.png": {Data: []byte("a")}}
		w := watch.Every(time.Second, files)
		w.Add("a.png")
		files["a.png"] = &fstest.MapFile{Data: []byte("b")}

		assert.Empty(t, w.Advance(time.Second))
	})
	t.Run("returns nothing of no files", func(t *testing.T) {
		w := watch.Every(time.Second, nil)
		w.Add("a.png")

		assert.Empty(t, w.Advance(time.Second))
	})
	t.Run("returns nothing from the zero watch", func(t *testing.T) {
		var w watch.Watch

		assert.Empty(t, w.Advance(time.Second))
	})
}

func touch(files fstest.MapFS, path string, second int) {
	files[path] = &fstest.MapFile{Data: []byte(path), ModTime: time.Unix(int64(second), 0)}
}

func fixtures() fstest.MapFS {
	files := fstest.MapFS{}
	touch(files, "a.png", 1)
	touch(files, "b.wav", 1)

	return files
}
