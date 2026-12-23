//engine:simulation

package snapshot

import (
	"encoding/binary"
	"math"
	"reflect"
	"slices"
	"sync"
	"unsafe"

	"github.com/gravitton/errors"
)

const (
	// hashOffset and hashPrime are the offset basis and the prime of 64-bit FNV-1a.
	hashOffset = 14695981039346656037
	hashPrime  = 1099511628211
	// groupSize is the bytes a capture keeps of the size of a group: how many values it holds and
	// how many bytes they take.
	groupSize = 16
	// groupLayout is what a stream of the layout hashes of a group, whatever it holds.
	groupLayout = 0x67726f7570
	// nan32 and nan64 are the bits every NaN of a type is hashed as.
	nan32 = 0x7fc00000
	nan64 = 0x7ff8000000000000
)

// The modes of a stream.
const (
	modeHash mode = iota
	modeHashLayout
	modeCapture
	modeRestore
)

// Stream visits state, value by value, to hash it or its layout, to capture it, or to restore a
// capture into it. The zero value hashes and has visited nothing; HashLayout, CaptureTo and
// RestoreFrom return the others.
type Stream struct {
	// mode is what the stream does with the values it visits.
	mode mode
	// hash is the hash of the values a hashing stream visited, or of their layout.
	hash fnv
	// capture is the capture a capturing stream fills and a restoring stream reads.
	capture *Capture
	// restored is the number of values a restoring stream has put back.
	restored int
	// offset is the number of bytes of the capture the values put back took.
	offset int
	// failed reports whether a restoring stream met a value the capture does not hold next.
	failed bool
	// grouped is how many groups a stream of the layout is within, whose values it hashes nothing
	// of.
	grouped int
}

// HashLayout returns a stream that hashes how the values it visits are laid out, not what they
// hold: the type of each, the kind of every number and the name of every field within it, and the
// length of every array, the same on every architecture.
func HashLayout() Stream {
	return Stream{mode: modeHashLayout}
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
	s.value(reflect.TypeFor[T](), unsafe.Pointer(value))
}

// Slice visits a slice of the state: its length and its elements. A restore sets the length,
// within the capacity where it fits and in new memory past it. It panics with ErrNotPlain for an E
// that is not plain data.
func (s *Stream) Slice[E any](slice *[]E) {
	t := reflect.TypeFor[[]E]()
	layout := layoutOf(t.Elem())
	length, ok := s.length(t, len(*slice))
	if !ok {
		return
	}

	*slice = slices.Grow((*slice)[:0], length)[:length]
	s.elements(layout, unsafe.Pointer(unsafe.SliceData(*slice)), length)
}

// Text visits a string of the state: its length and its bytes. A restore leaves a string equal
// to the one captured as it is, and sets one that differs anew, in new memory.
func (s *Stream) Text(text *string) {
	s.text(reflect.TypeFor[string](), text)
}

// Visit visits the value the pointer points to, a slice as Slice does, a string as Text does and
// any other as Value does, so a value visited by one is restored by the other; a string of a type
// of its own is visited as of that type, which a value Text captured does not restore into; a
// Group opens or closes the group. It panics with ErrNotPointer for anything but a pointer, and
// with ErrNotPlain for a value that is not plain data.
func (s *Stream) Visit(pointer any) {
	value := reflect.ValueOf(pointer)
	if value.Kind() != reflect.Pointer {
		panic(errors.Wrap(ErrNotPointer).WithField("kind", value.Kind().String()))
	}

	if group, ok := pointer.(*Group); ok {
		s.group(group)
		return
	}

	target := value.Elem()
	switch target.Kind() {
	case reflect.Slice:
		s.slice(target)
	case reflect.String:
		s.text(target.Type(), (*string)(value.UnsafePointer()))
	default:
		s.value(target.Type(), value.UnsafePointer())
	}
}

// Sum returns the hash of the values a hashing stream visited, or of their layout for a stream of
// HashLayout, and the hash of nothing for a stream that captures or restores.
func (s *Stream) Sum() uint64 {
	return s.hash.sum()
}

// Err returns ErrMismatch for a restoring stream that visited other values than its capture
// holds: one of another type, more values or fewer. A restore stops at the first value of another
// type or beyond the capture, and leaves it and every value after it as it was, but for a value
// within a group, which skips the rest of the group and goes on after it with no error.
func (s *Stream) Err() error {
	if s.mode == modeRestore && (s.failed || s.restored != len(s.capture.types)) {
		return ErrMismatch
	}

	return nil
}

