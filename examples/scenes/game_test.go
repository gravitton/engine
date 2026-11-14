package scenes_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/examples/scenes"
	"github.com/gravitton/engine/examples/scenes/scene"
	geom "github.com/gravitton/geometry"
)

func TestSetup(t *testing.T) {
	first, err := scenes.Setup(engine.Services{})
	assert.NoError(t, err)

	_, isTitle := first.(*scene.Title)
	assert.True(t, isTitle)
}

func TestConfig(t *testing.T) {
	assert.Equal(t, scenes.Config(), engine.Config{Title: "Scenes", Size: geom.Sz(640, 360)})
}
