package audio_test

import (
	"bytes"
	"io"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/audio"
)

func TestNewQOAReader(t *testing.T) {
	stereo, _ := qoaFixture(t)

	t.Run("reads the format of the file", func(t *testing.T) {
		reader, err := audio.NewQOAReader(bytes.NewReader(stereo))

		assert.NoError(t, err)
		assert.Equal(t, reader.SampleRate(), 44100)
		assert.Equal(t, reader.Channels(), 2)
	})
	t.Run("fails a file of another kind", func(t *testing.T) {
		_, err := audio.NewQOAReader(bytes.NewReader(wav(format(1, 1, 8000, 8), chunk("data", nil))))

		assert.ErrorIs(t, err, audio.ErrNotQOA)
	})
	t.Run("fails a first frame it does not decode", func(t *testing.T) {
		_, err := audio.NewQOAReader(bytes.NewReader(qoa(1, qoaFrame(1, 0, 1, 0, qoaState([4]int16{}, [4]int16{}), slice(0)))))

		assert.ErrorIs(t, err, audio.ErrInvalidQOA)
	})
}

func TestQOAReader_SampleRate(t *testing.T) {
	assert.Equal(t, reader(t, qoa(1, qoaFrame(1, 8000, 1, 0, qoaState([4]int16{}, [4]int16{}), slice(0)))).SampleRate(), 8000)
}

func TestQOAReader_Channels(t *testing.T) {
	state := qoaState([4]int16{}, [4]int16{})

	assert.Equal(t, reader(t, qoa(1, qoaFrame(1, 8000, 1, 0, state, slice(0)))).Channels(), 1)
}

func TestQOAReader_Frames(t *testing.T) {
	t.Run("returns the sample frames the file states", func(t *testing.T) {
		stereo, reconstructed := qoaFixture(t)

		assert.Equal(t, reader(t, stereo).Frames(), len(reconstructed)/2)
	})
	t.Run("returns the sample frames stated, fewer than its frames hold", func(t *testing.T) {
		file := qoa(2, qoaFrame(1, 8000, 3, 0, qoaState([4]int16{}, [4]int16{}), slice(0, 6, 2, 0)))

		assert.Equal(t, reader(t, file).Frames(), 2)
	})
}

func TestQOAReader_Read(t *testing.T) {
	stereo, reconstructed := qoaFixture(t)

	t.Run("decodes the samples DecodeQOA decodes, in pieces of any size", func(t *testing.T) {
		for _, size := range []int{2, 3, 40, 10240, 20000} {
			r := reader(t, stereo)

			assert.Equal(t, readAll(r, size), reconstructed)
		}
	})
	t.Run("writes whole sample frames alone", func(t *testing.T) {
		samples := make([]float32, 3)

		written, err := reader(t, stereo).Read(samples)
		assert.NoError(t, err)
		assert.Equal(t, written, 2)
		assert.Equal(t, samples, []float32{reconstructed[0], reconstructed[1], 0})
	})
	t.Run("writes nothing into samples shorter than a sample frame", func(t *testing.T) {
		written, err := reader(t, stereo).Read(make([]float32, 1))

		assert.NoError(t, err)
		assert.Equal(t, written, 0)
	})
	t.Run("returns io.EOF with the last of the samples", func(t *testing.T) {
		r := reader(t, qoa(2, qoaFrame(1, 8000, 3, 0, qoaState([4]int16{}, [4]int16{}), slice(0, 6, 2, 0))))
		samples := make([]float32, 4)

		written, err := r.Read(samples)
		assert.ErrorIs(t, err, io.EOF)
		assert.Equal(t, samples[:written], []float32{7.0 / 32768, 3.0 / 32768})
	})
	t.Run("returns the error of a frame it does not decode, and again after", func(t *testing.T) {
		r := reader(t, stereo[:len(stereo)-1])
		samples := make([]float32, len(reconstructed))

		written, err := r.Read(samples)
		assert.ErrorIs(t, err, audio.ErrTruncatedQOA)
		assert.Equal(t, samples[:written], reconstructed[:written])
		_, err = r.Read(samples)
		assert.ErrorIs(t, err, audio.ErrTruncatedQOA)
	})
	t.Run("allocates nothing", func(t *testing.T) {
		source := bytes.NewReader(stereo)
		r, err := audio.NewQOAReader(source)
		assert.NoError(t, err)
		samples := make([]float32, 64)

		assert.Allocates(t, func() {
			if _, err := r.Read(samples); err == io.EOF {
				source.Reset(stereo)
				_ = r.Reset(source)
			}
		}, 0)
	})
}

func TestQOAReader_Reset(t *testing.T) {
	stereo, reconstructed := qoaFixture(t)

	t.Run("reads a file again from its start", func(t *testing.T) {
		r := reader(t, stereo)
		readAll(r, 100)

		assert.NoError(t, r.Reset(bytes.NewReader(stereo)))
		assert.Equal(t, readAll(r, 100), reconstructed)
	})
	t.Run("reads a file of another format", func(t *testing.T) {
		r := reader(t, stereo)
		mono := qoa(3, qoaFrame(1, 8000, 3, 0, qoaState([4]int16{0, 0, 0, 100}, [4]int16{0, 0, 0, 8192}), slice(1, 6, 1, 2)))

		assert.NoError(t, r.Reset(bytes.NewReader(mono)))
		assert.Equal(t, r.SampleRate(), 8000)
		assert.Equal(t, r.Channels(), 1)
		assert.Equal(t, readAll(r, 100), []float32{149.0 / 32768, 144.0 / 32768, 162.0 / 32768})
	})
	t.Run("fails a file whose header it does not decode, and Read returns it", func(t *testing.T) {
		r := reader(t, stereo)

		assert.ErrorIs(t, r.Reset(bytes.NewReader([]byte("qoaf"))), audio.ErrNotQOA)
		_, err := r.Read(make([]float32, 2))
		assert.ErrorIs(t, err, audio.ErrNotQOA)
	})
	t.Run("fails a file whose first frame it does not decode, and Read returns it", func(t *testing.T) {
		r := reader(t, stereo)

		assert.ErrorIs(t, r.Reset(bytes.NewReader(stereo[:12])), audio.ErrTruncatedQOA)
		_, err := r.Read(make([]float32, 2))
		assert.ErrorIs(t, err, audio.ErrTruncatedQOA)
	})
}

// reader returns the reader of the file, which it decodes.
func reader(t *testing.T, file []byte) *audio.QOAReader {
	t.Helper()
	r, err := audio.NewQOAReader(bytes.NewReader(file))
	assert.NoError(t, err)

	return r
}

// readAll returns every sample the reader decodes, read in pieces of the size.
func readAll(r *audio.QOAReader, size int) []float32 {
	var samples []float32
	piece := make([]float32, size)
	for {
		written, err := r.Read(piece)
		samples = append(samples, piece[:written]...)
		if err != nil {
			return samples
		}
	}
}
