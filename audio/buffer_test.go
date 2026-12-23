package audio_test

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"os"
	"testing"
	"testing/iotest"

	"github.com/gravitton/errors/errorstest"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/errors"
)

func TestDecodeWAV(t *testing.T) {
	t.Run("decodes unsigned bytes", func(t *testing.T) {
		buffer, err := decode(wav(format(1, 1, 8000, 8), chunk("data", []byte{0, 128, 192})))

		assert.NoError(t, err)
		assert.Equal(t, buffer, audio.Buffer{SampleRate: 8000, Channels: 1, Samples: []float32{-1, 0, 0.5}})
	})
	t.Run("decodes integers of two bytes", func(t *testing.T) {
		buffer, err := decode(wav(format(1, 2, 44100, 16), chunk("data", le16(-32768, 16384, 0, 32767))))

		assert.NoError(t, err)
		assert.Equal(t, buffer, audio.Buffer{SampleRate: 44100, Channels: 2, Samples: []float32{-1, 0.5, 0, 32767.0 / 32768}})
	})
	t.Run("decodes integers of three bytes", func(t *testing.T) {
		buffer, err := decode(wav(format(1, 1, 48000, 24), chunk("data", []byte{0, 0, 0x80, 0, 0, 0x40})))

		assert.NoError(t, err)
		assert.Equal(t, buffer.Samples, []float32{-1, 0.5})
	})
	t.Run("decodes integers of four bytes", func(t *testing.T) {
		buffer, err := decode(wav(format(1, 1, 48000, 32), chunk("data", le32(math.MinInt32, 1<<30))))

		assert.NoError(t, err)
		assert.Equal(t, buffer.Samples, []float32{-1, 0.5})
	})
	t.Run("decodes floats as they are", func(t *testing.T) {
		buffer, err := decode(wav(format(3, 1, 48000, 32), chunk("data", le32(int64(math.Float32bits(0.25)), int64(math.Float32bits(-2))))))

		assert.NoError(t, err)
		assert.Equal(t, buffer.Samples, []float32{0.25, -2})
	})
	t.Run("decodes the encoding of an extensible format", func(t *testing.T) {
		buffer, err := decode(wav(extensible(1, 16), chunk("data", le16(16384))))

		assert.NoError(t, err)
		assert.Equal(t, buffer.Samples, []float32{0.5})
	})
	t.Run("skips the chunks it does not read, padded to an even size", func(t *testing.T) {
		buffer, err := decode(wav(chunk("LIST", []byte{1, 2, 3}), format(1, 1, 8000, 8), chunk("data", []byte{192})))

		assert.NoError(t, err)
		assert.Equal(t, buffer.Samples, []float32{0.5})
	})
	t.Run("drops a trailing part of a sample frame", func(t *testing.T) {
		buffer, err := decode(wav(format(1, 2, 8000, 16), chunk("data", le16(16384, 16384, 16384))))

		assert.NoError(t, err)
		assert.Equal(t, buffer.Samples, []float32{0.5, 0.5})
	})
	t.Run("returns no samples of an empty data chunk", func(t *testing.T) {
		buffer, err := decode(wav(format(1, 1, 8000, 8), chunk("data", nil)))

		assert.NoError(t, err)
		assert.Equal(t, buffer.Frames(), 0)
	})
	t.Run("fails a file too short for a header", func(t *testing.T) {
		_, err := decode([]byte("RIFF"))

		assert.ErrorIs(t, err, audio.ErrNotWAV)
	})
	t.Run("fails a file of another kind", func(t *testing.T) {
		_, err := decode([]byte("RIFF\x00\x00\x00\x00AVI "))

		assert.ErrorIs(t, err, audio.ErrNotWAV)
	})
	t.Run("fails a file with no data chunk", func(t *testing.T) {
		_, err := decode(wav(format(1, 1, 8000, 8)))

		assert.ErrorIs(t, err, audio.ErrTruncatedWAV)
		assert.ErrorIs(t, err, io.EOF)
		assert.Equal(t, err.Error(), "audio: truncated wav file")
		errorstest.AssertFields(t, err, map[string]any{"reason": "no data chunk", "offset": int64(36)})
	})
	t.Run("fails a file cut in its format", func(t *testing.T) {
		_, err := decode(wav(format(1, 1, 8000, 8))[:30])

		assert.ErrorIs(t, err, audio.ErrTruncatedWAV)
	})
	t.Run("fails a file cut in its data", func(t *testing.T) {
		_, err := decode(wav(format(1, 1, 8000, 8), chunk("data", []byte{1, 2, 3, 4}))[:46])

		assert.ErrorIs(t, err, audio.ErrTruncatedWAV)
		errorstest.AssertFields(t, err, map[string]any{"reason": "data chunk", "offset": int64(46)})
	})
	t.Run("fails a file cut in a chunk it skips", func(t *testing.T) {
		_, err := decode(wav(chunk("LIST", []byte{1, 2, 3, 4}))[:22])

		assert.ErrorIs(t, err, audio.ErrTruncatedWAV)
	})
	t.Run("fails a file cut before the padding of a chunk", func(t *testing.T) {
		_, err := decode(wav(chunk("LIST", []byte{1, 2, 3}))[:23])

		assert.ErrorIs(t, err, audio.ErrTruncatedWAV)
	})
	t.Run("fails a file cut before the padding of its format", func(t *testing.T) {
		_, err := decode(wav(chunk("fmt ", append(format(1, 1, 8000, 8)[8:], 0)))[:37])

		assert.ErrorIs(t, err, audio.ErrTruncatedWAV)
	})
	t.Run("fails a reader that fails", func(t *testing.T) {
		failure := errors.New("failure")
		header := wav(format(1, 1, 8000, 8), chunk("data", []byte{1, 2}))[:44]

		_, err := audio.DecodeWAV(io.MultiReader(bytes.NewReader(header), iotest.ErrReader(failure)))

		assert.ErrorIs(t, err, audio.ErrTruncatedWAV)
		assert.ErrorIs(t, err, failure)
	})
	t.Run("fails a format chunk too short", func(t *testing.T) {
		_, err := decode(wav(chunk("fmt ", make([]byte, 14))))

		assert.ErrorIs(t, err, audio.ErrUnsupportedWAV)
		errorstest.AssertFields(t, err, map[string]any{"reason": "format chunk of another size", "offset": int64(20), "size": uint32(14)})
	})
	t.Run("fails a format chunk too long", func(t *testing.T) {
		_, err := decode(wav(chunk("fmt ", make([]byte, 42))))

		assert.ErrorIs(t, err, audio.ErrUnsupportedWAV)
	})
	t.Run("fails a sound of no channels", func(t *testing.T) {
		_, err := decode(wav(format(1, 0, 8000, 8), chunk("data", nil)))

		assert.ErrorIs(t, err, audio.ErrUnsupportedWAV)
	})
	t.Run("fails a sound of more than two channels", func(t *testing.T) {
		_, err := decode(wav(format(1, 3, 8000, 8), chunk("data", nil)))

		assert.ErrorIs(t, err, audio.ErrUnsupportedWAV)
		errorstest.AssertFields(t, err, map[string]any{"reason": "another number of channels", "offset": int64(36), "channels": 3})
	})
	t.Run("fails a sound of no sample rate", func(t *testing.T) {
		_, err := decode(wav(format(1, 1, 0, 8), chunk("data", nil)))

		assert.ErrorIs(t, err, audio.ErrUnsupportedWAV)
	})
	t.Run("fails a sound of too low a sample rate", func(t *testing.T) {
		_, err := decode(wav(format(1, 1, 999, 8), chunk("data", nil)))

		assert.ErrorIs(t, err, audio.ErrUnsupportedWAV)
		errorstest.AssertFields(t, err, map[string]any{"reason": "sample rate too low", "offset": int64(36), "rate": 999})
	})
	t.Run("fails integers of another width", func(t *testing.T) {
		_, err := decode(wav(format(1, 1, 8000, 12), chunk("data", nil)))

		assert.ErrorIs(t, err, audio.ErrUnsupportedWAV)
	})
	t.Run("fails floats of another width", func(t *testing.T) {
		_, err := decode(wav(format(3, 1, 8000, 64), chunk("data", nil)))

		assert.ErrorIs(t, err, audio.ErrUnsupportedWAV)
	})
	t.Run("fails another encoding", func(t *testing.T) {
		_, err := decode(wav(format(2, 1, 8000, 4), chunk("data", nil)))

		assert.ErrorIs(t, err, audio.ErrUnsupportedWAV)
		errorstest.AssertFields(t, err, map[string]any{"reason": "another encoding", "offset": int64(36), "encoding": uint16(2), "bits": 4})
	})
	t.Run("fails data before its format", func(t *testing.T) {
		_, err := decode(wav(chunk("data", []byte{1, 2})))

		assert.ErrorIs(t, err, audio.ErrUnsupportedWAV)
		errorstest.AssertFields(t, err, map[string]any{"reason": "data before its format", "offset": int64(20)})
	})
	t.Run("decodes integers of two bytes as the integer over the largest", func(t *testing.T) {
		for _, value := range []int64{math.MinInt16, -1, 0, 1, math.MaxInt16} {
			buffer, err := decode(wav(format(1, 1, 8000, 16), chunk("data", le16(value))))

			assert.NoError(t, err)
			assert.Equal(t, buffer.Samples, []float32{float32(value) / 32768})
		}
	})
}