// group opens the group at its first visit and closes it at its second. A capture records how
// many values and bytes the group holds, a restore reads them as it opens the group and skips to
// its end as it closes it, forgiving a value within it the capture does not hold, and a stream of
// the layout hashes the group as one value, none of what it holds.
func (s *Stream) group(group *Group) {
	group.open = !group.open
	switch s.mode {
	case modeHash:
	case modeHashLayout:
		if group.open {
			s.hash = s.hash.word(groupLayout)
			s.grouped++
			return
		}
		s.grouped--
	case modeCapture:
		s.captureGroup(group)
	case modeRestore:
		s.restoreGroup(group)
	}
}

// captureGroup records the group as it opens, with room for its size, and its size as it closes:
// the values it holds and their bytes.
func (s *Stream) captureGroup(group *Group) {
	if group.open {
		s.capture.types = append(s.capture.types, reflect.TypeFor[Group]())
		group.values, group.bytes = len(s.capture.types), len(s.capture.data)
		s.capture.data = append(s.capture.data, make([]byte, groupSize)...)
		return
	}

	header := s.capture.data[group.bytes:]
	binary.LittleEndian.PutUint64(header, uint64(len(s.capture.types)-group.values))
	binary.LittleEndian.PutUint64(header[8:], uint64(len(s.capture.data)-group.bytes-groupSize))
}

// restoreGroup reads the size of the group as it opens, where the capture holds one next, and goes
// on past what the group holds as it closes, failing again only where the stream failed before it
// or the capture held no group.
func (s *Stream) restoreGroup(group *Group) {
	if group.open {
		group.failed = s.failed
		if !s.begin(reflect.TypeFor[Group]()) {
			group.values, group.bytes, group.failed = s.restored, s.offset, true
			return
		}
		header := s.capture.data[s.offset:]
		s.offset += groupSize
		group.values = s.restored + int(binary.LittleEndian.Uint64(header))
		group.bytes = s.offset + int(binary.LittleEndian.Uint64(header[8:]))
		return
	}

	s.restored, s.offset, s.failed = group.values, group.bytes, group.failed
}

// slice visits the slice the value is: its length and its elements, a restore setting the length
// as Slice does.
func (s *Stream) slice(target reflect.Value) {
	layout := layoutOf(target.Type().Elem())
	length, ok := s.length(target.Type(), target.Len())
	if !ok {
		return
	}

	target.SetLen(0)
	target.Grow(length)
	target.SetLen(length)
	s.elements(layout, target.UnsafePointer(), length)
}

// text visits a string of the type: its length and its bytes, a restore setting it as Text
// does.
func (s *Stream) text(t reflect.Type, text *string) {
	length, ok := s.length(t, len(*text))
	if !ok {
		return
	}

	switch s.mode {
	case modeHash:
		s.hash = s.hash.bytes(unsafe.Slice(unsafe.StringData(*text), length))
	case modeCapture:
		s.capture.data = append(s.capture.data, *text...)
	case modeRestore:
		restored := s.capture.data[s.offset : s.offset+length]
		s.offset += length
		if string(restored) != *text {
			*text = string(restored)
		}
	}
}

// begin starts the visit of a value of the type: a stream of the layout hashes its layout and
// visits nothing within it, a capturing stream records the type, and a restoring stream reports
// whether the capture holds a value of the type next, failing for good once it does not.
func (s *Stream) begin(t reflect.Type) bool {
	switch s.mode {
	case modeHash:
	case modeHashLayout:
		if s.grouped == 0 {
			s.hash = s.hash.word(layoutHashOf(t))
		}
		return false
	case modeCapture:
		s.capture.types = append(s.capture.types, t)
	case modeRestore:
		if s.failed || s.restored == len(s.capture.types) || s.capture.types[s.restored] != t {
			s.failed = true
			return false
		}
		s.restored++
	}

	return true
}

// value visits the value of the type at the pointer.
func (s *Stream) value(t reflect.Type, pointer unsafe.Pointer) {
	layout := layoutOf(t)
	if s.begin(t) {
		s.visit(layout, pointer)
	}
}

// length begins the visit of a slice of the type and visits its length, and returns the length a
// restore put back, or the one given, and false where a restore holds no such slice next.
func (s *Stream) length(t reflect.Type, length int) (int, bool) {
	if !s.begin(t) {
		return 0, false
	}

	visited := uint64(length)
	s.visit(lengthLayout, unsafe.Pointer(&visited))

	return int(visited), true
}

// elements visits the number of elements laid out by the layout, one after another from data.
func (s *Stream) elements(layout layout, data unsafe.Pointer, length int) {
	for i := range length {
		s.visit(layout, unsafe.Add(data, uintptr(i)*layout.size))
	}
}

