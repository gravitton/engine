//engine:simulation

package snapshot

import (
	"encoding/binary"
	"fmt"
	"reflect"
	"sync"
	"unsafe"
)

const (
	// hashOffset and hashPrime are the offset basis and the prime of 64-bit FNV-1a.
	hashOffset = 14695981039346656037
	hashPrime  = 1099511628211
)

// Stream visits state to hash it. The zero value has visited nothing.
type Stream struct {
	// hash is the 64-bit FNV-1a hash of the values visited, xor its offset basis, so that the zero
	// value holds the hash of nothing.
	hash uint64
}

// Value mixes one value of the state into the hash. It panics with ErrNotPlain for a T that is not
// plain data.
func (s *Stream) Value[T any](value *T) {
	memory := unsafe.Slice((*byte)(unsafe.Pointer(value)), unsafe.Sizeof(*value))
	for _, leaf := range leavesOf(reflect.TypeFor[T]()) {
		s.mix(memory[leaf.offset : leaf.offset+leaf.size])
	}
}

// Sum returns the hash of the values visited.
func (s *Stream) Sum() uint64 {
	return s.hash ^ hashOffset
}

// mix mixes the number held in memory into the hash, its bytes in little-endian order whatever
// the order of the machine.
func (s *Stream) mix(memory []byte) {
	var bytes [8]byte
	switch len(memory) {
	case 1:
		bytes[0] = memory[0]
	case 2:
		binary.LittleEndian.PutUint16(bytes[:], *(*uint16)(unsafe.Pointer(&memory[0])))
	case 4:
		binary.LittleEndian.PutUint32(bytes[:], *(*uint32)(unsafe.Pointer(&memory[0])))
	case 8:
		binary.LittleEndian.PutUint64(bytes[:], *(*uint64)(unsafe.Pointer(&memory[0])))
	}
	hash := s.hash ^ hashOffset
	for _, b := range bytes[:len(memory)] {
		hash ^= uint64(b)
		hash *= hashPrime
	}
	s.hash = hash ^ hashOffset
}

// leaf is a number within a value of plain data: where it lies and how many bytes it takes.
type leaf struct {
	offset uintptr
	size   uintptr
}

// leavesByType holds the numbers of every type of plain data a stream has visited. It holds no
// state of a simulation, so it changes no hash.
var leavesByType sync.Map

// leavesOf returns the numbers within a value of the type, in the order of its fields, and panics
// with ErrNotPlain for a type that is not plain data.
func leavesOf(t reflect.Type) []leaf {
	if found, ok := leavesByType.Load(t); ok {
		return found.([]leaf)
	}

	found := appendLeaves(nil, t, 0, t.String())
	leavesByType.Store(t, found)

	return found
}

// appendLeaves appends the numbers within a value of the type lying at the offset, and panics with
// ErrNotPlain, naming the path to the value that is not plain data.
func appendLeaves(dst []leaf, t reflect.Type, offset uintptr, path string) []leaf {
	switch t.Kind() {
	case reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return append(dst, leaf{offset: offset, size: t.Size()})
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
		panic(fmt.Errorf("%w: %s is a %s", ErrNotPlain, path, t.Kind()))
	}
}