func FuzzDecodeWAV(f *testing.F) {
	f.Add(wav(format(1, 2, 44100, 16), chunk("data", le16(1, -1, 2))))
	f.Add(wav(chunk("LIST", []byte{1}), format(3, 1, 8000, 32), chunk("data", le32(1))))
	f.Add(wav(extensible(1, 24), chunk("data", []byte{1, 2, 3})))
	f.Fuzz(func(t *testing.T, file []byte) {
		buffer, err := decode(file)
		if err != nil {
			assert.Equal(t, buffer, audio.Buffer{})
			return
		}

		assert.True(t, buffer.Channels == 1 || buffer.Channels == 2)
		assert.Greater(t, buffer.SampleRate, 0)
		assert.Equal(t, len(buffer.Samples), buffer.Frames()*buffer.Channels)
	})
}

func TestDecodeQOA(t *testing.T) {
	stereo, reconstructed := qoaFixture(t)

	t.Run("decodes every sample as its encoder reconstructed it", func(t *testing.T) {
		buffer, err := audio.DecodeQOA(bytes.NewReader(stereo))

		assert.NoError(t, err)
		assert.Equal(t, buffer.SampleRate, 44100)
		assert.Equal(t, buffer.Channels, 2)
		assert.Equal(t, buffer.Samples, reconstructed)
	})
	t.Run("predicts each sample from the state of its frame and the residuals of its slice", func(t *testing.T) {
		state := qoaState([4]int16{0, 0, 0, 100}, [4]int16{0, 0, 0, 8192})
		file := qoa(3, qoaFrame(1, 8000, 3, 0, state, slice(1, 6, 1, 2)))

		buffer, err := audio.DecodeQOA(bytes.NewReader(file))
		assert.NoError(t, err)
		assert.Equal(t, buffer, audio.Buffer{SampleRate: 8000, Channels: 1, Samples: []float32{149.0 / 32768, 144.0 / 32768, 162.0 / 32768}})
	})
	t.Run("clamps a sample to sixteen bits", func(t *testing.T) {
		state := qoaState([4]int16{0, 0, 0, 32000}, [4]int16{0, 0, 0, 8192})
		file := qoa(1, qoaFrame(1, 8000, 1, 0, state, slice(15, 6)))

		buffer, err := audio.DecodeQOA(bytes.NewReader(file))
		assert.NoError(t, err)
		assert.Equal(t, buffer.Samples, []float32{32767.0 / 32768})
	})
	t.Run("drops the samples of a frame beyond those the file states", func(t *testing.T) {
		file := qoa(2, qoaFrame(1, 8000, 3, 0, qoaState([4]int16{}, [4]int16{}), slice(0, 6, 2, 0)))

		buffer, err := audio.DecodeQOA(bytes.NewReader(file))
		assert.NoError(t, err)
		assert.Equal(t, buffer.Samples, []float32{7.0 / 32768, 3.0 / 32768})
	})
	t.Run("fails a file too short for a header", func(t *testing.T) {
		_, err := audio.DecodeQOA(bytes.NewReader([]byte("qoaf")))

		assert.ErrorIs(t, err, audio.ErrNotQOA)
	})
	t.Run("fails a file of another kind", func(t *testing.T) {
		_, err := audio.DecodeQOA(bytes.NewReader(wav(format(1, 1, 8000, 8), chunk("data", nil))))

		assert.ErrorIs(t, err, audio.ErrNotQOA)
	})
	t.Run("fails a reader that fails", func(t *testing.T) {
		failure := errors.New("failure")

		_, err := audio.DecodeQOA(iotest.ErrReader(failure))

		assert.ErrorIs(t, err, audio.ErrNotQOA)
		assert.ErrorIs(t, err, failure)
	})
	t.Run("fails a file streamed with no count of its samples", func(t *testing.T) {
		_, err := audio.DecodeQOA(bytes.NewReader(qoa(0, qoaFrame(1, 8000, 1, 0, qoaState([4]int16{}, [4]int16{}), slice(0)))))

		assert.ErrorIs(t, err, audio.ErrUnsupportedQOA)
	})
	t.Run("fails a sound of more than two channels", func(t *testing.T) {
		state := qoaState([4]int16{}, [4]int16{})

		_, err := audio.DecodeQOA(bytes.NewReader(qoa(1, qoaFrame(3, 8000, 1, 0, state, state, state, slice(0), slice(0), slice(0)))))
		assert.ErrorIs(t, err, audio.ErrUnsupportedQOA)
		errorstest.AssertFields(t, err, map[string]any{"reason": "another number of channels", "offset": int64(16), "channels": 3})
	})
	t.Run("fails a file that ends before the frames of its samples", func(t *testing.T) {
		_, err := audio.DecodeQOA(bytes.NewReader(stereo[:4144]))

		assert.ErrorIs(t, err, audio.ErrTruncatedQOA)
		errorstest.AssertFields(t, err, map[string]any{"reason": "frame header", "offset": int64(4144)})
	})
	t.Run("fails a file cut in a frame", func(t *testing.T) {
		_, err := audio.DecodeQOA(bytes.NewReader(stereo[:len(stereo)-1]))

		assert.ErrorIs(t, err, audio.ErrTruncatedQOA)
	})
	t.Run("fails a frame of no sample", func(t *testing.T) {
		_, err := audio.DecodeQOA(bytes.NewReader(qoa(1, qoaFrame(1, 8000, 0, 24, qoaState([4]int16{}, [4]int16{})))))

		assert.ErrorIs(t, err, audio.ErrInvalidQOA)
	})
	t.Run("fails a frame of no sample rate", func(t *testing.T) {
		_, err := audio.DecodeQOA(bytes.NewReader(qoa(1, qoaFrame(1, 0, 1, 0, qoaState([4]int16{}, [4]int16{}), slice(0)))))

		assert.ErrorIs(t, err, audio.ErrInvalidQOA)
	})
	t.Run("fails a sound of too low a sample rate", func(t *testing.T) {
		_, err := audio.DecodeQOA(bytes.NewReader(qoa(1, qoaFrame(1, 999, 1, 0, qoaState([4]int16{}, [4]int16{}), slice(0)))))

		assert.ErrorIs(t, err, audio.ErrUnsupportedQOA)
	})
	t.Run("fails a frame of another sample rate than the first", func(t *testing.T) {
		changed := bytes.Clone(stereo)
		changed[4144+3]++

		_, err := audio.DecodeQOA(bytes.NewReader(changed))
		assert.ErrorIs(t, err, audio.ErrInvalidQOA)
		errorstest.AssertFields(t, err, map[string]any{"reason": "frame of another format", "offset": int64(4152)})
	})
	t.Run("fails a frame too small for its slices", func(t *testing.T) {
		_, err := audio.DecodeQOA(bytes.NewReader(qoa(21, qoaFrame(1, 8000, 21, 32, qoaState([4]int16{}, [4]int16{}), slice(0), slice(0)))))

		assert.ErrorIs(t, err, audio.ErrInvalidQOA)
		errorstest.AssertFields(t, err, map[string]any{"reason": "frame too small for its slices", "offset": int64(16), "size": 32})
	})
	t.Run("fails a frame of more slices than a frame holds", func(t *testing.T) {
		_, err := audio.DecodeQOA(bytes.NewReader(qoa(5121, qoaFrame(1, 8000, 5121, 65535, qoaState([4]int16{}, [4]int16{})))))

		assert.ErrorIs(t, err, audio.ErrInvalidQOA)
	})
}

