package draw

import "strconv"

// Join is how a stroke turns a corner of its path, on the outer side of the turn.
type Join int

const (
	// JoinMiter extends the two sides until they meet in a point, or bevels the corner where that
	// point reaches past the miter limit of the stroke.
	JoinMiter Join = iota
	// JoinBevel cuts the corner straight across from one side to the other.
	JoinBevel
	// JoinRound rounds the corner with an arc of half the width about it.
	JoinRound
	// joinCount is the number of joins, kept after the last of them.
	joinCount
)

// Joins returns every join, in order.
func Joins() [joinCount]Join {
	return [joinCount]Join{JoinMiter, JoinBevel, JoinRound}
}

// IsValid reports whether the join is one of the constants.
func (j Join) IsValid() bool {
	return j >= 0 && j < joinCount
}

// String returns the name of the join without its Join prefix, such as "Miter", and the type with
// the number for a value that is none of the constants, such as "Join(7)".
func (j Join) String() string {
	switch j {
	case JoinMiter:
		return "Miter"
	case JoinBevel:
		return "Bevel"
	case JoinRound:
		return "Round"
	default:
		return "Join(" + strconv.Itoa(int(j)) + ")"
	}
}
