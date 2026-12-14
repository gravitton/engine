package input

// MaxText is how many runes the text of a tick holds; those typed past it are dropped.
const MaxText = 32

// Text is the runes typed since the tick before, in the order typed, as many as MaxText: what the
// layout of the keyboard makes of the keys, which name only where they sit. The zero value is no
// text.
type Text struct {
	runes [MaxText]rune
	count uint8
}

// Add returns the text with the rune after its own, and the text as it is where it is full.
func (t Text) Add(r rune) Text {
	if int(t.count) == MaxText {
		return t
	}

	t.runes[t.count] = r
	t.count++

	return t
}

// Append returns the text with the runes of the given one after its own, as many as fit.
func (t Text) Append(text Text) Text {
	for _, r := range text.runes[:text.count] {
		t = t.Add(r)
	}

	return t
}

// IsEmpty reports whether no rune was typed.
func (t Text) IsEmpty() bool {
	return t.count == 0
}

// String returns the runes typed, in the order typed.
func (t Text) String() string {
	return string(t.runes[:t.count])
}
