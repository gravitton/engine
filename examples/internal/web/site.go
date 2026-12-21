package main

import (
	"bytes"
	"compress/gzip"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/gravitton/errors"
)

// build writes the site of the games of the examples in the directory into out: the pages, the
// picture of every game as its demo drew it, the runtime and every game compiled, and returns the
// errors of all the games that fail to build, in no order to rely on.
func build(examples, out string) error {
	games, err := gamesIn(examples)
	if err != nil {
		return err
	}
	if err := reset(out); err != nil {
		return err
	}
	if err := writePages(out, games); err != nil {
		return err
	}
	for _, g := range games {
		if err := g.copyPicture(examples, out); err != nil {
			return err
		}
	}
	if err := copyRuntime(out); err != nil {
		return err
	}

	return compileAll(examples, out, games)
}

// reset deletes the directory of the site, and fails for one that holds anything but a site written
// before, so a mistaken path deletes nothing else.
func reset(out string) error {
	entries, err := os.ReadDir(out)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return errors.Wrap(err)
	}
	site := exists(filepath.Join(out, "index.html")) && exists(filepath.Join(out, "wasm_exec.js"))
	if len(entries) > 0 && !site {
		return errors.New("web: a directory not of a site").WithField("directory", out)
	}

	if err := os.RemoveAll(out); err != nil {
		return errors.Wrap(err)
	}

	return nil
}

// compileAll builds every game for a browser into its directory of the site, as many at once as
// there are processors, stripped of its symbols and its paths.
func compileAll(examples, out string, games []game) error {
	var (
		wait   sync.WaitGroup
		failed = errors.NewMulti()
		lock   sync.Mutex
		slots  = make(chan struct{}, runtime.NumCPU())
	)
	for _, g := range games {
		wait.Go(func() {
			slots <- struct{}{}
			defer func() {
				<-slots
			}()

			if err := g.compile(examples, out); err != nil {
				lock.Lock()
				failed.Add(err)
				lock.Unlock()
			}
		})
	}
	wait.Wait()

	return failed.ErrorOrNil()
}

// copyRuntime copies the JavaScript that runs Go's WebAssembly, of the Go that builds the games,
// to the root of the site.
func copyRuntime(out string) error {
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return errors.Wrap(err)
	}
	data, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(root)), "lib", "wasm", "wasm_exec.js"))
	if err != nil {
		return errors.Wrap(err)
	}

	if err := os.WriteFile(filepath.Join(out, "wasm_exec.js"), data, 0o644); err != nil {
		return errors.Wrap(err)
	}

	return nil
}

// compile builds the game for a browser into game.wasm.gz of its directory of the site, compressed
// as far as gzip goes, since a site holds every game, and returns the error of the build with what
// the compiler printed.
func (g game) compile(examples, out string) error {
	target := filepath.Join(out, filepath.FromSlash(g.Dir), "game.wasm")
	command := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", target, "./"+g.Dir)
	command.Dir = examples
	command.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	var printed bytes.Buffer
	command.Stdout, command.Stderr = &printed, &printed

	if err := command.Run(); err != nil {
		return errors.New("web: a game failed to build").WithField("game", g.Dir).WithField("output", printed.String()).WithCause(err)
	}

	return g.compress(target)
}

// compress replaces the file of the path with its gzip beside it, named with .gz after it.
func (g game) compress(name string) error {
	data, err := os.ReadFile(name)
	if err != nil {
		return errors.Wrap(err)
	}
	var compressed bytes.Buffer
	writer, _ := gzip.NewWriterLevel(&compressed, gzip.BestCompression)
	if _, err := writer.Write(data); err != nil {
		return errors.Wrap(err)
	}
	if err := writer.Close(); err != nil {
		return errors.Wrap(err)
	}
	if err := os.WriteFile(name+".gz", compressed.Bytes(), 0o644); err != nil {
		return errors.Wrap(err)
	}
	if err := os.Remove(name); err != nil {
		return errors.Wrap(err)
	}

	return nil
}
