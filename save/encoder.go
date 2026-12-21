package save

import (
	"encoding/binary"
	"hash/crc32"
	"math"
	"os"
	"path/filepath"

	"github.com/gravitton/errors"
)

const (
	// magic opens the bytes of every save.
	magic = "GRVS"
	// format is the version of how the fields are encoded, the byte after the magic, which a
	// decoder reads the fields by and refuses another of.
	format = 1
	// headerSize is the size of the bytes before the fields: the magic, the format, the checksum
	// of the rest and the version.
	headerSize = len(magic) + 1 + 4 + 4
	// lengthSize is the size of the length of a section, written behind its name.
	lengthSize = 4
)

// Encoder writes the fields of a save of a version, for a Decoder to read back in the order they
// were written.
type Encoder struct {
	version  uint32
	fields   []byte
	sections []byte
	section  int
	started  bool
}

// NewEncoder returns an encoder of a save of the version, with no field written.
func NewEncoder(version uint32) *Encoder {
	return &Encoder{version: version}
}

// Bool writes a boolean.
func (e *Encoder) Bool(value bool) {
	var b byte
	if value {
		b = 1
	}

	*e.out() = append(*e.out(), b)
}

// Int writes a signed integer.
func (e *Encoder) Int(value int64) {
	*e.out() = binary.AppendVarint(*e.out(), value)
}

// Uint writes an unsigned integer.
func (e *Encoder) Uint(value uint64) {
	*e.out() = binary.AppendUvarint(*e.out(), value)
}

// Uint64 writes an unsigned integer in eight bytes, for one that fills them, such as a hash.
func (e *Encoder) Uint64(value uint64) {
	*e.out() = binary.LittleEndian.AppendUint64(*e.out(), value)
}

// Float writes a floating-point number, every bit of it.
func (e *Encoder) Float(value float64) {
	*e.out() = binary.LittleEndian.AppendUint64(*e.out(), math.Float64bits(value))
}

// Text writes a string.
func (e *Encoder) Text(value string) {
	*e.out() = binary.AppendUvarint(*e.out(), uint64(len(value)))
	*e.out() = append(*e.out(), value...)
}

// Section starts a section of the name: the fields written after it, up to the next section or the
// end, are its own, read back through Decoder.Section.
func (e *Encoder) Section(name string) {
	e.closeSection()
	e.sections = binary.AppendUvarint(e.sections, uint64(len(name)))
	e.sections = append(e.sections, name...)
	e.section, e.started = len(e.sections), true
	e.sections = append(e.sections, make([]byte, lengthSize)...)
}

// AppendBinary implements encoding.BinaryAppender: the save of the fields written so far, behind
// its header, the format of its encoding, its checksum and its version, then its sections and the
// length of them all. It never fails.
func (e *Encoder) AppendBinary(dst []byte) ([]byte, error) {
	e.closeSection()
	var version, sections [4]byte
	binary.LittleEndian.PutUint32(version[:], e.version)
	binary.LittleEndian.PutUint32(sections[:], uint32(len(e.sections)))
	checksum := crc32.ChecksumIEEE(version[:])
	checksum = crc32.Update(checksum, crc32.IEEETable, e.fields)
	checksum = crc32.Update(checksum, crc32.IEEETable, e.sections)
	checksum = crc32.Update(checksum, crc32.IEEETable, sections[:])

	dst = append(dst, magic...)
	dst = append(dst, format)
	dst = binary.LittleEndian.AppendUint32(dst, checksum)
	dst = append(dst, version[:]...)

	dst = append(dst, e.fields...)
	dst = append(dst, e.sections...)

	return append(dst, sections[:]...), nil
}

// WriteFile writes the save to the file of the path, creating its directory. The save is written
// beside the file, synced to the disk and moved over it, so a write that fails, a game stopped
// while it writes and a power cut each leave the file holding either the save it held or this one,
// whole.
func (e *Encoder) WriteFile(path string) error {
	data, _ := e.AppendBinary(nil)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return errors.Wrap(err)
	}

	temporary := path + ".tmp"
	file, err := os.OpenFile(temporary, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return errors.Wrap(err)
	}

	_, err = file.Write(data)
	err = errors.Join(err, file.Sync(), file.Close())
	if err == nil {
		err = os.Rename(temporary, path)
	}
	if err != nil {
		os.Remove(temporary)
		return errors.Wrap(err)
	}

	return nil
}

// out returns the bytes the next field is written to: those of the save, or of its sections once
// one has started.
func (e *Encoder) out() *[]byte {
	if e.started {
		return &e.sections
	}

	return &e.fields
}

// closeSection writes the length of the section written last, where there is one.
func (e *Encoder) closeSection() {
	if !e.started {
		return
	}

	binary.LittleEndian.PutUint32(e.sections[e.section:], uint32(len(e.sections)-e.section-lengthSize))
}
