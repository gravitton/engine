// Package demo writes the pictures the READMEs of the examples show: a screenshot of a game and
// a screencast of a scripted run of it, both from the frames the headless driver draws in software.
// A test writes them only where the environment variable named by Variable is set, and skips
// otherwise.
package demo

import (
	"bytes"
	"io"
	"os"
	"testing"
)

// Variable is the environment variable that, set to anything, has the tests write the pictures.
const Variable = "DEMO"

// Encoder is a picture written to a file.
type Encoder interface {
	// Encode writes the picture to the writer.
	Encode(w io.Writer) error
}

// Skip skips the test unless the environment variable named by Variable is set.
func Skip(t testing.TB) {
	t.Helper()
	if os.Getenv(Variable) == "" {
		t.Skipf("demo: set %s to write the pictures", Variable)
	}
}

// Write writes the picture to the file at the path, failing the test where it cannot.
func Write(t testing.TB, path string, picture Encoder) {
	t.Helper()
	var buffer bytes.Buffer
	if err := picture.Encode(&buffer); err != nil {
		t.Fatalf("%s: %v", path, err)

		return
	}

	if err := os.WriteFile(path, buffer.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}
