package ebitengine

import (
	"os"
	"testing"

	"github.com/gravitton/engine/driver/drivertest"
)

var outcome = drivertest.Pending()

func TestMain(m *testing.M) {
	outcome = drivertest.Run(New())
	os.Exit(m.Run())
}

func TestDriver(t *testing.T) {
	outcome.Report(t)
}
