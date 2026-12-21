package journal

import (
	"math"

	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/save"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

// version is the version of the save Encoder writes, the one UnmarshalBinary reads.
const version = 1

// Encoder returns an encoder of the save of the journal: the seed, the length of the history and
// the hash of the layout, the runs of ticks, the hash of every tick, and the files, the same on
// every architecture.
func (j *Journal) Encoder() *save.Encoder {
	e := save.NewEncoder(version)
	e.Uint64(j.seed)
	e.Uint(uint64(j.history))
	e.Uint64(j.layout)
	e.Uint(uint64(len(j.runs)))
	for i, r := range j.runs {
		r.encode(e, j.stateOf(i))
	}
	for _, hash := range j.hashes {
		e.Uint64(hash)
	}
	e.Uint(uint64(len(j.files)))
	for _, file := range j.files {
		e.Uint(uint64(file.Tick))
		e.Text(file.Path)
		e.Text(string(file.Data))
	}

	return e
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler for the save of Encoder. It fails with the
// error of the save.Decoder for bytes that are no whole save, and with ErrNotJournal, what was
// wrong as a field, for a save of another version, a run of no tick or of more ticks than the
// hashes left, a state input.State does not read, its error the cause, or a file past the ticks or
// before the one before it. It leaves the journal as it was where it fails.
func (j *Journal) UnmarshalBinary(data []byte) error {
	d, err := save.NewDecoder(data)
	if err != nil {
		return err
	}
	if d.Version() != version {
		return errors.Wrap(ErrNotJournal).WithField("reason", "another version").WithField("version", d.Version())
	}

	decoded := Journal{seed: d.Uint64(), history: int(min(d.Uint(), math.MaxInt)), layout: d.Uint64()}
	ticks := 0
	for count := d.Uint(); uint64(len(decoded.runs)) < count; {
		r, state, err := decodeRun(d, ticks)
		if err != nil {
			return err
		}
		decoded.runs = append(decoded.runs, r)
		decoded.states = append(decoded.states, state...)
		ticks += r.ticks
	}
	for len(decoded.hashes) < ticks {
		decoded.hashes = append(decoded.hashes, d.Uint64())
	}
	for count := d.Uint(); uint64(len(decoded.files)) < count; {
		after := 0
		if len(decoded.files) > 0 {
			after = decoded.files[len(decoded.files)-1].Tick
		}
		file, err := decodeFile(d, after, ticks)
		if err != nil {
			return err
		}
		decoded.files = append(decoded.files, file)
	}
	if err := d.Err(); err != nil {
		return err
	}

	*j = decoded

	return nil
}

// encode writes the run: its number of ticks, the screen and the encoded state of input.
func (r run) encode(e *save.Encoder, state []byte) {
	e.Uint(uint64(r.ticks))
	e.Int(int64(r.screen.Width))
	e.Int(int64(r.screen.Height))
	e.Text(string(state))
}

// decodeRun reads a run of ticks from the decoder, following runs of the given number of ticks, and
// returns it with its encoded state of input. It fails with the error of the decoder once a read
// has failed, and with ErrNotJournal for a run of no tick, of more ticks than the hashes left, or
// of a state input.State does not read.
func decodeRun(d *save.Decoder, before int) (run, []byte, error) {
	ticks := d.Uint()
	width, height := d.Int(), d.Int()
	encoded := d.Text()
	if err := d.Err(); err != nil && d.Len() == 0 {
		return run{}, nil, err
	}

	var state input.State
	if err := state.UnmarshalBinary([]byte(encoded)); err != nil {
		return run{}, nil, errors.Wrap(ErrNotJournal).WithField("reason", "a state input does not read").WithCause(err)
	}
	if ticks == 0 || ticks > uint64(max(d.Len()/8-before, 0)) {
		return run{}, nil, errors.Wrap(ErrNotJournal).WithField("reason", "a run of no tick or beyond the hashes left").WithField("ticks", ticks)
	}

	return run{screen: geom.Sz(int(width), int(height)), ticks: int(ticks)}, []byte(encoded), nil
}

// decodeFile reads a file from the decoder, following one before the given tick in a journal
// of the given number of ticks, and fails with the error of the decoder once a read has failed, and
// with ErrNotJournal for a file past the ticks or before the one before it.
func decodeFile(d *save.Decoder, after, ticks int) (File, error) {
	file := File{Tick: int(min(d.Uint(), math.MaxInt)), Path: d.Text(), Data: []byte(d.Text())}
	if err := d.Err(); err != nil && d.Len() == 0 {
		return File{}, err
	}
	if file.Tick > ticks || file.Tick < after {
		return File{}, errors.Wrap(ErrNotJournal).WithField("reason", "a file past the ticks or before the one before it").WithField("tick", file.Tick)
	}

	return file, nil
}
