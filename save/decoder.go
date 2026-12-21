package save

import (
	"encoding/binary"
	"hash/crc32"
	"math"
	"os"

	"github.com/gravitton/errors"
)

// Decoder reads the fields of a save, or of a section of one, in the order an Encoder wrote them.
// It keeps the bytes it was made from, not a copy, so they must not change while it reads.
type Decoder struct {
	data     []byte
	offset   int
	version  uint32
	err      error
	parent   *Decoder
	base     int
	section  bool
	sections []byte
	next     int
}

// NewDecoder returns the decoder of the fields of the save, and an error matching ErrNotSave, with
// what was wrong and the offset as fields, for bytes with no header, of another format of encoding,
// with the format as a field, of another checksum, or of sections longer than the save.
func NewDecoder(data []byte) (*Decoder, error) {
	if len(data) <= len(magic) || string(data[:len(magic)]) != magic {
		return nil, errors.Wrap(ErrNotSave).WithField("reason", "no header").WithField("offset", 0)
	}
	if data[len(magic)] != format {
		return nil, errors.Wrap(ErrNotSave).WithField("reason", "another format").WithField("offset", len(magic)).WithField("format", int(data[len(magic)]))
	}
	if len(data) < headerSize {
		return nil, errors.Wrap(ErrNotSave).WithField("reason", "no header").WithField("offset", 0)
	}
	checksum := len(magic) + 1
	if binary.LittleEndian.Uint32(data[checksum:]) != crc32.ChecksumIEEE(data[checksum+4:]) {
		return nil, errors.Wrap(ErrNotSave).WithField("reason", "another checksum").WithField("offset", checksum)
	}

	end := len(data) - lengthSize
	if end < headerSize || uint64(binary.LittleEndian.Uint32(data[end:])) > uint64(end-headerSize) {
		return nil, errors.Wrap(ErrNotSave).WithField("reason", "no sections").WithField("offset", max(end, 0))
	}
	fields := end - int(binary.LittleEndian.Uint32(data[end:]))

	return &Decoder{
		data:     data[:fields],
		offset:   headerSize,
		version:  binary.LittleEndian.Uint32(data[checksum+4:]),
		sections: data[fields:end],
	}, nil
}

// ReadFile returns the decoder of the save in the file of the path, the error of reading the file,
// matching fs.ErrNotExist for none, or the error of NewDecoder for bytes that are not a save.
func ReadFile(path string) (*Decoder, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.Wrap(err)
	}

	return NewDecoder(data)
}

// Version returns the version of the save, which tells the game the fields it holds.
func (d *Decoder) Version() uint32 {
	return d.version
}

// Len returns the number of bytes of the save left to read, and zero once a read has failed, so a
// count read from the save can be bounded by what is left.
func (d *Decoder) Len() int {
	if d.err != nil {
		return 0
	}

	return len(d.data) - d.offset
}

// Section returns the decoder of the fields of the next section of the name: the sections before
// it, of other names, are skipped, so a game reads its sections in the order it writes them. A read
// past the end of a section returns zero and fails nothing, and a section the save does not hold
// gives a decoder of no field. A section cut short fails the decoder.
func (d *Decoder) Section(name string) *Decoder {
	at := d.next
	for d.err == nil && d.next < len(d.sections) {
		found, fields, start := d.nextSection()
		if d.err == nil && string(found) == name {
			return &Decoder{data: fields, version: d.version, parent: d, base: start, section: true}
		}
	}
	if d.err == nil {
		d.next = at
	}

	return &Decoder{version: d.version, parent: d, base: d.sectionsStart() + d.next, section: true}
}

// Bool reads a boolean.
func (d *Decoder) Bool() bool {
	start := d.offset
	read := d.bytes(1)
	if read == nil {
		return false
	}
	if read[0] > 1 {
		d.fail(start, "a boolean of another value")
		return false
	}

	return read[0] == 1
}

// Int reads a signed integer.
func (d *Decoder) Int() int64 {
	if d.err != nil || d.isPastSection() {
		return 0
	}

	value, n := binary.Varint(d.data[d.offset:])
	if !d.number(n) {
		return 0
	}

	return value
}

