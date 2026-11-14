// Package headless is a driver with no window, for tests and tools. Input is scripted: a test
// sets Driver.Input, runs or steps frames, and inspects Driver.Frame. A frame of the driver New
// returns lasts a sixtieth of a second unless a test sets another Input.Elapsed.
package headless
