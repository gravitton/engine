// Package synth makes sound from tones, so a game has effects and music before it has a file of
// either: a [Tone] is a wave of a [Shape] that glides from one frequency to another under an
// envelope, a [Track] is what tones are added to, with an echo over them, and [Track.Buffer] is
// what the engine loads as a clip.
//
//	blip := synth.Effect(synth.Tone{From: 520, To: 1040, Length: 0.12, Attack: 0.01, Level: 0.2})
//	clip := services.Audio.Load(blip.Buffer())
//
// Times are in seconds, frequencies in hertz, and a level is the peak of a wave where 1 is the full
// scale; a mix of tones may pass it, and is not kept within.
//
// A track is made as a game starts and not in a tick: it takes a while, and a sample may differ in
// its last bits between architectures. A track makes the same samples each time on one of them.
//
// Every tone added allocates nothing; a track allocates its samples, and an echo a copy of them.
// Seconds below zero or not finite are none, and nothing here panics for a track that fits in
// memory.
package synth
