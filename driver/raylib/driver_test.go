package raylib

import (
	"os"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/drivertest"
)

func TestMain(m *testing.M) {
	outcome = drivertest.Run(New())
	uncompiled = (&Driver{compile: func(string, string) rl.Shader {
		return rl.Shader{ID: rl.GetShaderIdDefault()}
	}}).Run(driver.Config{}, &mixer{})
	os.Exit(m.Run())
}

func TestDriver(t *testing.T) {
	outcome.Report(t)
}

func TestDriver_Run(t *testing.T) {
	assert.ErrorIs(t, uncompiled, ErrNoShader)
}

var (
	outcome    = drivertest.Pending()
	uncompiled error
)
