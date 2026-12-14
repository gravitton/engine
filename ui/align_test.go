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
		{ui.AlignCenter, "center"},
		{ui.AlignStart, "start"},
		{ui.AlignEnd, "end"},
		{ui.AlignFill, "fill"},
		{ui.Align(99), "unknown"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.align.String(), c.name)
		})
	}
}