func FuzzDecodeQOA(f *testing.F) {
	stereo, err := os.ReadFile("testdata/stereo.qoa")
	if err != nil {
		f.Fatal(err)
	}
	f.Add(stereo)
	f.Add(stereo[:100])
	f.Add(qoa(3, qoaFrame(1, 8000, 3, 0, qoaState([4]int16{0, 0, 0, 100}, [4]int16{0, 0, 0, 8192}), slice(1, 6, 1, 2))))
	f.Fuzz(func(t *testing.T, file []byte) {
		buffer, err := audio.DecodeQOA(bytes.NewReader(file))
		if err != nil {
			assert.Equal(t, buffer, audio.Buffer{})
			return
		}

		assert.True(t, buffer.Channels == 1 || buffer.Channels == 2)
		assert.Greater(t, buffer.SampleRate, 0)
		assert.Equal(t, buffer.Frames(), int(binary.BigEndian.Uint32(file[4:8])))
		for _, sample := range buffer.Samples {
			assert.True(t, sample >= -1 && sample < 1)
		}
	})
}

func TestBuffer_Frames(t *testing.T) {
	t.Run("counts the sample frames", func(t *testing.T) {
		assert.Equal(t, audio.Buffer{Channels: 2, Samples: make([]float32, 6)}.Frames(), 3)
	})
	t.Run("counts none of no channels", func(t *testing.T) {
		assert.Equal(t, audio.Buffer{Samples: make([]float32, 6)}.Frames(), 0)
	})
}

