package engine_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
)

func TestSaveStatus_String(t *testing.T) {
	for _, row := range []struct {
		status engine.SaveStatus
		name   string
	}{
		{engine.SaveNone, "None"},
		{engine.SaveFailed, "Failed"},
		{engine.SaveUnreadable, "Unreadable"},
		{engine.SaveNewer, "Newer"},
		{engine.SaveOlder, "Older"},
		{engine.SaveCurrent, "Current"},
		{engine.SaveStatus(255), "SaveStatus(255)"},
	} {
		t.Run(row.name, func(t *testing.T) {
			assert.Equal(t, row.status.String(), row.name)
		})
	}
}
