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
		{engine.SaveNone, "none"},
		{engine.SaveUnreadable, "unreadable"},
		{engine.SaveNewer, "newer"},
		{engine.SaveOlder, "older"},
		{engine.SaveCurrent, "current"},
		{engine.SaveStatus(255), "unknown"},
	} {
		t.Run(row.name, func(t *testing.T) {
			assert.Equal(t, row.status.String(), row.name)
		})
	}
}
