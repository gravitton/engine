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

// Encoder returns an encoder of the save of the journal: the seed, the length of the history and the
// hash of the layout, the runs of ticks, and the hash of every tick, the same on every architecture.
func (j *Journal) Encoder() *save.Encoder {
	e := save.NewEncoder(version)
	e.Uint64(j.seed)
	e.Uint(uint64(j.history))
	e.Uint64(j.layout)
	e.Uint(uint64(len(j.runs)))
	for _, r := range j.runs {
		r.encode(e)
	}
	for _, hash := range j.hashes {
		e.Uint64(hash)
	}

	return e
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler for the save of Encoder. It fails with the
// error of the save.Decoder for bytes that are no whole save, and with ErrNotJournal, what was
// wrong as a field, for a save of another version, a run of no tick or of more ticks than the hashes
// left, or of a state input.State does not read, its error the cause. It leaves the journal as it
// was where it fails.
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
		r, err := decodeRun(d, ticks)
		if err != nil {
			return err
		}
		decoded.runs = append(decoded.runs, r)
		ticks += r.ticks
	}
	for len(decoded.hashes) < ticks {
		decoded.hashes = append(decoded.hashes, d.Uint64())
	}
	if err := d.Err(); err != nil {
		return err
	}

	*j = decoded

	return nil
}

// encode writes the run: its number of ticks, the screen and the state of input.
func (r run) encode(e *save.Encoder) {
	state, _ := r.tick.State.AppendBinary(nil)
	e.Uint(uint64(r.ticks))
	e.Int(int64(r.tick.Screen.Width))
	e.Int(int64(r.tick.Screen.Height))
	e.Text(string(state))
}

// decodeRun reads a run of ticks from the decoder, following runs of the given number of ticks,
// and fails with the error of the decoder once a read has failed, and with ErrNotJournal for a run
// of no tick, of more ticks than the hashes left, or of a state input.State does not read.
func decodeRun(d *save.Decoder, before int) (run, error) {
	ticks := d.Uint()
	width, height := d.Int(), d.Int()
	encoded := d.Text()
	if err := d.Err(); err != nil && d.Len() == 0 {
		return run{}, err
	}

	var state input.State
	if err := state.UnmarshalBinary([]byte(encoded)); err != nil {
		return run{}, errors.Wrap(ErrNotJournal).WithField("reason", "a state input does not read").WithCause(err)
	}
	if ticks == 0 || ticks > uint64(max(d.Len()/8-before, 0)) {
		return run{}, errors.Wrap(ErrNotJournal).WithField("reason", "a run of no tick or beyond the hashes left").WithField("ticks", ticks)
	}

	return run{tick: Tick{Screen: geom.Sz(int(width), int(height)), State: state}, ticks: int(ticks)}, nil
}
