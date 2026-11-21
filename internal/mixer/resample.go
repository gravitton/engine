package mixer

import "github.com/gravitton/engine/audio"

// Resample returns the samples of the buffer in stereo at the rate, both channels of a mono
// buffer alike, each frame between the two of the buffer nearest it in time, a NaN sample taken as
// silence and an infinite one as the loudest of its sign, and no samples for a buffer of none. The
// buffer has one or two channels and a sample rate. It allocates the samples it returns.
func Resample(buffer audio.Buffer, rate int) []float32 {
	frames := buffer.Frames()
	if frames == 0 {
		return []float32{}
	}

	count := (int64(frames)*int64(rate) + int64(buffer.SampleRate) - 1) / int64(buffer.SampleRate)
	samples := make([]float32, 2*count)
	step := float64(buffer.SampleRate) / float64(rate)
	for i := range int(count) {
		at := float64(float64(i) * step)
		first := min(int(at), frames-1)
		second := min(first+1, frames-1)
		t := float32(at - float64(first))
		for channel := range 2 {
			source := channel % buffer.Channels
			from := finite(buffer.Samples[first*buffer.Channels+source])
			to := finite(buffer.Samples[second*buffer.Channels+source])
			samples[2*i+channel] = from + float32((to-from)*t)
		}
	}

	return samples
}
