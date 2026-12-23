package audio

import (
	"encoding/binary"
	"io"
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

// QOAReader decodes a QOA file of one or two channels as it reads it, a frame at a time, into
// samples in the format of a Buffer. A file must state how many samples it holds, as one written
// whole does. Its errors are those of DecodeQOA.
type QOAReader struct {
	file      qoaReader
	format    qoaFormat
	frames    int
	remaining int
	frame     []float32
	at        int
	err       error
}

// NewQOAReader returns the reader of the QOA file the reader reads, its header and first frame
// read, and the error of a file whose header or first frame it does not decode.
func NewQOAReader(r io.Reader) (*QOAReader, error) {
	q := &QOAReader{}
	if err := q.Reset(r); err != nil {
		return nil, err
	}

	return q, nil
}

// SampleRate returns the number of sample frames per second.
func (q *QOAReader) SampleRate() int {
	return q.format.sampleRate
}

// Channels returns the number of samples in a sample frame: one, or two, left before right.
func (q *QOAReader) Channels() int {
	return q.format.channels
}

// Frames returns the number of sample frames the file states it holds.
func (q *QOAReader) Frames() int {
	return q.frames
}

// Read decodes the next sample frames into the samples, as many whole sample frames as they hold
// of those the file states, and returns the number of samples written. It returns io.EOF once it
// has written the last of them, and the error of a frame it does not decode, which it returns
// again from then on. Once its buffers have held the largest frame, it allocates nothing.
func (q *QOAReader) Read(samples []float32) (int, error) {
	written := 0
	for q.err == nil && written+q.format.channels <= len(samples) {
		if q.at == len(q.frame) && q.remaining == 0 {
			return written, io.EOF
		}
		if q.at == len(q.frame) {
			q.err = q.next()
			continue
		}

		count := min(len(samples)-written, len(q.frame)-q.at)
		count -= count % q.format.channels
		copy(samples[written:written+count], q.frame[q.at:])
		q.at += count
		written += count
	}

	return written, q.err
}

// Reset makes the reader a reader of the QOA file the reader reads, its buffers kept, its header
// and first frame read, and returns the error of a file whose header or first frame it does not
// decode, after which Read returns it.
func (q *QOAReader) Reset(r io.Reader) error {
	q.file.source = source{reader: r}
	q.format = qoaFormat{}
	q.frame = q.frame[:0]
	q.at = 0
	q.err = nil

	samples, err := q.file.header()
	if err != nil {
		q.err = err
		return err
	}
	frame, err := q.file.frame(&q.format, q.frame)
	if err != nil {
		q.err = err
		return err
	}

	q.frames = samples
	q.remaining = samples * q.format.channels
	q.take(frame)

	return nil
}

// next decodes the next frame.
func (q *QOAReader) next() error {
	frame, err := q.file.frame(&q.format, q.frame)
	if err != nil {
		return err
	}
	q.take(frame)

	return nil
}

// take gives the samples of a frame decoded next, cut to those the file states it holds.
func (q *QOAReader) take(frame []float32) {
	q.frame = frame[:min(len(frame), q.remaining)]
	q.remaining -= len(q.frame)
	q.at = 0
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

// frame reads the next frame into the samples, grown to hold the largest frame of its format, and
// returns them. The first frame sets the format, and every other must keep it.
func (q *qoaReader) frame(format *qoaFormat, samples []float32) ([]float32, error) {
	var header [qoaFrameHeaderSize]byte
	if err := q.read(header[:]); err != nil {
		return nil, q.failWith(ErrTruncatedQOA, err, "frame header")
	}
	channels := int(header[0])
	sampleRate := int(header[1])<<16 | int(header[2])<<8 | int(header[3])
	count := int(binary.BigEndian.Uint16(header[4:6]))
	size := int(binary.BigEndian.Uint16(header[6:8]))

	if err := q.format(format, channels, sampleRate, count); err != nil {
		return nil, err
	}
	sliceCount := (count + qoaSliceLength - 1) / qoaSliceLength
	stateSize := qoaStateSize * channels
	if sliceCount > qoaSlicesPerFrame || size < qoaFrameHeaderSize+stateSize+8*sliceCount*channels {
		return nil, q.fail(ErrInvalidQOA, "frame too small for its slices").WithField("size", size)
	}

	largest := stateSize + 8*qoaSlicesPerFrame*channels
	q.body = slices.Grow(q.body[:0], max(size-qoaFrameHeaderSize, largest))[:size-qoaFrameHeaderSize]
	if err := q.read(q.body); err != nil {
		return nil, q.failWith(ErrTruncatedQOA, err, "frame")
	}

	samples = slices.Grow(samples[:0], qoaSliceLength*qoaSlicesPerFrame*channels)[:count*channels]
	for c := range channels {
		state := qoaStateOf(q.body[qoaStateSize*c:])
		for slice := range sliceCount {
			at := stateSize + 8*(slice*channels+c)
			state.decode(binary.BigEndian.Uint64(q.body[at:]), samples, slice, channels, c)
		}
	}

	return samples, nil
}

// format checks the format of a frame: the first sets the format, and every other keeps it.
func (q *qoaReader) format(format *qoaFormat, channels, sampleRate, samples int) error {
	switch {
	case channels == 0 || sampleRate == 0 || samples == 0:
		return q.fail(ErrInvalidQOA, "frame of no channel, sample rate or sample")
	case format.channels == 0 && channels > 2:
		return q.fail(ErrUnsupportedQOA, "another number of channels").WithField("channels", channels)
	case format.channels == 0 && sampleRate < minSampleRate:
		return q.fail(ErrUnsupportedQOA, "sample rate too low").WithField("rate", sampleRate)
	case format.channels == 0:
		*format = qoaFormat{channels: channels, sampleRate: sampleRate}
		return nil
	case channels != format.channels || sampleRate != format.sampleRate:
		return q.fail(ErrInvalidQOA, "frame of another format")
	default:
		return nil
	}
}

// qoaFormat is the number of channels and the sample rate of a QOA file, both zero before its
// first frame.
type qoaFormat struct {
	channels   int
	sampleRate int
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
