// Package headless is a driver with no window, for tests and tools. Input is scripted: a test
// sets Driver.Input, runs or steps frames, and inspects Driver.Frame. A frame of the driver New
// returns lasts a sixtieth of a second unless a test sets another Input.Elapsed.
//
// A frame is drawn only when it asks for a capture, in software, on a screen of the size of
// Input.Screen: each pixel covered at its center, a texel taken from the nearest, and the colors
// blended in floating point and rounded to bytes once.
package headless
