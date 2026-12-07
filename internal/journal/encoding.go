package journal

import (
	"encoding/binary"
	"math"

	"github.com/gravitton/engine/input"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

const (
	// magic opens the bytes of every journal.
	magic = "GRVR"
	// version is the version of the format AppendBinary writes, the one UnmarshalBinary reads.
	version = 1
)

// AppendBinary implements encoding.BinaryAppender: a header of the format and the seed, the runs of
// ticks, and the hash of every tick, the same on every architecture. It never fails.
func (j *Journal) AppendBinary(dst []byte) ([]byte, error) {
	dst = append(dst, magic...)
	dst = binary.LittleEndian.AppendUint32(dst, version)
	dst = binary.LittleEndian.AppendUint64(dst, j.seed)
	dst = binary.AppendUvarint(dst, uint64(len(j.runs)))
	for _, r := range j.runs {
		dst = r.appendBinary(dst)
	}
	for _, hash := range j.hashes {
		dst = binary.LittleEndian.AppendUint64(dst, hash)
	}

	return dst, nil
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler for the bytes AppendBinary appends. It
// fails with ErrNotJournal, what was wrong and the offset as fields, or with the error of a state
// with the offset beside its fields, and leaves the journal as it was for other bytes:
// no header, another version of the format, bytes cut short or left over, or a run of no tick, of
// more ticks than the hashes left, or of a state input.State does not read.
func (j *Journal) UnmarshalBinary(data []byte) error {
	d := decoder{data: data}
	if string(d.bytes(len(magic))) != magic {
		return errors.Wrap(ErrNotJournal).WithField("reason", "no header").WithField("offset", 0)
	}
	if found := d.uint32(); d.err == nil && found != version {
		return errors.Wrap(ErrNotJournal).WithField("reason", "another version").WithField("offset", len(magic)).WithField("version", found)
	}

	decoded := Journal{seed: d.uint64()}
	ticks := 0
	for count := d.uvarint(); d.err == nil && len(decoded.runs) < int(min(count, math.MaxInt)); {
		r := d.run()
		decoded.runs = append(decoded.runs, r)
		ticks += r.ticks
	}
	if d.err == nil && ticks > (len(data)-d.offset)/8 {
		d.fail(errors.Wrap(ErrNotJournal).WithField("reason", "runs beyond the hashes left").WithField("ticks", ticks))
	}
	for len(decoded.hashes) < ticks && d.err == nil {
		decoded.hashes = append(decoded.hashes, d.uint64())
	}
	if d.err == nil && d.offset < len(data) {
		d.fail(errors.Wrap(ErrNotJournal).WithField("reason", "bytes left over").WithField("size", len(data)-d.offset))
	}
	if d.err != nil {
		return d.err
	}

	*j = decoded

	return nil
}

// appendBinary appends the run: its number of ticks, the screen and the state of input.
func (r run) appendBinary(dst []byte) []byte {
	dst = binary.AppendUvarint(dst, uint64(r.ticks))
	dst = binary.AppendVarint(dst, int64(r.tick.Screen.Width))
	dst = binary.AppendVarint(dst, int64(r.tick.Screen.Height))
	state, _ := r.tick.State.AppendBinary(nil)
	dst = binary.AppendUvarint(dst, uint64(len(state)))
	dst = append(dst, state...)

	return dst
}

// decoder reads the bytes of a journal from the start. The first read past the end, or of bytes the
// format does not allow, fails it, and every read after returns zero.
type decoder struct {
	data   []byte
	offset int
	err    error
}

// run reads a run of ticks: their number, the screen and the state of input.
func (d *decoder) run() run {
	start := d.offset
	ticks := d.uvarint()
	width, height := d.varint(), d.varint()
	encoded := d.bytes(int(min(d.uvarint(), math.MaxInt)))

	var state input.State
	if err := state.UnmarshalBinary(encoded); d.err == nil && err != nil {
		d.offset = start
		d.fail(err)
	}
	if d.err == nil && (ticks == 0 || ticks > uint64(len(d.data)-d.offset)/8) {
		d.offset = start
		d.fail(errors.Wrap(ErrNotJournal).WithField("reason", "a run of no tick or beyond the hashes left").WithField("ticks", ticks))
	}

	return run{tick: Tick{Screen: geom.Sz(int(width), int(height)), State: state}, ticks: int(ticks)}
}

// bytes reads the next n bytes.
func (d *decoder) bytes(n int) []byte {
	if d.err != nil || len(d.data)-d.offset < n {
		d.fail(errors.Wrap(ErrNotJournal).WithField("reason", "cut short"))
		return nil
	}

	read := d.data[d.offset : d.offset+n]
	d.offset += n

	return read
}

// uint32 reads the next little-endian uint32.
func (d *decoder) uint32() uint32 {
	if read := d.bytes(4); read != nil {
		return binary.LittleEndian.Uint32(read)
	}

	return 0
}

// uint64 reads the next little-endian uint64.
func (d *decoder) uint64() uint64 {
	if read := d.bytes(8); read != nil {
		return binary.LittleEndian.Uint64(read)
	}

	return 0
}

// uvarint reads the next unsigned varint.
func (d *decoder) uvarint() uint64 {
	value, n := binary.Uvarint(d.data[d.offset:])
	d.number(n)

	return value
}

// varint reads the next signed varint.
func (d *decoder) varint() int64 {
	value, n := binary.Varint(d.data[d.offset:])
	d.number(n)

	return value
}

// number moves past a varint of n bytes, as the binary package counts them, and fails for one
// cut short or too long.
func (d *decoder) number(n int) {
	if n <= 0 {
		d.fail(errors.Wrap(ErrNotJournal).WithField("reason", "a number cut short or too long"))
		return
	}

	d.offset += n
}

// fail fails the decoder with the error and its offset as a field, unless it failed already.
func (d *decoder) fail(err error) {
	if d.err == nil {
		d.err = errors.Wrap(err).WithField("offset", d.offset)
	}
}
