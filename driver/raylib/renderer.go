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
uniform float flip;

out vec2 uv;
out vec4 tint;

void main() {
	uv = vertexTexCoord / textureSize;
	tint = vertexColor;
	vec2 unit = vertexPosition / screenSize;
	gl_Position = vec4(unit.x * 2.0 - 1.0, flip * (1.0 - unit.y * 2.0), 0.0, 1.0);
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

// renderer keeps the textures of the engine as raylib textures and its targets as render
// textures, draws frames with them through its shader and its vertex buffers, and keeps the capture
// of the last, its pixels in a buffer it reuses. A target is drawn into upside down, so its first
// row is at the bottom of its framebuffer and at the top of its texture, as an upload's is.
type renderer struct {
	textures map[driver.TextureID]rl.Texture2D
	targets  map[driver.TextureID]rl.RenderTexture2D
	shader   rl.Shader
	screen   int32
	size     int32
	flip     int32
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
	r := &renderer{textures: map[driver.TextureID]rl.Texture2D{}, targets: map[driver.TextureID]rl.RenderTexture2D{}, uniform: make([]float32, 2)}
	r.shader = rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	r.screen = rl.GetShaderLocation(r.shader, "screenSize")
	r.size = rl.GetShaderLocation(r.shader, "textureSize")
	r.flip = rl.GetShaderLocation(r.shader, "flip")
	r.allocate(1<<12, 3<<11)

	return r
}

// unload frees the textures, the targets, the buffers and the shader.
func (r *renderer) unload() {
	for _, texture := range r.textures {
		rl.UnloadTexture(texture)
	}
	for _, target := range r.targets {
		rl.UnloadRenderTexture(target)
	}
	r.free()
	rl.UnloadShader(r.shader)
}

// apply creates the textures and the targets of the frame, transparent black and clamped at their
// edges, and writes their uploads, but for those of a texture never created.
func (r *renderer) apply(frame *driver.Frame) {
	for _, create := range frame.Creates {
		if create.Target {
			r.createTarget(create)
			continue
		}

		image := rl.GenImageColor(create.Size.Width, create.Size.Height, color.RGBA{})
		texture := rl.LoadTextureFromImage(image)
		rl.UnloadImage(image)
		rl.SetTextureWrap(texture, rl.WrapClamp)
		r.textures[create.Texture] = texture
	}
	for _, upload := range frame.Uploads {
		if texture, created := r.texture(upload.Texture); created {
			rl.UpdateTexture(texture, upload.Pixels)
		}
	}
}

// createTarget creates the render texture of the target, cleared, since a framebuffer starts with
// whatever its memory held.
func (r *renderer) createTarget(create driver.Create) {
	target := rl.LoadRenderTexture(int32(create.Size.Width), int32(create.Size.Height))
	rl.SetTextureWrap(target.Texture, rl.WrapClamp)
	r.targets[create.Texture] = target
	rl.EnableFramebuffer(target.ID)
	rl.Viewport(0, 0, target.Texture.Width, target.Texture.Height)
	rl.ClearColor(0, 0, 0, 0)
	rl.ClearScreenBuffers()
	rl.DisableFramebuffer()
}

// draw clears the screen and fills it and the targets with the clears and the draws of the frame,
// blended premultiplied, and captures the screen.
func (r *renderer) draw(frame *driver.Frame, screen geom.Size[int]) {
	rl.ClearBackground(color.RGBA{})
	for _, c := range frame.Clears {
		if r.bindTarget(c.Target, screen) {
			rl.ClearColor(c.Color.R, c.Color.G, c.Color.B, c.Color.A)
			rl.ClearScreenBuffers()
		}
	}
	r.bindTarget(0, screen)

	if len(frame.Draws) > 0 {
		r.drawTriangles(frame, screen)
	}

	r.captureScreen(frame.Capture)
}

// drawTriangles uploads the vertices and indices of the frame once and draws every run of them
// from its texture into its target, but for those of a texture never created or a target never
// created as one, then gives raylib back its own state, drawing into the screen.
func (r *renderer) drawTriangles(frame *driver.Frame, screen geom.Size[int]) {
	rl.DrawRenderBatchActive()
	r.upload(frame)
	rl.SetBlendFactors(glOne, glOneMinusSrcAlpha, glFuncAdd)
	rl.SetBlendMode(rl.BlendCustom)
	rl.DisableBackfaceCulling()

	rl.EnableShader(r.shader.ID)
	rl.EnableVertexArray(r.buffers.array)
	rl.EnableVertexBuffer(r.buffers.vertices)
	r.into(0, screen)
	bound := driver.TextureID(0)
	for _, run := range frame.Draws {
		if run.Target != bound && !r.into(run.Target, screen) {
			continue
		}
		bound = run.Target

		texture, created := r.texture(run.Texture)
		if !created {
			continue
		}

		r.bind(texture)
		r.point(run.Vertices.First)
		rl.DrawVertexArrayElements(int32(run.Indices.First), int32(run.Indices.Count), nil)
	}

	r.into(0, screen)
	rl.DisableVertexArray()
	rl.DisableShader()
	rl.SetBlendMode(rl.BlendAlpha)
}

// into draws into the target, the screen of the size for the zero ID, through the shader, and
// reports whether it is one; a texture never created as a target leaves what is drawn into as it
// was.
func (r *renderer) into(target driver.TextureID, screen geom.Size[int]) bool {
	if !r.bindTarget(target, screen) {
		return false
	}

	size, flip := r.extent(target, screen)
	r.set(r.screen, float32(size.Width), float32(size.Height))
	r.uniform[0] = flip
	rl.SetShaderValue(r.shader, r.flip, r.uniform[:1], rl.ShaderUniformFloat)

	return true
}

// extent returns the size of the target, the screen of the size for the zero ID, and the sign its
// rows are drawn in: down the screen, and up a target.
func (r *renderer) extent(target driver.TextureID, screen geom.Size[int]) (geom.Size[int], float32) {
	if target != 0 {
		texture := r.targets[target].Texture

		return geom.Sz(int(texture.Width), int(texture.Height)), -1
	}

	return screen, 1
}

// bindTarget makes the target, the screen of the size for the zero ID, the framebuffer drawn and
// cleared into, and reports whether it is one; a texture never created as a target leaves the
// framebuffer as it was.
func (r *renderer) bindTarget(target driver.TextureID, screen geom.Size[int]) bool {
	if target == 0 {
		rl.DisableFramebuffer()
		rl.Viewport(0, 0, int32(screen.Width), int32(screen.Height))

		return true
	}

	framebuffer, created := r.targets[target]
	if !created {
		return false
	}

	rl.EnableFramebuffer(framebuffer.ID)
	rl.Viewport(0, 0, framebuffer.Texture.Width, framebuffer.Texture.Height)

	return true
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

// texture returns the texture of the ID, raylib's white one of a single texel for the zero ID, the
// texture of a target for a target, and false for one never created.
func (r *renderer) texture(id driver.TextureID) (rl.Texture2D, bool) {
	if id == 0 {
		return rl.Texture2D{ID: rl.GetTextureIdDefault(), Width: 1, Height: 1}, true
	}
	if target, created := r.targets[id]; created {
		return target.Texture, true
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