// decode returns what DecodeWAV decodes of the file.
func decode(file []byte) (audio.Buffer, error) {
	return audio.DecodeWAV(bytes.NewReader(file))
}

// extensible returns the extensible format chunk of one channel at 48 kHz with the encoding of its
// subformat and the bits.
func extensible(encoding, bits int) []byte {
	body := chunk("fmt ", nil)[:8]
	inner := format(0xFFFE, 1, 48000, bits)[8:]
	inner = append(inner, le16(22, int64(bits))...)
	inner = binary.LittleEndian.AppendUint32(inner, 4)
	inner = append(inner, le16(int64(encoding))...)
	inner = append(inner, make([]byte, 14)...)
	binary.LittleEndian.PutUint32(body[4:], uint32(len(inner)))

	return append(body, inner...)
}

// format returns the format chunk of the encoding, channels, sample rate and bits.
func format(encoding, channels, sampleRate, bits int) []byte {
	body := le16(int64(encoding), int64(channels))
	body = binary.LittleEndian.AppendUint32(body, uint32(sampleRate))
	body = binary.LittleEndian.AppendUint32(body, uint32(sampleRate*channels*bits/8))
	body = append(body, le16(int64(channels*bits/8), int64(bits))...)

	return chunk("fmt ", body)
}

// chunk returns the chunk of the identifier and the body, padded to an even size.
func chunk(id string, body []byte) []byte {
	c := binary.LittleEndian.AppendUint32([]byte(id), uint32(len(body)))
	c = append(c, body...)
	if len(body)%2 == 1 {
		c = append(c, 0)
	}

	return c
}

