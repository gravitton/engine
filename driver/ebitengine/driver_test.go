package ebitengine

import (
	"os"
	"testing"

	"github.com/gravitton/engine/driver/drivertest"
)

func TestMain(m *testing.M) {
	outcome = drivertest.Run(New())
	os.Exit(m.Run())
}

func TestDriver(t *testing.T) {
	outcome.Report(t)
}

var outcome = drivertest.Pending()
