// Package drivertest is the conformance suite of the driver contract: passing it is what makes an
// implementation of driver.Driver a driver, where implementing the interface is not.
//
// The suite runs the driver through frames that draw at the top-left of its screen, captures the
// screen after each case, and checks the pixels the contract fixes: clears, the origin and the
// centers of pixels, both windings, the white zero texture, texels, uploads, tints and
// premultiplied blending. It compares the colors alone, the alpha of a screen being the driver's
// own, within a tolerance of two in every channel. It needs a driver with Features.Capture and a
// screen of at least 64 by 64 pixels.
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
