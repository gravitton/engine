// Package drivertest is the conformance suite of the driver contract: passing it is what makes an
// implementation of driver.Driver a driver, where implementing the interface is not.
//
// The suite runs the driver through frames that draw at the top-left of its screen, captures the
// screen after each case, and checks the pixels the contract fixes: clears, the origin and the
// centers of pixels, both windings, the white zero texture, texels, uploads, targets drawn into and
// from, textures freed or never created, tints, premultiplied blending, every blend, clips, the
// linear filter and the effect. It compares the colors alone, the alpha of a screen being the
// driver's own, within a tolerance of two in every channel. It needs a driver with Features.Capture
// and a screen of at least 64 by 64 pixels. Of a driver with Features.Audio that says in
// Input.Audio the sound is heard, it checks too that the handler is mixed in whole sample frames,
// while the cases run or within five seconds after them, which the suite waits for a device slow to
// start; of one that says it is silent, that the handler is never mixed; and of a driver without
// the feature, that it never says the sound is heard. A driver that runs a frame after the handler
// quit fails.
//
// A driver runs on the main goroutine, where tests do not, so a driver runs the suite from its
// TestMain and reports from a test:
//
//	var outcome = drivertest.Pending()
//
//	func TestMain(m *testing.M) {
//		outcome = drivertest.Run(New())
//		os.Exit(m.Run())
//	}
//
//	func TestDriver(t *testing.T) {
//		outcome.Report(t)
//	}
package drivertest

import (
	"os"
	"testing"

	"github.com/gravitton/engine/driver"
	"github.com/gravitton/errors"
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

	s := &suite{cases: cases(), audible: d.Features().Audio}
	err := d.Run(driver.Config{Title: "drivertest", Size: geom.SzU(window)}, s)
	if err == nil && len(s.results) < len(s.cases) {
		err = errors.Newf("drivertest: the driver stopped after %d of %d cases", len(s.results), len(s.cases))
	}
	if err == nil && s.late > 0 {
		err = errors.Newf("drivertest: the driver ran %d frames after the handler quit", s.late)
	}
	switch {
	case s.audible && s.heard:
		s.results = append(s.results, s.audio())
	case s.audible:
		s.results = append(s.results, s.silent())
	case s.heard:
		s.results = append(s.results, s.unheard())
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
// the suite could not run to its end or ran beyond it, and otherwise an error for every pixel
// that is not what the contract says, named for its case.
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
