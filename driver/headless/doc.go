// Package headless is a driver with no window, for tests and tools. Input is scripted: a test
// sets Driver.Input, runs or steps frames, and inspects Driver.Frame. A frame of the driver New
// returns lasts a sixtieth of a second unless a test sets another Input.Elapsed.
//
// A handler that is a driver.Mixer is mixed after each of its frames, on the goroutine running it,
// for as long as the frame lasted, into Driver.Samples.
//
// The screen of a frame is drawn only when it asks for a screenshot, on a screen of the size of
// Input.Screen, and what a target was drawn with only once a screenshot or a draw from the target
// reads it, so a test that reads no pixels draws none but the targets drawn from. Both are drawn in
// software: each pixel within the clip covered at its center, the texture sampled by the filter,
// and the colors changed by the effect and blended in floating point and rounded to bytes once.
package headless
