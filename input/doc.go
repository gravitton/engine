// Package input holds the values of input: the keys and the mouse buttons, the sets of them a
// driver reports held at every display frame, and the state of input a tick sees, device by device.
//
// Every value is plain data of a fixed size, so the input of a frame is recorded as it is. A
// [Set] is a value: every method returns a new set and leaves the receiver as it was. The zero
// value of an enum, such as [KeyNone], is the absence of one, which a [Set] never holds.
package input
