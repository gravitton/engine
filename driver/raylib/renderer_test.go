package raylib

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gravitton/assert"
)

func TestVertexLayout(t *testing.T) {
	t.Run("is two points of float32 and a color", func(t *testing.T) {
		assert.Equal(t, vertexStride, int32(20))
	})
	t.Run("holds the texel after the position", func(t *testing.T) {
		assert.Equal(t, vertexTexel, int32(8))
	})
	t.Run("holds the color after the texel", func(t *testing.T) {
		assert.Equal(t, vertexColor, int32(16))
	})
}

func TestRenderer_Headers(t *testing.T) {
	tests := []struct {
		name     string
		version  rl.GlVersion
		vertex   string
		fragment string
	}{
		{"opens desktop OpenGL 3.3 in GLSL 3.30", rl.Opengl33, "#version 330\n", "#version 330\n"},
		{"opens desktop OpenGL 4.3 in GLSL 3.30", rl.Opengl43, "#version 330\n", "#version 330\n"},
		{"opens OpenGL ES 3 in GLSL ES 3.00", rl.OpenglEs30, "#version 300 es\n", "#version 300 es\n"},
		{"opens OpenGL ES 2 in GLSL ES 1.00", rl.OpenglEs20, "#version 100\n", "#version 100\n"},
		{"opens OpenGL 2.1 in nothing", rl.Opengl21, "", ""},
		{"opens OpenGL 1.1 in nothing", rl.Opengl11, "", ""},
		{"opens the software renderer in nothing", rl.OpenglSoftware, "", ""},
		{"opens a version it does not know in nothing", rl.GlVersion(99), "", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			vertex, fragment := (&renderer{}).headers(test.version)

			assert.HasPrefix(t, vertex, test.vertex)
			assert.HasPrefix(t, fragment, test.fragment)
		})
	}
}
