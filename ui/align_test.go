package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/ui"
)

func TestAlign_String(t *testing.T) {
	cases := []struct {
		align ui.Align
		name  string
	}{
		{ui.AlignCenter, "Center"},
		{ui.AlignStart, "Start"},
		{ui.AlignEnd, "End"},
		{ui.AlignFill, "Fill"},
		{ui.Align(99), "Align(99)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.align.String(), c.name)
		})
	}
}
