package engine

import "strconv"

// SaveStatus is what Saves.ReadVersion found kept under a name.
type SaveStatus uint8

const (
	// SaveNone is no save kept under the name.
	SaveNone SaveStatus = iota
	// SaveFailed is a read that failed before it told what is kept, as of a file the game may not
	// open: a save may be there whole, so a game keeps none of its own over it.
	SaveFailed
	// SaveUnreadable is bytes that are no save, such as a file damaged.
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
	case SaveFailed:
		return "Failed"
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
