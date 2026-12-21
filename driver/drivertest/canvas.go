package drivertest

import (
	"image/color"

	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

// canvas fills the frame of a case, naming the textures it creates after those of the cases
// before it, and keeping the targets it created.
type canvas struct {
	frame   *driver.Frame
	screen  geom.Size[int]
	next    *draw.TextureID
	targets *[]draw.Texture
}

// create asks for a texture of the size and returns its ID.
func (c *canvas) create(size geom.Size[int]) draw.TextureID {
	*c.next++
	c.frame.Creates = append(c.frame.Creates, driver.Create{Texture: *c.next, Size: size})

	return *c.next
}

// createTarget asks for a target of the size and returns its ID.
func (c *canvas) createTarget(size geom.Size[int]) draw.TextureID {
	*c.next++
	c.frame.Creates = append(c.frame.Creates, driver.Create{Texture: *c.next, Size: size, Target: true})
	*c.targets = append(*c.targets, draw.Texture{ID: *c.next, Size: size, Target: true})

	return *c.next
}

// created returns the ID of the texture created last, by this case or an earlier frame of it.
func (c *canvas) created() draw.TextureID {
	return *c.next
}

// upload fills the texture with the colors, row by row.
func (c *canvas) upload(texture draw.TextureID, colors ...color.RGBA) {
	pixels := make([]byte, 0, 4*len(colors))
	for _, texel := range colors {
		pixels = append(pixels, texel.R, texel.G, texel.B, texel.A)
	}
	c.frame.Uploads = append(c.frame.Uploads, driver.Upload{Texture: texture, Pixels: pixels})
}

// free lets go of the textures.
func (c *canvas) free(textures ...draw.TextureID) {
	c.frame.Frees = append(c.frame.Frees, textures...)
}

// clear fills the screen with the color.
func (c *canvas) clear(fill color.RGBA) {
	c.frame.Clears = append(c.frame.Clears, driver.Clear{Color: fill})
}

// clearTarget fills the target with the color.
func (c *canvas) clearTarget(target draw.TextureID, fill color.RGBA) {
	c.frame.Clears = append(c.frame.Clears, driver.Clear{Target: target, Color: fill})
}

// quad is a box of a target, the screen where it is zero, drawn from a box of a texture in one
// color, or fading from it on the left to transparent on the right, as two triangles, after a
// number of vertices its draw spans and none of its indices name, sampled, changed, blended and
// clipped as given, the whole target for the zero clip.
type quad struct {
	target  draw.TextureID
	box     geom.Box[float32]
	texture draw.TextureID
	texels  geom.Box[float32]
	color   color.RGBA
	fading  bool
	reverse bool
	after   int
	filter  draw.Filter
	effect  draw.Effect
	blend   draw.Blend
	clip    draw.Clip
}

// quad draws the quad, its triangles clockwise on screen, or counter-clockwise when reversed, and
// nothing where its clip leaves none of its target.
func (c *canvas) quad(q quad) {
	clip, drawn := c.clip(q)
	if !drawn {
		return
	}

	first := uint32(len(c.frame.Vertices))
	c.frame.Vertices = append(c.frame.Vertices, make([]driver.Vertex, q.after)...)
	corners := [4][2]geom.Point[float32]{
		{q.box.Min, q.texels.Min},
		{geom.Pt(q.box.Max.X, q.box.Min.Y), geom.Pt(q.texels.Max.X, q.texels.Min.Y)},
		{q.box.Max, q.texels.Max},
		{geom.Pt(q.box.Min.X, q.box.Max.Y), geom.Pt(q.texels.Min.X, q.texels.Max.Y)},
	}
	for _, corner := range corners {
		vertex := driver.Vertex{Position: corner[0], Texel: corner[1], Color: q.color}
		if q.fading && corner[0].X == q.box.Max.X {
			vertex.Color = color.RGBA{}
		}
		c.frame.Vertices = append(c.frame.Vertices, vertex)
	}

	indices := [6]uint16{0, 1, 2, 0, 2, 3}
	if q.reverse {
		indices = [6]uint16{0, 2, 1, 0, 3, 2}
	}
	for i := range indices {
		indices[i] += uint16(q.after)
	}
	c.frame.Draws = append(c.frame.Draws, driver.Draw{
		Target:   q.target,
		Texture:  q.texture,
		Filter:   q.filter,
		Effect:   q.effect,
		Blend:    q.blend,
		Clip:     clip,
		Vertices: driver.Span{First: first, Count: uint32(q.after) + 4},
		Indices:  driver.Span{First: uint32(len(c.frame.Indices)), Count: 6},
	})
	c.frame.Indices = append(c.frame.Indices, indices[:]...)
}

// clip returns the box of the clip of the quad cut to its target, the whole target for the zero
// clip, as the contract promises a driver, and false where it leaves no pixel of the target.
func (c *canvas) clip(q quad) (geom.Box[int], bool) {
	box, _ := q.clip.ClipBox(geom.BoxFromSize(c.size(q.target))).Box()

	return box, box.Size().IsPositive()
}

// size returns the size of the target, the screen's for the zero ID and for a texture the cases did
// not create as a target.
func (c *canvas) size(target draw.TextureID) geom.Size[int] {
	for _, texture := range *c.targets {
		if texture.ID == target {
			return texture.Size
		}
	}

	return c.screen
}
