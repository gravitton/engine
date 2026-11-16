package drivertest

import (
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

// SkipVariable is the environment variable that, set to anything, skips the suite: for machines
// with no display to open a window on.
const SkipVariable = "DRIVERTEST_SKIP"

// Run runs the suite on the driver in a window of 128 by 128 device-independent pixels and returns
// what it found. It must be called on the main goroutine.
func Run(d driver.Driver) Outcome {
	if os.Getenv(SkipVariable) != "" {
		return Outcome{skipped: true}
	}
	if !d.Features().Capture {
		return Outcome{err: errors.New("drivertest: the driver does not capture, so nothing it draws can be checked")}
	}

	s := &suite{cases: cases()}
	err := d.Run(driver.Config{Title: "drivertest", Size: geom.Sz(2*side, 2*side)}, s)
	if err == nil && len(s.results) < len(s.cases) {
		err = fmt.Errorf("drivertest: the driver stopped after %d of %d cases", len(s.results), len(s.cases))
	}

	return Outcome{err: err, results: s.results}
}

// Outcome is what a run of the suite found.
type Outcome struct {
	skipped bool
	err     error
	results []result
}

// Pending returns the outcome of a suite that has not run, which reports as a failure.
func Pending() Outcome {
	return Outcome{err: errors.New("drivertest: the suite did not run; call Run from TestMain")}
}

// Report reports the outcome to the test: skipped while SkipVariable is set, a fatal error when
// the suite could not run to its end, and otherwise an error for every pixel that is not what the
// contract says, named for its case.
func (o Outcome) Report(t testing.TB) {
	t.Helper()

	switch {
	case o.skipped:
		t.Skipf("drivertest: %s is set", SkipVariable)
	case o.err != nil:
		t.Fatal(o.err)
	default:
		for _, r := range o.results {
			for _, failure := range r.failures {
				t.Errorf("%s: %s", r.name, failure)
			}
		}
	}
}

// result is what the check of a case found: every pixel that is not what the contract says.
type result struct {
	name     string
	failures []string
}
