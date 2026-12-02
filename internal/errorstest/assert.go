// Package errorstest asserts the fields of the errors the engine returns, for the tests of its
// packages.
package errorstest

import (
	"maps"

	"github.com/gravitton/assert"
	"github.com/gravitton/errors"
)

// AssertFields asserts that err holds an Error, the first errors.As finds, whose fields are
// expected, compared as a map so their order does not matter; an Error of no fields is an empty
// map.
func AssertFields(t assert.Testing, err error, expected map[string]any) bool {
	t.Helper()

	var found *errors.Error
	if !assert.ErrorAs(t, err, &found) {
		return false
	}

	return assert.Equal(t, maps.Collect(found.Fields()), expected)
}
