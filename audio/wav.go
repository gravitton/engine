package audio

import (
	"encoding/binary"
	"math"
)

const (
	wavFormatPCM        = 1
	wavFormatFloat      = 3
	wavFormatExtensible = 0xFFFE
)

// wavFormat is the format chunk of a wave file, as far as DecodeWAV reads it.
type wavFormat struct {
	encoding   uint16
	channels   int
	sampleRate int
	bits       int
}

// wavReader reads a wave file chunk by chunk.
type wavReader struct {
	source
}

// header reads the RIFF header of a wave file.
func (w *wavReader) header() error {
	var header [12]byte
	if err := w.read(header[:]); err != nil {
		return w.failWith(ErrNotWAV, err, "no header")
	}
	if string(header[0:4]) != "RIFF" || string(header[8:12]) != "WAVE" {
		return w.fail(ErrNotWAV, "no RIFF WAVE header")
	}

	return nil
}

// chunk reads the header of the next chunk: its identifier and the size of its body.
func (w *wavReader) chunk() (string, uint32, error) {
	var header [8]byte
	if err := w.read(header[:]); err != nil {
		return "", 0, w.failWith(ErrTruncatedWAV, err, "no data chunk")
	}

	return string(header[0:4]), binary.LittleEndian.Uint32(header[4:8]), nil
}

// format reads the body of a format chunk of the size.
func (w *wavReader) format(size uint32) (wavFormat, error) {
	var body [40]byte
	if size < 16 || size > uint32(len(body)) {
		return wavFormat{}, w.fail(ErrUnsupportedWAV, "format chunk of another size").WithField("size", size)
	}
	if err := w.read(body[:size]); err != nil {
		return wavFormat{}, w.failWith(ErrTruncatedWAV, err, "format chunk")
	}
	if err := w.pad(size); err != nil {
		return wavFormat{}, err
	}

	f := wavFormat{
		encoding:   binary.LittleEndian.Uint16(body[0:2]),
		channels:   int(binary.LittleEndian.Uint16(body[2:4])),
		sampleRate: int(binary.LittleEndian.Uint32(body[4:8])),
		bits:       int(binary.LittleEndian.Uint16(body[14:16])),
	}
	if f.encoding == wavFormatExtensible && size >= 26 {
		f.encoding = binary.LittleEndian.Uint16(body[24:26])
	}

	switch {
	case f.channels < 1 || f.channels > 2:
		return wavFormat{}, w.fail(ErrUnsupportedWAV, "another number of channels").WithField("channels", f.channels)
	case f.sampleRate < minSampleRate:
		return wavFormat{}, w.fail(ErrUnsupportedWAV, "sample rate too low").WithField("rate", f.sampleRate)
	case f.decoder() == nil:
		return wavFormat{}, w.fail(ErrUnsupportedWAV, "another encoding").WithField("encoding", f.encoding).WithField("bits", f.bits)
	}

	return f, nil
}

// data reads the body of a data chunk of the size into the buffer of the format.
func (w *wavReader) data(f wavFormat, size uint32) (Buffer, error) {
	bytes, err := w.readSized(int64(size))
	if err != nil {
		return Buffer{}, w.failWith(ErrTruncatedWAV, err, "data chunk")
	}

	width := f.bits / 8
	frames := len(bytes) / (width * f.channels)

	return Buffer{SampleRate: f.sampleRate, Channels: f.channels, Samples: f.samples(bytes[:frames*width*f.channels])}, nil
}

// skipChunk reads past the body of a chunk of the size that DecodeWAV does not read.
func (w *wavReader) skipChunk(size uint32) error {
	if err := w.skip(int64(size)); err != nil {
		return w.failWith(ErrTruncatedWAV, err, "chunk")
	}

	return w.pad(size)
}

// pad reads the byte that follows a body of an odd size.
func (w *wavReader) pad(size uint32) error {
	if size%2 == 0 {
		return nil
	}

	var pad [1]byte
	if err := w.read(pad[:]); err != nil {
		return w.failWith(ErrTruncatedWAV, err, "padding")
	}

	return nil
}

// decoder returns the decoding of one sample of the encoding and bits of the format, nil for those
// DecodeWAV does not decode.
func (f wavFormat) decoder() func(bytes []byte) float32 {
	switch {
	case f.encoding == wavFormatPCM && f.bits == 8:
		return f.sample8
	case f.encoding == wavFormatPCM && f.bits == 16:
		return f.sample16
	case f.encoding == wavFormatPCM && f.bits == 24:
		return f.sample24
	case f.encoding == wavFormatPCM && f.bits == 32:
		return f.sample32
	case f.encoding == wavFormatFloat && f.bits == 32:
		return f.sampleFloat
	default:
		return nil
	}
}

// samples returns the samples of the bytes of whole sample frames of the format.
func (f wavFormat) samples(bytes []byte) []float32 {
	decode := f.decoder()
	width := f.bits / 8
	samples := make([]float32, len(bytes)/width)
	for i := range samples {
		samples[i] = decode(bytes[i*width : (i+1)*width])
	}

	return samples
}

// sample8 returns the sample of an unsigned byte, silence at its middle.
func (f wavFormat) sample8(bytes []byte) float32 {
	return (float32(bytes[0]) - 128) / 128
}

// sample16 returns the sample of a signed integer of two bytes.
func (f wavFormat) sample16(bytes []byte) float32 {
	return float32(int16(binary.LittleEndian.Uint16(bytes))) / (1 << 15)
}

// sample24 returns the sample of a signed integer of three bytes.
func (f wavFormat) sample24(bytes []byte) float32 {
	return float32(int32(bytes[0])|int32(bytes[1])<<8|int32(int8(bytes[2]))<<16) / (1 << 23)
}

// sample32 returns the sample of a signed integer of four bytes.
func (f wavFormat) sample32(bytes []byte) float32 {
	return float32(int32(binary.LittleEndian.Uint32(bytes))) / (1 << 31)
}

// sampleFloat returns the sample of a float of four bytes.
func (f wavFormat) sampleFloat(bytes []byte) float32 {
	return math.Float32frombits(binary.LittleEndian.Uint32(bytes))
}
