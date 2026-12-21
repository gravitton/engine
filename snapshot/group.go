//engine:simulation

package snapshot

// Group is a run of values whose number and types may change from tick to tick: it is visited
// before its values and again after them, through Stream.Visit. A capture keeps how many values
// the group held, so a restore puts them back while they are the values captured and skips the
// rest of the group, leaving the values after the group to restore as they would; a stream of the
// layout hashes the group as one value, whatever it holds. A value of the group the capture does
// not hold makes no error. The zero value is a group not opened; a group is opened and closed in
// one pass of one stream, and one a visit panicked within is set back to its zero value before it
// is visited again.
type Group struct {
	// open reports whether the group was visited once in this pass.
	open bool
	// values is where the values of the group begin in a capture and end in a restore.
	values int
	// bytes is where the size of the group lies in a capture and where its values end in a restore.
	bytes int
	// failed reports whether the restore had failed before the group.
	failed bool
}
