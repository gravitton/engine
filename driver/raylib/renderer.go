package raylib

import (
	"image/color"
	"slices"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

const (
	glUnsignedByte     = 0x1401
	glFloat            = 0x1406
	glOne              = 1
	glOneMinusSrcAlpha = 0x0303
	glFuncAdd          = 0x8006
)

// The locations raylib binds the attributes of a shader to, and the layout of a driver.Vertex the
// vertex buffer holds as it is.
const (
	attributePosition = 0
	attributeTexel    = 1
	attributeColor    = 3
	vertexStride      = int32(unsafe.Sizeof(driver.Vertex{}))
	vertexTexel       = int32(unsafe.Offsetof(driver.Vertex{}.Texel))
	vertexColor       = int32(unsafe.Offsetof(driver.Vertex{}.Color))
)

const vertexShader = `#version 330
in vec2 vertexPosition;
in vec2 vertexTexCoord;
in vec4 vertexColor;

uniform vec2 screenSize;
uniform vec2 textureSize;

out vec2 uv;
out vec4 tint;

void main() {
	uv = vertexTexCoord / textureSize;
	tint = vertexColor;
	vec2 unit = vertexPosition / screenSize;
	gl_Position = vec4(unit.x * 2.0 - 1.0, 1.0 - unit.y * 2.0, 0.0, 1.0);
}
`

const fragmentShader = `#version 330
in vec2 uv;
in vec4 tint;

uniform sampler2D texture0;

out vec4 color;

void main() {
	color = texture(texture0, uv) * tint;
}
`

// renderer keeps the textures of the engine as raylib textures, draws frames with them through
// its shader and its vertex buffers, and keeps the capture of the last, its pixels in a buffer it
// reuses.
type renderer struct {
	textures map[driver.TextureID]rl.Texture2D
	shader   rl.Shader
	screen   int32
	size     int32
	uniform  []float32
	buffers  buffers
	capture  driver.Capture
}

// buffers is the vertex array of the frame and its two buffers, which hold as many vertices and
// indices as their capacities.
type buffers struct {
	array      uint32
	vertices   uint32
	indices    uint32
	capacities [2]int
}

func newRenderer() *renderer {
	r := &renderer{textures: map[driver.TextureID]rl.Texture2D{}, uniform: make([]float32, 2)}
	r.shader = rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	r.screen = rl.GetShaderLocation(r.shader, "screenSize")
	r.size = rl.GetShaderLocation(r.shader, "textureSize")
	r.allocate(1<<12, 3<<11)

	return r
}

// unload frees the textures, the buffers and the shader.
func (r *renderer) unload() {
	for _, texture := range r.textures {
		rl.UnloadTexture(texture)
	}
	r.free()
	rl.UnloadShader(r.shader)
}

// apply creates the textures of the frame, transparent black and clamped at their edges, and
// writes their uploads, but for those of a texture never created.
func (r *renderer) apply(frame *driver.Frame) {
	for _, create := range frame.Creates {
		image := rl.GenImageColor(create.Size.Width, create.Size.Height, color.RGBA{})
		texture := rl.LoadTextureFromImage(image)
		rl.UnloadImage(image)
		rl.SetTextureWrap(texture, rl.WrapClamp)
		r.textures[create.Texture] = texture
	}
	for _, upload := range frame.Uploads {
		if texture, created := r.textures[upload.Texture]; created {
			rl.UpdateTexture(texture, upload.Pixels)
		}
	}
}

// draw clears the screen and fills it with the clears and the draws of the frame, blended
// premultiplied, and captures the screen.
func (r *renderer) draw(frame *driver.Frame, screen geom.Size[int]) {
	rl.ClearBackground(color.RGBA{})
	for _, c := range frame.Clears {
		rl.ClearColor(c.Color.R, c.Color.G, c.Color.B, c.Color.A)
		rl.ClearScreenBuffers()
	}

	if len(frame.Draws) > 0 {
		r.drawTriangles(frame, screen)
	}

	r.captureScreen(frame.Capture)
}

// drawTriangles uploads the vertices and indices of the frame once and draws every run of them
// from its texture, but for those of a texture never created, then gives raylib back its own
// state.
func (r *renderer) drawTriangles(frame *driver.Frame, screen geom.Size[int]) {
	rl.DrawRenderBatchActive()
	r.upload(frame)
	rl.SetBlendFactors(glOne, glOneMinusSrcAlpha, glFuncAdd)
	rl.SetBlendMode(rl.BlendCustom)
	rl.DisableBackfaceCulling()

	rl.EnableShader(r.shader.ID)
	rl.EnableVertexArray(r.buffers.array)
	rl.EnableVertexBuffer(r.buffers.vertices)
	r.set(r.screen, float32(screen.Width), float32(screen.Height))
	for _, run := range frame.Draws {
		texture, created := r.texture(run.Texture)
		if !created {
			continue
		}

		r.bind(texture)
		r.point(run.Vertices.First)
		rl.DrawVertexArrayElements(int32(run.Indices.First), int32(run.Indices.Count), nil)
	}

	rl.DisableVertexArray()
	rl.DisableShader()
	rl.SetBlendMode(rl.BlendAlpha)
}

// upload writes the vertices and indices of the frame into the buffers, growing them first when
// they are too small.
func (r *renderer) upload(frame *driver.Frame) {
	if len(frame.Vertices) > r.buffers.capacities[0] || len(frame.Indices) > r.buffers.capacities[1] {
		r.free()
		r.allocate(max(len(frame.Vertices), 2*r.buffers.capacities[0]), max(len(frame.Indices), 2*r.buffers.capacities[1]))
	}
	rl.EnableVertexArray(r.buffers.array)
	rl.UpdateVertexBuffer(r.buffers.vertices, frame.Vertices, 0)
	rl.UpdateVertexBufferElements(r.buffers.indices, frame.Indices, 0)
}

// allocate creates the vertex array and its buffers, of the capacities.
func (r *renderer) allocate(vertices, indices int) {
	r.buffers.array = rl.LoadVertexArray()
	rl.EnableVertexArray(r.buffers.array)
	r.buffers.vertices = rl.LoadVertexBuffer(make([]driver.Vertex, vertices), true)
	r.buffers.indices = rl.LoadVertexBufferElement(make([]uint16, indices), true)
	rl.EnableVertexAttribute(attributePosition)
	rl.EnableVertexAttribute(attributeTexel)
	rl.EnableVertexAttribute(attributeColor)
	rl.DisableVertexArray()
	r.buffers.capacities = [2]int{vertices, indices}
}

// free deletes the vertex array and its buffers.
func (r *renderer) free() {
	rl.UnloadVertexBuffer(r.buffers.vertices)
	rl.UnloadVertexBuffer(r.buffers.indices)
	rl.UnloadVertexArray(r.buffers.array)
}

// texture returns the texture of the ID, raylib's white one of a single texel for the zero ID, and
// false for one never created.
func (r *renderer) texture(id driver.TextureID) (rl.Texture2D, bool) {
	if id == 0 {
		return rl.Texture2D{ID: rl.GetTextureIdDefault(), Width: 1, Height: 1}, true
	}

	texture, created := r.textures[id]

	return texture, created
}

// bind samples the texture, in texels.
func (r *renderer) bind(texture rl.Texture2D) {
	rl.ActiveTextureSlot(0)
	rl.EnableTexture(texture.ID)
	r.set(r.size, float32(texture.Width), float32(texture.Height))
}

// set sets the vector uniform at the location of the shader.
func (r *renderer) set(location int32, x, y float32) {
	r.uniform[0], r.uniform[1] = x, y
	rl.SetShaderValue(r.shader, location, r.uniform, rl.ShaderUniformVec2)
}

// point points the attributes of the shader at the vertices from the index, which the indices of
// a draw count from.
func (r *renderer) point(first uint32) {
	offset := int32(first) * vertexStride
	rl.SetVertexAttribute(attributePosition, 2, glFloat, false, vertexStride, offset)
	rl.SetVertexAttribute(attributeTexel, 2, glFloat, false, vertexStride, offset+vertexTexel)
	rl.SetVertexAttribute(attributeColor, 4, glUnsignedByte, true, vertexStride, offset+vertexColor)
}

// captureScreen reads the pixels of the screen into the capture when asked, or empties it.
func (r *renderer) captureScreen(asked bool) {
	if asked {
		image := rl.LoadImageFromScreen()
		colors := rl.LoadImageColors(image)
		pixels := slices.Grow(r.capture.Pixels[:0], 4*len(colors))
		for _, c := range colors {
			pixels = append(pixels, c.R, c.G, c.B, c.A)
		}
		r.capture = driver.Capture{Size: geom.Sz(int(image.Width), int(image.Height)), Pixels: pixels}
		rl.UnloadImageColors(colors)
		rl.UnloadImage(image)
		return
	}

	r.capture = driver.Capture{Pixels: r.capture.Pixels[:0]}
}
