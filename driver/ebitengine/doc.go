// Package ebitengine is the driver over Ebitengine. It updates and draws once per display frame,
// and forwards a close of the window as a request. It plays a handler that is a
// driver.Mixer, pulled on the audio goroutine of Ebitengine a few hundredths of a second ahead.
//
// Ebitengine runs once per process, so Driver.Run may be called once. It is pure Go on Windows and
// macOS, and needs cgo with the X11 and OpenGL headers on Linux.
package ebitengine
