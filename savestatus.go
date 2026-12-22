package engine

import "strconv"

// SaveStatus is what Saves.ReadVersion found kept under a name.
type SaveStatus uint8

const (
	// SaveNone is no save kept under the name.
	SaveNone SaveStatus = iota
	// SaveUnreadable is a save that could not be read, or bytes that are no save.
	SaveUnreadable
	// SaveNewer is a save of a version after the one the game writes, which it does not read.
	SaveNewer
	// SaveOlder is a save of a version before the one the game writes, which it migrates from.
	SaveOlder
	// SaveCurrent is a save of the version the game writes.
	SaveCurrent
)

// String returns the name of the status without its Save prefix, such as "Newer", and the type with
// the number for a value that is none of the constants, such as "SaveStatus(99)".
func (s SaveStatus) String() string {
	switch s {
	case SaveNone:
		return "None"
	case SaveUnreadable:
		return "Unreadable"
	case SaveNewer:
		return "Newer"
	case SaveOlder:
		return "Older"
	case SaveCurrent:
		return "Current"
	default:
		return "SaveStatus(" + strconv.Itoa(int(s)) + ")"
	}
}
