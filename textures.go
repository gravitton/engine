package engine

import (
	"image"
	imagedraw "image/draw"

	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

// Textures creates the textures of a game, which gets it from its Services; one made elsewhere
// reaches no driver. What it is asked reaches the driver with the next display frame, so a game
// may create its textures in its setup, before the first one, or between two ticks, never in one.
type Textures struct {
	last    draw.TextureID
	creates []driver.Create
	uploads []driver.Upload
	frees   []draw.TextureID
	made    *[]draw.TextureID
	bakes   []*bake
	scale   float64
	phase   *phase
}

// CreateFromImage returns a texture of the size of the image, holding its pixels, and the zero
// texture for an empty image. It allocates the pixels converted to premultiplied RGBA. It panics
// with ErrInTick asked from a tick.
func (t *Textures) CreateFromImage(picture image.Image) draw.Texture {
	if t.phase.isTicking() {
		panic(ErrInTick)
	}
	bounds := picture.Bounds()
	if bounds.Empty() {
		return draw.Texture{}
	}

	texture := draw.Texture{ID: t.next(), Size: geom.SizeFromImage[int](bounds)}
	t.creates = append(t.creates, driver.Create{Texture: texture.ID, Size: texture.Size})
	t.upload(texture, picture)

	return texture
}

// CreateTarget returns a texture of the size a canvas draws into, transparent black until it is
// drawn into, and keeping its pixels from frame to frame. It panics with ErrEmptyTarget for a size
// of no area, and with ErrInTick asked from a tick.
func (t *Textures) CreateTarget(size geom.Size[int]) draw.Texture {
	if t.phase.isTicking() {
		panic(ErrInTick)
	}
	if !size.IsPositive() {
		panic(errors.Wrap(ErrEmptyTarget).WithField("size", size))
	}

	texture := draw.Texture{ID: t.next(), Size: size, Target: true}
	t.creates = append(t.creates, driver.Create{Texture: texture.ID, Size: size, Target: true})

	return texture
}

// Bake calls the function with how many pixels of the display a point spans, as Screen.Scale gives
// it, before the first frame is drawn, and again before the first drawn at another scale, as a
// window moves to another display, for what is made at the density of the display. Asked once a
// frame was drawn, it calls it at once. The textures the function creates are let go of once it is
// called again, so what it makes replaces what it made. It is called outside the ticks, so nothing
// a tick reads may follow from the scale; it is kept as long as the game runs. It panics with
// ErrInTick asked from a tick.
func (t *Textures) Bake(call func(scale float64)) {
	if t.phase.isTicking() {
		panic(ErrInTick)
	}

	asked := &bake{call: call}
	t.bakes = append(t.bakes, asked)
	if t.scale > 0 {
		t.run(asked)
	}
}

// bakeAt runs every bake for the scale of the frame to draw, where it is not the one of the last.
func (t *Textures) bakeAt(scale float64) {
	if scale == t.scale {
		return
	}

	t.scale = scale
	for _, asked := range t.bakes {
		t.run(asked)
	}
}

// run calls the bake at the scale of the display, and lets go of the textures it made before.
func (t *Textures) run(asked *bake) {
	replaced := asked.made
	asked.made = nil

	outer := t.record(&asked.made)
	asked.call(t.scale)
	t.record(outer)
	t.free(replaced)
}

// next returns the ID of a texture created, noted among those made while a recording runs.
func (t *Textures) next() draw.TextureID {
	t.last++
	if t.made != nil {
		*t.made = append(*t.made, t.last)
	}

	return t.last
}

// upload asks for the pixels of the picture, of the size of the texture, to replace what the
// texture holds, converted to premultiplied RGBA.
func (t *Textures) upload(texture draw.Texture, picture image.Image) {
	bounds := picture.Bounds()
	rgba := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	imagedraw.Draw(rgba, rgba.Rect, picture, bounds.Min, imagedraw.Src)

	t.uploads = append(t.uploads, driver.Upload{Texture: texture.ID, Pixels: rgba.Pix})
}

// record notes the textures created into the list until the recording is replaced, and returns the
// recording it replaces, nil for none, for the caller to put back.
func (t *Textures) record(made *[]draw.TextureID) *[]draw.TextureID {
	outer := t.made
	t.made = made

	return outer
}

// free asks for the textures to be let go of.
func (t *Textures) free(textures []draw.TextureID) {
	t.frees = append(t.frees, textures...)
}

// flush moves what the textures were asked since the last flush into the frame, keeping no pixels,
// which the frame borrows until it is reset.
func (t *Textures) flush(frame *driver.Frame) {
	frame.Creates = append(frame.Creates, t.creates...)
	frame.Uploads = append(frame.Uploads, t.uploads...)
	frame.Frees = append(frame.Frees, t.frees...)
	t.creates = t.creates[:0]
	clear(t.uploads)
	t.uploads = t.uploads[:0]
	t.frees = t.frees[:0]
}

// bake is a function called for the scale of the display and the textures it made last.
type bake struct {
	call func(scale float64)
	made []draw.TextureID
}