// le16 returns the values as little-endian integers of two bytes.
func le16(values ...int64) []byte {
	var b []byte
	for _, v := range values {
		b = binary.LittleEndian.AppendUint16(b, uint16(v))
	}

	return b
}

// le32 returns the values as little-endian integers of four bytes.
func le32(values ...int64) []byte {
	var b []byte
	for _, v := range values {
		b = binary.LittleEndian.AppendUint32(b, uint32(v))
	}

	return b
}

// wav returns a RIFF WAVE file of the chunks.
func wav(chunks ...[]byte) []byte {
	body := bytes.Join(chunks, nil)
	file := binary.LittleEndian.AppendUint32([]byte("RIFF"), uint32(4+len(body)))

	return append(append(file, "WAVE"...), body...)
}

// qoaFixture returns the QOA file of the tests, two frames of two channels at 44.1 kHz, the last
// cut short, and the samples its encoder reconstructed of it.
func qoaFixture(t *testing.T) ([]byte, []float32) {
	t.Helper()
	file, err := os.ReadFile("testdata/stereo.qoa")
	assert.NoError(t, err)
	raw, err := os.ReadFile("testdata/stereo.raw")
	assert.NoError(t, err)

	samples := make([]float32, len(raw)/2)
	for i := range samples {
		samples[i] = float32(int16(binary.LittleEndian.Uint16(raw[2*i:]))) / 32768
	}

	return file, samples
}

// qoa returns the QOA file of the frames, stating the samples per channel.
func qoa(samples uint32, frames ...[]byte) []byte {
	return append(binary.BigEndian.AppendUint32([]byte("qoaf"), samples), bytes.Join(frames, nil)...)
}

// qoaFrame returns a frame of the channels, sample rate and samples per channel, of the states and
// slices given in the order a frame holds them, and of the size, or of the size they take for
// none.
func qoaFrame(channels, sampleRate, samples, size int, parts ...[]byte) []byte {
	body := bytes.Join(parts, nil)
	if size == 0 {
		size = 8 + len(body)
	}
	frame := []byte{byte(channels), byte(sampleRate >> 16), byte(sampleRate >> 8), byte(sampleRate)}
	frame = binary.BigEndian.AppendUint16(frame, uint16(samples))
	frame = binary.BigEndian.AppendUint16(frame, uint16(size))

	return append(frame, body...)
}

// qoaState returns the state of a channel of the history and weights, each a big-endian int16.
func qoaState(history, weights [4]int16) []byte {
	var state []byte
	for _, value := range append(history[:], weights[:]...) {
		state = binary.BigEndian.AppendUint16(state, uint16(value))
	}

	return state
}

// slice returns the slice of the scalefactor and the quantized residuals, the first first.
func slice(scalefactor uint64, residuals ...uint64) []byte {
	value := scalefactor << 60
	for i, residual := range residuals {
		value |= residual << (57 - 3*i)
	}

	return binary.BigEndian.AppendUint64(nil, value)
}
