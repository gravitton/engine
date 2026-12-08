// Package driver is the contract between the engine and the driver underneath it, which owns the
// window and the frame loop.
//
// A [Driver] runs a [Handler], calling it once per display frame. Everything crossing the seam is
// plain data: one [Input] in, one [Frame] out. Only package main picks a driver, by constructing
// it; everything else names this package alone. A driver may live in any module, since this
// package is all it implements.
//
// The contract fixes these conventions:
//   - [Driver.Run] blocks on the calling goroutine, which must be the main one.
//   - A driver keeps one [Input] and one [Frame] for its lifetime and passes them to every call
//     of [Handler.Frame], so their slices keep their capacity and the steady-state frame
//     allocates nothing.
//   - A driver hands every call the frame as the previous call left it, and never resets it;
//     the handler does, with [Frame.Reset].
//   - Everything a [Frame] holds is borrowed until the next call of [Handler.Frame]; the driver
//     applies the frame after the call returns.
//   - Colors are premultiplied alpha, as [image/color.RGBA] is, pixels included.
//   - Textures are named, and draws filtered, changed and blended, in the values of package draw,
//     never one of its None values. Texture IDs are assigned by the handler, and a texture is
//     created before the uploads and draws of its frame. An upload and a draw of a texture never
//     created are skipped. Texels are counted from the top-left of the texture, not normalized.
//   - The input devices are reported as they are at the frame, and the wheel as it scrolled since
//     the previous one, in the values of package input, the key at a position named the same
//     whatever the layout of the keyboard.
//   - A driver with audio plays a [Mixer] it runs, pulling its sound on a goroutine of its own as
//     the device needs it, interleaved stereo float32 at [SampleRate]. On a machine with no
//     audio device it either plays the mixer silent or returns an error from Run, as its own
//     documentation says.
//   - The driver alone reads the wall clock, into [Input.Elapsed]; a handler counts on nothing
//     else for time.
package driver
