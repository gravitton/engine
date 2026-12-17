package raylib

import (
	"image/color"
	"slices"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

const (
	glUnsignedByte     = 0x1401
	glFloat            = 0x1406
	glOne              = 1
	glOneMinusSrcAlpha = 0x0303
	glDstAlpha         = 0x0304
	glDstColor         = 0x0306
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

// The shaders, in GLSL 3.30 but for the line that opens them and the output of the fragment shader,
// which their headers give.
const (
	vertexShader = `in vec2 vertexPosition;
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
	fragmentShader = `in vec2 uv;
in vec4 tint;

uniform sampler2D texture0;
uniform float desaturation;

void main() {
	vec4 drawn = texture(texture0, uv) * tint;
	float gray = dot(drawn.rgb, vec3(0.2126, 0.7152, 0.0722));
	color = vec4(mix(drawn.rgb, vec3(gray), desaturation), drawn.a);
}
`
)

// The headers of the shaders in each GLSL raylib may be built for: desktop OpenGL's 3.30, OpenGL
// ES 3's 3.00, and OpenGL ES 2's 1.00, which defines give the names of the later ones. A fragment
// shader runs at high precision where the device has it, so texels of a large texture stay apart.
const (
	desktopVertexHeader   = "#version 330\n"
	desktopFragmentHeader = "#version 330\nout vec4 color;\n"
	esVertexHeader        = "#version 300 es\n"
	esFragmentHeader      = "#version 300 es\nprecision highp float;\nout vec4 color;\n"
	legacyVertexHeader    = "#version 100\n#define in attribute\n#define out varying\n"
	legacyFragmentHeader  = "#version 100\n" +
		"#ifdef GL_FRAGMENT_PRECISION_HIGH\nprecision highp float;\n#else\nprecision mediump float;\n#endif\n" +
		"#define in varying\n#define texture texture2D\n#define color gl_FragColor\n"
)

// renderer keeps the textures of the engine as raylib textures and its targets as render textures,
// draws frames with them through its shader and its vertex buffers, and keeps the screenshot of the
// last, its pixels in a buffer it reuses. A target is drawn into upside down, so its first row is
// at the bottom of its framebuffer and at the top of its texture, as an upload's is.
type renderer struct {
	textures     map[draw.TextureID]rl.Texture2D
	targets      map[draw.TextureID]rl.RenderTexture2D
	shader       rl.Shader
	screen       int32
	size         int32
	flip         int32
	desaturation int32
	uniform      []float32
	buffers      buffers
	screenshot   driver.Screenshot
}

// buffers is the vertex array of the frame and its two buffers, which hold as many vertices and
// indices as their capacities.
type buffers struct {
	array      uint32
	vertices   uint32
	indices    uint32
	capacities [2]int
}

// newRenderer returns a renderer whose shader the function compiles, and ErrNoShader where it does
// not compile, which raylib reports by giving its default shader or none.
func newRenderer(compile func(vertex, fragment string) rl.Shader) (*renderer, error) {
	r := &renderer{textures: map[draw.TextureID]rl.Texture2D{}, targets: map[draw.TextureID]rl.RenderTexture2D{}, uniform: make([]float32, 2)}
	vertexHeader, fragmentHeader := r.headers(rl.GlVersion(rl.GetVersion()))
	r.shader = compile(vertexHeader+vertexShader, fragmentHeader+fragmentShader)
	if r.shader.ID == 0 || r.shader.ID == rl.GetShaderIdDefault() {
		return nil, ErrNoShader
	}
	r.screen = rl.GetShaderLocation(r.shader, "screenSize")
	r.size = rl.GetShaderLocation(r.shader, "textureSize")
	r.flip = rl.GetShaderLocation(r.shader, "flip")
	r.desaturation = rl.GetShaderLocation(r.shader, "desaturation")
	r.allocate(1<<12, 3<<11)

	return r, nil
}

// headers returns the headers of the vertex and the fragment shader in the GLSL of the version of
// OpenGL, and none for one the shaders are not written for.
func (r *renderer) headers(version rl.GlVersion) (vertex, fragment string) {
	switch version {
	case rl.Opengl33, rl.Opengl43:
		return desktopVertexHeader, desktopFragmentHeader
	case rl.OpenglEs30:
		return esVertexHeader, esFragmentHeader
	case rl.OpenglEs20:
		return legacyVertexHeader, legacyFragmentHeader
	case rl.OpenglSoftware, rl.Opengl11, rl.Opengl21:
		return "", ""
	}

	return "", ""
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
// blended premultiplied, captures the screen and lets go of what the frame frees.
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
	r.release(frame)
}

// release unloads the textures and the targets the frame frees, once its draws are done.
func (r *renderer) release(frame *driver.Frame) {
	for _, id := range frame.Frees {
		if texture, created := r.textures[id]; created {
			rl.UnloadTexture(texture)
			delete(r.textures, id)
		}
		if target, created := r.targets[id]; created {
			rl.UnloadRenderTexture(target)
			delete(r.targets, id)
		}
	}
}

// drawTriangles uploads the vertices and indices of the frame once and draws every run of them
// from its texture into its target by its blend, filter, clip and effect, but for those of a
// texture never created, a target never created as one or a clip that leaves none of the target,
// then gives raylib back its own state, drawing into the screen.
func (r *renderer) drawTriangles(frame *driver.Frame, screen geom.Size[int]) {
	rl.DrawRenderBatchActive()
	r.upload(frame)
	rl.DisableBackfaceCulling()

	r.into(0, screen)
	bound := draw.TextureID(0)
	for _, run := range frame.Draws {
		if run.Target != bound && !r.into(run.Target, screen) {
			continue
		}
		bound = run.Target

		texture, created := r.texture(run.Texture)
		if !created || !r.clip(run.Clip, run.Target, screen) {
			continue
		}

		r.blend(run.Blend)
		r.uniform[0] = float32(run.Effect.Desaturation)
		rl.SetShaderValue(r.shader, r.desaturation, r.uniform[:1], rl.ShaderUniformFloat)
		r.bind(texture, run.Filter)
		r.point(run.Vertices.First)
		rl.DrawVertexArrayElements(int32(run.Indices.First), int32(run.Indices.Count), nil)
	}

	rl.DisableScissorTest()
	r.into(0, screen)
	rl.DisableVertexArray()
	rl.DisableShader()
	rl.SetBlendMode(rl.BlendAlpha)
}

// blend makes the draws that follow blend by the blend, then binds the shader and the vertex
// buffers again: a change of raylib's mode draws raylib's own batch, which unbinds them.
func (r *renderer) blend(blend draw.Blend) {
	switch blend {
	case draw.BlendOver:
		rl.SetBlendFactors(glOne, glOneMinusSrcAlpha, glFuncAdd)
		rl.SetBlendMode(rl.BlendCustom)
	case draw.BlendAdd:
		rl.SetBlendFactors(glOne, glOne, glFuncAdd)
		rl.SetBlendMode(rl.BlendCustom)
	case draw.BlendMultiply:
		rl.SetBlendFactorsSeparate(glDstColor, glOneMinusSrcAlpha, glDstAlpha, glOneMinusSrcAlpha, glFuncAdd, glFuncAdd)
		rl.SetBlendMode(rl.BlendCustomSeparate)
	}

	rl.EnableShader(r.shader.ID)
	rl.EnableVertexArray(r.buffers.array)
	rl.EnableVertexBuffer(r.buffers.vertices)
}

// clip limits the draws that follow to the pixels of the target within the clip, the screen of the
// size for the zero ID, its whole for the zero clip, and reports false where the clip leaves none
// of it. The rows of the screen's framebuffer count from its bottom, and a target's from its top,
// since it is drawn into upside down.
func (r *renderer) clip(clip geom.Box[int], target draw.TextureID, screen geom.Size[int]) bool {
	if clip.IsZero() {
		rl.DisableScissorTest()

		return true
	}

	size, _ := r.extent(target, screen)
	within, ok := clip.ClipBox(geom.BoxFromSize(size))
	if !ok || !within.Size().IsPositive() {
		return false
	}

	row := size.Height - within.Max.Y
	if target != 0 {
		row = within.Min.Y
	}
	rl.EnableScissorTest()
	rl.Scissor(int32(within.Min.X), int32(row), int32(within.Width()), int32(within.Height()))

	return true
}

// into draws into the target, the screen of the size for the zero ID, through the shader, and
// reports whether it is one; a texture never created as a target leaves what is drawn into as it
// was.
func (r *renderer) into(target draw.TextureID, screen geom.Size[int]) bool {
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
func (r *renderer) extent(target draw.TextureID, screen geom.Size[int]) (geom.Size[int], float32) {
	if target != 0 {
		texture := r.targets[target].Texture

		return geom.Sz(int(texture.Width), int(texture.Height)), -1
	}

	return screen, 1
}

// bindTarget makes the target, the screen of the size for the zero ID, the framebuffer drawn and
// cleared into, and reports whether it is one; a texture never created as a target leaves the
// framebuffer as it was.
func (r *renderer) bindTarget(target draw.TextureID, screen geom.Size[int]) bool {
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
func (r *renderer) texture(id draw.TextureID) (rl.Texture2D, bool) {
	if id == 0 {
		return rl.Texture2D{ID: rl.GetTextureIdDefault(), Width: 1, Height: 1}, true
	}
	if target, created := r.targets[id]; created {
		return target.Texture, true
	}

	texture, created := r.textures[id]

	return texture, created
}

// bind samples the texture by the filter, in texels.
func (r *renderer) bind(texture rl.Texture2D, filter draw.Filter) {
	rl.SetTextureFilter(texture, r.filter(filter))
	rl.ActiveTextureSlot(0)
	rl.EnableTexture(texture.ID)
	r.set(r.size, float32(texture.Width), float32(texture.Height))
}

// filter returns the filter as raylib takes it, the nearest texel for one the contract does not
// name.
func (r *renderer) filter(filter draw.Filter) rl.TextureFilterMode {
	if filter == draw.FilterLinear {
		return rl.FilterBilinear
	}

	return rl.FilterPoint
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

// captureScreen reads the pixels of the screen into the screenshot when asked, or empties it.
func (r *renderer) captureScreen(asked bool) {
	if asked {
		image := rl.LoadImageFromScreen()
		colors := rl.LoadImageColors(image)
		pixels := slices.Grow(r.screenshot.Pixels[:0], 4*len(colors))
		for _, c := range colors {
			pixels = append(pixels, c.R, c.G, c.B, c.A)
		}
		r.screenshot = driver.Screenshot{Size: geom.Sz(int(image.Width), int(image.Height)), Pixels: pixels}
		rl.UnloadImageColors(colors)
		rl.UnloadImage(image)
		return
	}

	r.screenshot = driver.Screenshot{Pixels: r.screenshot.Pixels[:0]}
}
