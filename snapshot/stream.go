//engine:simulation

package snapshot

import (
	"encoding/binary"
	"reflect"
	"sync"
	"unsafe"

	"github.com/gravitton/errors"
)

const (
	// hashOffset and hashPrime are the offset basis and the prime of 64-bit FNV-1a.
	hashOffset = 14695981039346656037
	hashPrime  = 1099511628211
)

// The modes of a stream.
const (
	modeHash mode = iota
	modeCapture
	modeRestore
)

// Stream visits state, value by value, to hash it, to capture it, or to restore a capture into
// it. The zero value hashes and has visited nothing; CaptureTo and RestoreFrom return the others.
type Stream struct {
	// mode is what the stream does with the values it visits.
	mode mode
	// hash is the 64-bit FNV-1a hash of the values a hashing stream visited, xor its offset basis,
	// so that the zero value holds the hash of nothing.
	hash uint64
	// capture is the capture a capturing stream fills and a restoring stream reads.
	capture *Capture
	// restored is the number of values a restoring stream has put back.
	restored int
	// offset is the number of bytes of the capture the values put back took.
	offset int
	// failed reports whether a restoring stream met a value the capture does not hold next.
	failed bool
}

// CaptureTo returns a stream that captures the values it visits into the capture, emptied first
// and its memory kept, so a capture reused allocates nothing once it has room.
func CaptureTo(capture *Capture) Stream {
	capture.data = capture.data[:0]
	capture.types = capture.types[:0]

	return Stream{mode: modeCapture, capture: capture}
}

// RestoreFrom returns a stream that puts the values of the capture back into the values it
// visits, in the order they were captured.
func RestoreFrom(capture *Capture) Stream {
	return Stream{mode: modeRestore, capture: capture}
}

// Value visits one value of the state. It panics with ErrNotPlain for a T that is not plain data.
func (s *Stream) Value[T any](value *T) {
	t := reflect.TypeFor[T]()
	layout := layoutOf(t)
	memory := unsafe.Slice((*byte)(unsafe.Pointer(value)), unsafe.Sizeof(*value))

	switch s.mode {
	case modeHash:
		for _, leaf := range layout.leaves {
			s.mix(leaf, memory)
		}
	case modeCapture:
		s.capture.append(t, layout, memory)
	case modeRestore:
		s.restore(t, layout, memory)
	}
}

// Sum returns the hash of the values a hashing stream visited, and the hash of nothing for a
// stream that captures or restores.
func (s *Stream) Sum() uint64 {
	return s.hash ^ hashOffset
}

// Err returns ErrMismatch for a restoring stream that visited other values than its capture
// holds: one of another type, more values or fewer. A restore stops at the first value of another
// type or beyond the capture, and leaves it and every value after it as it was.
func (s *Stream) Err() error {
	if s.mode == modeRestore && (s.failed || s.restored != len(s.capture.types)) {
		return ErrMismatch
	}

	return nil
}

// mix mixes the number of the leaf within memory into the hash, a byte at a time.
func (s *Stream) mix(leaf leaf, memory []byte) {
	bytes, size := leaf.littleEndian(memory)
	hash := s.hash ^ hashOffset
	for _, b := range bytes[:size] {
		hash ^= uint64(b)
		hash *= hashPrime
	}
	s.hash = hash ^ hashOffset
}

// restore puts the next value of the capture back into memory, a value of the type laid out by
// the layout, unless the capture holds no such value next.
func (s *Stream) restore(t reflect.Type, layout layout, memory []byte) {
	if s.failed || s.restored == len(s.capture.types) || s.capture.types[s.restored] != t {
		s.failed = true
		return
	}

	for _, run := range layout.runs {
		s.offset += copy(run.of(memory), s.capture.data[s.offset:])
	}
	s.restored++
}

// Capture is the state a stream captured, to be restored by the same process: the numbers of
// every value visited, none of the bytes between them, so two captures of equal state hold the
// same, and the type of each. A copy shares the memory of the capture it copies. The zero value
// holds nothing.
type Capture struct {
	// data is the numbers of the values captured, one value after another.
	data []byte
	// types is the type of each value captured, in the order captured.
	types []reflect.Type
}

