package engine

import (
	"image"
	imagedraw "image/draw"

	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

// Textures creates the textures of a game, which gets it from its Services; one made elsewhere
// reaches no driver. What it is asked reaches the driver with the next display frame, so a game
// may create its textures in its setup, before the first one.
type Textures struct {
	last    driver.TextureID
	creates []driver.Create
	uploads []driver.Upload
}

// CreateFromImage returns a texture of the size of the image, holding its pixels, and the zero
// texture for an empty image. It allocates the pixels converted to premultiplied RGBA.
func (t *Textures) CreateFromImage(picture image.Image) draw.Texture {
	bounds := picture.Bounds()
	if bounds.Empty() {
		return draw.Texture{}
	}

	rgba := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	imagedraw.Draw(rgba, rgba.Rect, picture, bounds.Min, imagedraw.Src)

	t.last++
	texture := draw.Texture{ID: t.last, Size: geom.SizeFromImage[int](bounds)}
	t.creates = append(t.creates, driver.Create{Texture: texture.ID, Size: texture.Size})
	t.uploads = append(t.uploads, driver.Upload{Texture: texture.ID, Pixels: rgba.Pix})

	return texture
}

// flush moves what the textures were asked since the last flush into the frame, keeping no pixels,
// which the frame borrows until it is reset.
func (t *Textures) flush(frame *driver.Frame) {
	frame.Creates = append(frame.Creates, t.creates...)
	frame.Uploads = append(frame.Uploads, t.uploads...)
	t.creates = t.creates[:0]
	clear(t.uploads)
	t.uploads = t.uploads[:0]
}