// Uint reads an unsigned integer.
func (d *Decoder) Uint() uint64 {
	if d.err != nil || d.isPastSection() {
		return 0
	}

	value, n := binary.Uvarint(d.data[d.offset:])
	if !d.number(n) {
		return 0
	}

	return value
}

// Uint64 reads an unsigned integer of eight bytes.
func (d *Decoder) Uint64() uint64 {
	read := d.bytes(8)
	if read == nil {
		return 0
	}

	return binary.LittleEndian.Uint64(read)
}

// Float reads a floating-point number.
func (d *Decoder) Float() float64 {
	read := d.bytes(8)
	if read == nil {
		return 0
	}

	return math.Float64frombits(binary.LittleEndian.Uint64(read))
}

// Text reads a string.
func (d *Decoder) Text() string {
	start := d.offset
	length := d.Uint()
	if d.err == nil && length > uint64(len(d.data)-d.offset) {
		d.fail(start, "cut short")
	}

	return string(d.bytes(int(min(length, math.MaxInt))))
}

// Err returns nil once every field of the save is read, and otherwise an error matching ErrNotSave
// with what was wrong and the offset as fields: the first read that failed, cut short or of a value
// its kind does not take, or with no read failed, the fields left over, their size a field too.
// The sections no reader asked for are skipped, and a decoder of a section reports no fields left
// over.
func (d *Decoder) Err() error {
	if d.err == nil && d.offset < len(d.data) && !d.section {
		return errors.Wrap(ErrNotSave).WithField("reason", "fields left over").WithField("offset", d.offset).WithField("size", len(d.data)-d.offset)
	}

	return d.err
}

// nextSection reads the name, the length and the fields of the next section, and returns the name,
// the fields and where they start in the save, failing the decoder for one cut short.
func (d *Decoder) nextSection() ([]byte, []byte, int) {
	rest := d.sections[d.next:]
	length, n := binary.Uvarint(rest)
	if n <= 0 || length > uint64(len(rest)-n) || len(rest)-n-int(length) < lengthSize {
		d.fail(d.sectionsStart()+d.next-d.base, "section cut short")
		return nil, nil, 0
	}
	name := rest[n : n+int(length)]
	rest = rest[n+int(length):]
	size := binary.LittleEndian.Uint32(rest)
	if uint64(size) > uint64(len(rest)-lengthSize) {
		d.fail(d.sectionsStart()+d.next-d.base, "section cut short")
		return nil, nil, 0
	}

	start := d.sectionsStart() + d.next + n + int(length) + lengthSize
	d.next += n + int(length) + lengthSize + int(size)

	return name, rest[lengthSize : lengthSize+int(size)], start
}

// sectionsStart returns where the sections of the decoder start in the save.
func (d *Decoder) sectionsStart() int {
	return d.base + len(d.data)
}

// isPastSection reports whether the decoder is a section read to its end, whose reads return zero.
func (d *Decoder) isPastSection() bool {
	return d.section && d.offset == len(d.data)
}

// bytes reads the next n bytes, and nil once the decoder has failed or a section is read to its
// end.
func (d *Decoder) bytes(n int) []byte {
	if d.err != nil || (n > 0 && d.isPastSection()) {
		return nil
	}
	if len(d.data)-d.offset < n {
		d.fail(d.offset, "cut short")
		return nil
	}

	read := d.data[d.offset : d.offset+n]
	d.offset += n

	return read
}

// number moves past a varint of n bytes, as the binary package counts them, and reports whether
// it was whole: none is cut short and a negative count too long.
func (d *Decoder) number(n int) bool {
	if n == 0 {
		d.fail(d.offset, "cut short")
		return false
	}
	if n < 0 {
		d.fail(d.offset, "a number too long")
		return false
	}

	d.offset += n

	return true
}

// fail fails the decoder at the offset for the reason, unless it failed already, and the decoder of
// the save a section is of, at the offset within the save.
func (d *Decoder) fail(offset int, reason string) {
	if d.parent != nil {
		d.parent.fail(d.base+offset, reason)
	}
	if d.err == nil {
		d.err = errors.Wrap(ErrNotSave).WithField("reason", reason).WithField("offset", d.base+offset)
	}
}