// visit hashes, captures or restores the numbers of the value at the pointer, laid out by the
// layout.
func (s *Stream) visit(layout layout, pointer unsafe.Pointer) {
	memory := unsafe.Slice((*byte)(pointer), layout.size)
	switch s.mode {
	case modeHash:
		for _, leaf := range layout.leaves {
			s.mix(leaf, memory)
		}
	case modeCapture:
		for _, run := range layout.runs {
			s.capture.data = append(s.capture.data, run.of(memory)...)
		}
	case modeRestore:
		for _, run := range layout.runs {
			s.offset += copy(run.of(memory), s.capture.data[s.offset:])
		}
	}
}

// mix mixes the number of the leaf within memory into the hash, a byte at a time.
func (s *Stream) mix(leaf leaf, memory []byte) {
	bytes, size := leaf.littleEndian(memory)
	s.hash = s.hash.bytes(bytes[:size])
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

// layout is where the numbers within a value of a type lie: the size of the value, each number,
// in the order of its fields, and the runs of numbers with no byte between them.
type layout struct {
	size   uintptr
	leaves []leaf
	runs   []leaf
	hash   uint64
}

// layoutsByType holds the layout of every type of plain data a stream has visited. It holds no
// state of a simulation, so it changes no hash.
var layoutsByType sync.Map

// lengthLayout is the layout of the length of a slice, visited as a 64-bit number.
var lengthLayout = layoutOf(reflect.TypeFor[uint64]())

// layoutOf returns the layout of a value of the type, and panics with ErrNotPlain for a type that
// is not plain data.
func layoutOf(t reflect.Type) layout {
	if found, ok := layoutsByType.Load(t); ok {
		return found.(layout)
	}

	leaves := appendLeaves(nil, t, 0, t.String())
	found := layout{size: t.Size(), leaves: leaves, runs: runsOf(leaves), hash: fnv(0).layout(t).sum()}
	layoutsByType.Store(t, found)

	return found
}

// layoutHashOf returns the hash of the layout of a value of the type, of a string, or of a slice of
// plain data, and panics with ErrNotPlain for one that is not plain data.
func layoutHashOf(t reflect.Type) uint64 {
	if t.Kind() == reflect.String {
		return fnv(0).word(uint64(reflect.String)).sum()
	}

	if t.Kind() == reflect.Slice {
		return fnv(0).word(uint64(reflect.Slice)).word(layoutOf(t.Elem()).hash).sum()
	}

	return layoutOf(t).hash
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
// its size on the machine, and every NaN as one, since the bits of a computed one differ between
// architectures.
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
	case l.kind == reflect.Float32 && math.IsNaN(float64(*(*float32)(pointer))):
		binary.LittleEndian.PutUint32(bytes[:], nan32)
	case l.kind == reflect.Float64 && math.IsNaN(*(*float64)(pointer)):
		binary.LittleEndian.PutUint64(bytes[:], nan64)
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

// fnv is a 64-bit FNV-1a hash, held xor its offset basis, so that the zero value is the hash of
// nothing.
type fnv uint64

// sum returns the hash.
func (h fnv) sum() uint64 {
	return uint64(h) ^ hashOffset
}

// bytes returns the hash with the bytes mixed in, one at a time.
func (h fnv) bytes(bytes []byte) fnv {
	hash := h.sum()
	for _, b := range bytes {
		hash ^= uint64(b)
		hash *= hashPrime
	}

	return fnv(hash ^ hashOffset)
}

// word returns the hash with the bytes of the word mixed in, lowest first.
func (h fnv) word(word uint64) fnv {
	var bytes [8]byte
	binary.LittleEndian.PutUint64(bytes[:], word)

	return h.bytes(bytes[:])
}

// text returns the hash with the length of the text and its bytes mixed in, so that no two texts
// in a row mix as another two do.
func (h fnv) text(text string) fnv {
	return h.word(uint64(len(text))).bytes([]byte(text))
}

// layout returns the hash with how a value of plain data of the type is laid out mixed in: its
// type and kind, the length and the element of an array, and the name and the type of every field
// of a struct, none of the sizes and offsets that differ between architectures.
func (h fnv) layout(t reflect.Type) fnv {
	h = h.text(t.String()).word(uint64(t.Kind()))
	switch t.Kind() {
	case reflect.Array:
		return h.word(uint64(t.Len())).layout(t.Elem())
	case reflect.Struct:
		for i := range t.NumField() {
			h = h.text(t.Field(i).Name).layout(t.Field(i).Type)
		}
		return h
	default:
		return h
	}
}

// mode is what a stream does with the values it visits.
type mode uint8
