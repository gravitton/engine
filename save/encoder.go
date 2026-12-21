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
)

// Encoder writes the fields of a save of a version, for a Decoder to read back in the order they
// were written.
type Encoder struct {
	version uint32
	fields  []byte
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

	e.fields = append(e.fields, b)
}

// Int writes a signed integer.
func (e *Encoder) Int(value int64) {
	e.fields = binary.AppendVarint(e.fields, value)
}

// Uint writes an unsigned integer.
func (e *Encoder) Uint(value uint64) {
	e.fields = binary.AppendUvarint(e.fields, value)
}

// Uint64 writes an unsigned integer in eight bytes, for one that fills them, such as a hash.
func (e *Encoder) Uint64(value uint64) {
	e.fields = binary.LittleEndian.AppendUint64(e.fields, value)
}

// Float writes a floating-point number, every bit of it.
func (e *Encoder) Float(value float64) {
	e.fields = binary.LittleEndian.AppendUint64(e.fields, math.Float64bits(value))
}

// Text writes a string.
func (e *Encoder) Text(value string) {
	e.fields = binary.AppendUvarint(e.fields, uint64(len(value)))
	e.fields = append(e.fields, value...)
}

// AppendBinary implements encoding.BinaryAppender: the save of the fields written so far, behind
// its header, the format of its encoding, its checksum and its version. It never fails.
func (e *Encoder) AppendBinary(dst []byte) ([]byte, error) {
	var version [4]byte
	binary.LittleEndian.PutUint32(version[:], e.version)
	checksum := crc32.Update(crc32.ChecksumIEEE(version[:]), crc32.IEEETable, e.fields)

	dst = append(dst, magic...)
	dst = append(dst, format)
	dst = binary.LittleEndian.AppendUint32(dst, checksum)
	dst = append(dst, version[:]...)

	return append(dst, e.fields...), nil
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
