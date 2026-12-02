package audio

import (
	"encoding/binary"
	"slices"

	geom "github.com/gravitton/geometry"
)

const (
	qoaSliceLength     = 20
	qoaSlicesPerFrame  = 256
	qoaFrameHeaderSize = 8
	qoaStateSize       = 16
)

// qoaDequantization holds, for each scalefactor and quantized residual of a slice, the residual it
// stands for, as the format lists them.
var qoaDequantization = [16][8]int32{
	{1, -1, 3, -3, 5, -5, 7, -7},
	{5, -5, 18, -18, 32, -32, 49, -49},
	{16, -16, 53, -53, 95, -95, 147, -147},
	{34, -34, 113, -113, 203, -203, 315, -315},
	{63, -63, 210, -210, 378, -378, 588, -588},
	{104, -104, 345, -345, 621, -621, 966, -966},
	{158, -158, 528, -528, 950, -950, 1477, -1477},
	{228, -228, 760, -760, 1368, -1368, 2128, -2128},
	{316, -316, 1053, -1053, 1895, -1895, 2947, -2947},
	{422, -422, 1405, -1405, 2529, -2529, 3934, -3934},
	{548, -548, 1828, -1828, 3290, -3290, 5117, -5117},
	{696, -696, 2320, -2320, 4176, -4176, 6496, -6496},
	{868, -868, 2893, -2893, 5207, -5207, 8099, -8099},
	{1064, -1064, 3548, -3548, 6386, -6386, 9933, -9933},
	{1286, -1286, 4288, -4288, 7718, -7718, 12005, -12005},
	{1536, -1536, 5120, -5120, 9216, -9216, 14336, -14336},
}

// qoaReader reads a QOA file frame by frame, keeping the body of a frame to read the next into.
type qoaReader struct {
	source
	body []byte
}

// header reads the file header and returns the number of samples per channel it states.
func (q *qoaReader) header() (int, error) {
	var header [8]byte
	if err := q.read(header[:]); err != nil {
		return 0, q.failWith(ErrNotQOA, err, "no header")
	}
	if string(header[0:4]) != "qoaf" {
		return 0, q.fail(ErrNotQOA, "no qoaf magic")
	}

	samples := int(binary.BigEndian.Uint32(header[4:8]))
	if samples == 0 {
		return 0, q.fail(ErrUnsupportedQOA, "streamed with no count of samples")
	}

	return samples, nil
}

// frame reads the next frame, appends its samples to the buffer, whose format the first frame
// sets and every other must keep, and returns the number of samples per channel it held.
func (q *qoaReader) frame(buffer *Buffer) (int, error) {
	var header [qoaFrameHeaderSize]byte
	if err := q.read(header[:]); err != nil {
		return 0, q.failWith(ErrTruncatedQOA, err, "frame header")
	}
	channels := int(header[0])
	sampleRate := int(header[1])<<16 | int(header[2])<<8 | int(header[3])
	samples := int(binary.BigEndian.Uint16(header[4:6]))
	size := int(binary.BigEndian.Uint16(header[6:8]))

	if err := q.format(buffer, channels, sampleRate, samples); err != nil {
		return 0, err
	}
	sliceCount := (samples + qoaSliceLength - 1) / qoaSliceLength
	stateSize := qoaStateSize * channels
	if sliceCount > qoaSlicesPerFrame || size < qoaFrameHeaderSize+stateSize+8*sliceCount*channels {
		return 0, q.fail(ErrInvalidQOA, "frame too small for its slices").WithField("size", size)
	}

	q.body = slices.Grow(q.body[:0], size-qoaFrameHeaderSize)[:size-qoaFrameHeaderSize]
	if err := q.read(q.body); err != nil {
		return 0, q.failWith(ErrTruncatedQOA, err, "frame")
	}

	start := len(buffer.Samples)
	buffer.Samples = slices.Grow(buffer.Samples, samples*channels)[:start+samples*channels]
	for c := range channels {
		state := qoaStateOf(q.body[qoaStateSize*c:])
		for slice := range sliceCount {
			at := stateSize + 8*(slice*channels+c)
			state.decode(binary.BigEndian.Uint64(q.body[at:]), buffer.Samples[start:], slice, channels, c)
		}
	}

	return samples, nil
}

// format checks the format of a frame: the first sets the buffer's, and every other keeps it.
func (q *qoaReader) format(buffer *Buffer, channels, sampleRate, samples int) error {
	switch {
	case channels == 0 || sampleRate == 0 || samples == 0:
		return q.fail(ErrInvalidQOA, "frame of no channel, sample rate or sample")
	case buffer.Channels == 0 && channels > 2:
		return q.fail(ErrUnsupportedQOA, "another number of channels").WithField("channels", channels)
	case buffer.Channels == 0:
		buffer.Channels, buffer.SampleRate = channels, sampleRate
		return nil
	case channels != buffer.Channels || sampleRate != buffer.SampleRate:
		return q.fail(ErrInvalidQOA, "frame of another format")
	default:
		return nil
	}
}

// qoaState is the predictor of one channel: its four last samples, the most recent last, and the
// weight of each in the prediction of the next.
type qoaState struct {
	history [4]int32
	weights [4]int32
}

// qoaStateOf returns the state a frame stores for a channel: four samples and four weights, each a
// big-endian int16.
func qoaStateOf(bytes []byte) qoaState {
	var state qoaState
	for i := range 4 {
		state.history[i] = int32(int16(binary.BigEndian.Uint16(bytes[2*i:])))
		state.weights[i] = int32(int16(binary.BigEndian.Uint16(bytes[8+2*i:])))
	}

	return state
}

// decode writes the samples of the slice of the index of one channel into the interleaved samples
// of its frame, as many as the frame holds of it, and moves the state on by them.
func (s *qoaState) decode(slice uint64, samples []float32, index, channels, channel int) {
	scalefactor := slice >> 60
	residuals := slice << 4
	frames := len(samples) / channels
	for i := index * qoaSliceLength; i < min((index+1)*qoaSliceLength, frames); i++ {
		residual := qoaDequantization[scalefactor][residuals>>61]
		residuals <<= 3
		sample := geom.Clamp(s.predict()+residual, -32768, 32767)
		samples[i*channels+channel] = float32(sample) / (1 << 15)
		s.update(sample, residual)
	}
}

// predict returns the next sample the state predicts.
func (s *qoaState) predict() int32 {
	var prediction int32
	for i := range 4 {
		prediction += s.weights[i] * s.history[i]
	}

	return prediction >> 13
}

// update moves the weights by the residual, each toward the sign of its sample, and the history on
// by the sample.
func (s *qoaState) update(sample, residual int32) {
	delta := residual >> 4
	for i := range 4 {
		if s.history[i] < 0 {
			s.weights[i] -= delta
			continue
		}
		s.weights[i] += delta
	}
	copy(s.history[:3], s.history[1:])
	s.history[3] = sample
}
