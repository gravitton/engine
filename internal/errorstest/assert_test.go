package errorstest_test

import (
	"fmt"
	"io"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/internal/errorstest"
	"github.com/gravitton/errors"
)

func TestAssertFields(t *testing.T) {
	t.Run("passes the fields, in any order", func(t *testing.T) {
		recorder := &recorder{}
		err := errors.Wrap(io.EOF).WithField("a", 1).WithField("b", "two")

		assert.True(t, errorstest.AssertFields(recorder, err, map[string]any{"b": "two", "a": 1}))
		assert.Empty(t, recorder.failures)
	})
	t.Run("passes no fields as an empty map", func(t *testing.T) {
		recorder := &recorder{}

		assert.True(t, errorstest.AssertFields(recorder, errors.Wrap(io.EOF), map[string]any{}))
		assert.Empty(t, recorder.failures)
	})
	t.Run("fails other fields", func(t *testing.T) {
		recorder := &recorder{}

		assert.False(t, errorstest.AssertFields(recorder, errors.Wrap(io.EOF).WithField("a", 1), map[string]any{"a": 2}))
		assert.Length(t, recorder.failures, 1)
	})
	t.Run("fails an error that holds no Error", func(t *testing.T) {
		recorder := &recorder{}

		assert.False(t, errorstest.AssertFields(recorder, io.EOF, map[string]any{}))
		assert.Length(t, recorder.failures, 1)
	})
}

type recorder struct {
	failures []string
}

func (r *recorder) Helper() {
}

func (r *recorder) Errorf(format string, args ...any) {
	r.failures = append(r.failures, fmt.Sprintf(format, args...))
}
