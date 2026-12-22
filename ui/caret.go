//engine:simulation

package ui

import (
	"unicode/utf8"

	"github.com/gravitton/engine/input"
)

// caret is where a text field or a text area edits its text: the index of the byte it lies before.
// The game may change the text under it, so every method first keeps it within the text it is given.
type caret int

// within returns the index of the caret kept within the text, at the start of the rune it lies in.
func (c caret) within(text string) int {
	index := min(max(int(c), 0), len(text))
	for index > 0 && index < len(text) && !utf8.RuneStart(text[index]) {
		index--
	}

	return index
}

// insert returns the text with the one typed put in at the caret, which moves after it.
func (c *caret) insert(text, typed string) string {
	index := c.within(text)
	*c = caret(index + len(typed))

	return text[:index] + typed + text[index:]
}

// pressKey returns the text edited by the key, and whether it is a key of the caret: Backspace and
// Delete take away the rune before and after it, and the left and right arrows move it a rune.
func (c *caret) pressKey(text string, key input.Key) (string, bool) {
	index := c.within(text)
	_, before := utf8.DecodeLastRuneInString(text[:index])
	_, after := utf8.DecodeRuneInString(text[index:])

	switch key {
	case input.KeyBackspace:
		*c = caret(index - before)
		return text[:index-before] + text[index:], true
	case input.KeyDelete:
		*c = caret(index)
		return text[:index] + text[index+after:], true
	case input.KeyArrowLeft:
		*c = caret(index - before)
		return text, true
	case input.KeyArrowRight:
		*c = caret(index + after)
		return text, true
	default:
		return text, false
	}
}
