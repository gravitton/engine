package raylib

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gravitton/engine/driver"
)

// audioBuffer is how many sample frames ahead of the speakers raylib asks for the stream.
const audioBuffer = 2048

// speaker plays a mixer through an audio stream of raylib on the device its function opens:
// raylib's, but for a test.
type speaker struct {
	open func() bool
}

// play opens the audio device and starts a stream of the mixer, pulled on the audio thread of
// raylib, and returns the function that stops it and closes the device, and true. When no device
// opens it plays nothing, the function does nothing, and it returns false.
func (s speaker) play(mixer driver.Mixer) (func(), bool) {
	if !s.open() {
		return func() {}, false
	}

	rl.SetAudioStreamBufferSizeDefault(audioBuffer)
	audio := rl.LoadAudioStream(driver.SampleRate, 32, 2)
	rl.SetAudioStreamCallback(audio, stream{mixer: mixer}.fill)
	rl.PlayAudioStream(audio)

	return func() {
		rl.StopAudioStream(audio)
		rl.UnloadAudioStream(audio)
		rl.CloseAudioDevice()
	}, true
}

// stream is the sound of a mixer as raylib asks for it.
type stream struct {
	mixer driver.Mixer
}

// fill fills the samples of the sample frames raylib asks for with the next sound of the mixer,
// asking nothing of it for none.
func (s stream) fill(samples []float32, _ int) {
	if len(samples) == 0 {
		return
	}

	s.mixer.Mix(samples)
}
