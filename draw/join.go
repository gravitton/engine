package draw

import "github.com/gravitton/errors"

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

	// JoinNone is the absence of a join.
	JoinNone Join = -1
)

// Joins returns every join but JoinNone, in order.
func Joins() [3]Join {
	return [3]Join{JoinMiter, JoinBevel, JoinRound}
}

// ParseJoin returns the join with the name String prints, and an error for any other string.
func ParseJoin(name string) (Join, error) {
	if name == JoinNone.String() {
		return JoinNone, nil
	}

	for _, join := range Joins() {
		if join.String() == name {
			return join, nil
		}
	}

	return JoinNone, errors.New("draw: unknown join").WithField("name", name)
}

// IsNone reports whether the join is none of JoinMiter, JoinBevel and JoinRound, so every other
// value counts as JoinNone.
func (j Join) IsNone() bool {
	return j != JoinMiter && j != JoinBevel && j != JoinRound
}

// String returns the name of the join without its Join prefix, such as "Miter".
func (j Join) String() string {
	switch j {
	case JoinMiter:
		return "Miter"
	case JoinBevel:
		return "Bevel"
	case JoinRound:
		return "Round"
	default:
		return "None"
	}
}

// MarshalText implements encoding.TextMarshaler with the name String prints.
func (j Join) MarshalText() ([]byte, error) {
	return []byte(j.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler through ParseJoin.
func (j *Join) UnmarshalText(text []byte) error {
	join, err := ParseJoin(string(text))
	if err != nil {
		return err
	}

	*j = join

	return nil
}