// append appends the value held in memory, of the type laid out by the layout.
func (c *Capture) append(t reflect.Type, layout layout, memory []byte) {
	c.types = append(c.types, t)
	for _, run := range layout.runs {
		c.data = append(c.data, run.of(memory)...)
	}
}

// layout is where the numbers within a value of a type lie: each number, in the order of its
// fields, and the runs of numbers with no byte between them.
type layout struct {
	leaves []leaf
	runs   []leaf
}

// layoutsByType holds the layout of every type of plain data a stream has visited. It holds no
// state of a simulation, so it changes no hash.
var layoutsByType sync.Map

// layoutOf returns the layout of a value of the type, and panics with ErrNotPlain for a type that
// is not plain data.
func layoutOf(t reflect.Type) layout {
	if found, ok := layoutsByType.Load(t); ok {
		return found.(layout)
	}

	leaves := appendLeaves(nil, t, 0, t.String())
	found := layout{leaves: leaves, runs: runsOf(leaves)}
	layoutsByType.Store(t, found)

	return found
}

// leaf is a range of bytes within a value of plain data, a number or a run of them: where it
// lies, how many bytes it takes and, for a number, its kind.
type leaf struct {
	offset uintptr
	size   uintptr
	kind   reflect.Kind
}

// of returns the bytes of memory, a value of plain data, the leaf takes.
func (l leaf) of(memory []byte) []byte {
	return memory[l.offset : l.offset+l.size]
}

// littleEndian returns the bytes of the number of the leaf within memory, lowest first whatever
// the order of the machine, and how many there are: an int or a uint widened to 64 bits whatever
// its size on the machine.
func (l leaf) littleEndian(memory []byte) ([8]byte, int) {
	var bytes [8]byte
	pointer := unsafe.Pointer(&memory[l.offset])
	switch {
	case l.kind == reflect.Int:
		binary.LittleEndian.PutUint64(bytes[:], uint64(*(*int)(pointer)))
		return bytes, 8
	case l.kind == reflect.Uint:
		binary.LittleEndian.PutUint64(bytes[:], uint64(*(*uint)(pointer)))
		return bytes, 8
	case l.size == 1:
		bytes[0] = *(*uint8)(pointer)
	case l.size == 2:
		binary.LittleEndian.PutUint16(bytes[:], *(*uint16)(pointer))
	case l.size == 4:
		binary.LittleEndian.PutUint32(bytes[:], *(*uint32)(pointer))
	case l.size == 8:
		binary.LittleEndian.PutUint64(bytes[:], *(*uint64)(pointer))
	}

	return bytes, int(l.size)
}

// appendLeaves appends the numbers within a value of the type lying at the offset, and panics with
// ErrNotPlain, naming the path to the value that is not plain data.
func appendLeaves(dst []leaf, t reflect.Type, offset uintptr, path string) []leaf {
	switch t.Kind() {
	case reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return append(dst, leaf{offset: offset, size: t.Size(), kind: t.Kind()})
	case reflect.Complex64, reflect.Complex128:
		half := t.Size() / 2
		return append(dst, leaf{offset: offset, size: half}, leaf{offset: offset + half, size: half})
	case reflect.Array:
		for i := range t.Len() {
			dst = appendLeaves(dst, t.Elem(), offset+uintptr(i)*t.Elem().Size(), path+"[]")
		}
		return dst
	case reflect.Struct:
		for i := range t.NumField() {
			field := t.Field(i)
			dst = appendLeaves(dst, field.Type, offset+field.Offset, path+"."+field.Name)
		}
		return dst
	default:
		panic(errors.Wrap(ErrNotPlain).WithField("path", path).WithField("kind", t.Kind().String()))
	}
}

// runsOf returns the leaves, numbers in the order of the fields, joined where one ends where the
// next begins.
func runsOf(leaves []leaf) []leaf {
	var runs []leaf
	for _, next := range leaves {
		if last := len(runs) - 1; last >= 0 && runs[last].offset+runs[last].size == next.offset {
			runs[last].size += next.size
			continue
		}
		runs = append(runs, next)
	}

	return runs
}

// mode is what a stream does with the values it visits.
type mode uint8
