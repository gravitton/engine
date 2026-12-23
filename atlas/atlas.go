package atlas

import (
	"bytes"
	"encoding/json"
	"slices"

	"github.com/gravitton/engine/animation"
	"github.com/gravitton/engine/clock"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

// maxOrder is the most frames a tag that repeats plays, past any animation drawn by hand, so a broken
// count does not fill the memory.
const maxOrder = 1 << 16

// Atlas is the sprites packed into one picture, each the region of a frame or a slice named in the
// JSON beside it, and the animations of its tags, each a strip of its frames. The zero value names
// no sprite and no animation.
type Atlas struct {
	image   string
	sprites map[string]draw.Sprite
	tags    map[string]animation.Strip
}

// Parse returns the atlas of the JSON, and an error for data that is no atlas or breaks the format.
// A frame is named by its key or its file name, a trimmed frame keeps the center of the picture it
// was trimmed from at its origin, a slice is the region of its first key, in the frame that key
// starts at, and a frame of a tag ends at its time from the start of the tag rounded to a whole
// tick, at least a tick after the frame before, so a tag lasts its time within a tick, but for
// frames shorter than a tick, each of which lasts one. A tag is played forward, in reverse or back
// and forth, the frame it turns at shown once; with no repeat, or a repeat of zero, it loops, and
// otherwise it plays the given number of times and stays on its last frame, a turn of one played
// back and forth counting as one.
func Parse(data []byte) (Atlas, error) {
	var file atlasFile
	if err := json.Unmarshal(data, &file); err != nil {
		return Atlas{}, errors.Wrap(ErrNotAtlas).WithField("reason", "unreadable json").WithCause(err)
	}

	return file.atlas()
}

// Image returns the name of the picture of the atlas as its JSON gives it, empty where it gives
// none.
func (a Atlas) Image() string {
	return a.image
}

// Sprite returns the sprite of the frame or the slice of the name in the texture, and false for a
// name the atlas does not hold.
func (a Atlas) Sprite(texture draw.Texture, name string) (draw.Sprite, bool) {
	sprite, ok := a.sprites[name]
	if !ok {
		return draw.Sprite{}, false
	}
	sprite.Texture = texture

	return sprite, true
}

// Strip returns the strip of the frames of the tag in the texture, and false for a tag the atlas
// does not hold. It allocates the frames.
func (a Atlas) Strip(texture draw.Texture, tag string) (animation.Strip, bool) {
	strip, ok := a.tags[tag]
	if !ok {
		return animation.Strip{}, false
	}

	frames := slices.Clone(strip.Frames)
	for i := range frames {
		frames[i].Sprite.Texture = texture
	}

	return animation.Strip{Frames: frames, Loop: strip.Loop}, true
}

// atlasFile is the JSON of an atlas.
type atlasFile struct {
	Frames frameList `json:"frames"`
	Meta   struct {
		Image     string      `json:"image"`
		Size      sizeFile    `json:"size"`
		FrameTags []tagFile   `json:"frameTags"`
		Slices    []sliceFile `json:"slices"`
	} `json:"meta"`
}

// atlas returns the atlas of the file, and the error of what breaks the format.
func (f *atlasFile) atlas() (Atlas, error) {
	if len(f.Frames) == 0 {
		return Atlas{}, errors.Wrap(ErrNotAtlas).WithField("reason", "no frame")
	}

	a := Atlas{image: f.Meta.Image, sprites: map[string]draw.Sprite{}, tags: map[string]animation.Strip{}}
	sprites := make([]draw.Sprite, len(f.Frames))
	for i, frame := range f.Frames {
		sprite, err := f.sprite(frame)
		if err != nil {
			return Atlas{}, err
		}
		if err := f.name(a.sprites, frame.Filename, sprite); err != nil {
			return Atlas{}, err
		}
		sprites[i] = sprite
	}
	for _, slice := range f.Meta.Slices {
		region, err := slice.region(f.Frames)
		if err != nil {
			return Atlas{}, err
		}
		if err := f.name(a.sprites, slice.Name, draw.Sprite{Region: region}); err != nil {
			return Atlas{}, err
		}
	}
	for _, tag := range f.Meta.FrameTags {
		if err := f.tag(a.tags, tag, sprites); err != nil {
			return Atlas{}, err
		}
	}

	return a, nil
}

// sprite returns the sprite of the frame, its texture aside, its origin the center of the picture
// a trimmed frame was trimmed from, and the error of a frame turned, of no area, past the image or
// trimmed past the picture.
func (f *atlasFile) sprite(frame frameFile) (draw.Sprite, error) {
	if frame.Rotated {
		return draw.Sprite{}, errors.Wrap(ErrUnsupportedAtlas).WithField("reason", "rotated frame").WithField("name", frame.Filename)
	}

	region := frame.Frame.box()
	if region.Width() < 1 || region.Height() < 1 {
		return draw.Sprite{}, errors.Wrap(ErrInvalidAtlas).WithField("reason", "frame of no area").WithField("name", frame.Filename)
	}
	if region.Min.X < 0 || region.Min.Y < 0 || !f.Meta.Size.contains(region) {
		return draw.Sprite{}, errors.Wrap(ErrInvalidAtlas).WithField("reason", "frame past the image").WithField("name", frame.Filename)
	}
	if !frame.Trimmed {
		return draw.Sprite{Region: region}, nil
	}

	trimmed, source := frame.SpriteSourceSize.box(), frame.SourceSize.box()
	if trimmed.Size() != region.Size() || !source.ContainsBox(trimmed) {
		return draw.Sprite{}, errors.Wrap(ErrInvalidAtlas).WithField("reason", "frame trimmed past its picture").WithField("name", frame.Filename)
	}

	return draw.Sprite{Region: region, Origin: source.Float().Center().Subtract(trimmed.Float().Center()).Point()}, nil
}

// name adds the sprite of the name to the sprites, and returns the error of a name given twice. A
// frame of no name is left unnamed.
func (f *atlasFile) name(sprites map[string]draw.Sprite, name string, sprite draw.Sprite) error {
	if name == "" {
		return nil
	}
	if _, ok := sprites[name]; ok {
		return errors.Wrap(ErrInvalidAtlas).WithField("reason", "name given twice").WithField("name", name)
	}
	sprites[name] = sprite

	return nil
}

// tag adds the strip of the tag over the sprites of the frames to the strips, and returns the error
// of a tag given twice or breaking the format.
func (f *atlasFile) tag(strips map[string]animation.Strip, tag tagFile, sprites []draw.Sprite) error {
	if _, ok := strips[tag.Name]; ok {
		return errors.Wrap(ErrInvalidAtlas).WithField("reason", "tag given twice").WithField("name", tag.Name)
	}

	order, loop, err := tag.order(len(sprites))
	if err != nil {
		return err
	}

	frames := make([]animation.Frame, len(order))
	elapsed, ended := 0, 0
	for i, index := range order {
		frame := f.Frames[index]
		if frame.Duration < 1 {
			return errors.Wrap(ErrInvalidAtlas).WithField("reason", "frame of no duration").WithField("name", tag.Name).WithField("frame", index)
		}
		elapsed += frame.Duration
		ticks := max(1, (elapsed*clock.TickRate+500)/1000-ended)
		ended += ticks
		frames[i] = animation.Frame{Sprite: sprites[index], Ticks: ticks}
	}
	strips[tag.Name] = animation.Strip{Frames: frames, Loop: loop}

	return nil
}

// frameList is the frames of an atlas in the order the JSON gives them, from an object of names
// or an array.
type frameList []frameFile

// UnmarshalJSON reads the frames of an array, or of an object in the order of its names, which
// name the frames. The data is valid JSON, which Unmarshal checks before it calls it, so a token
// read is never an error.
func (l *frameList) UnmarshalJSON(data []byte) error {
	if data[0] == '[' {
		return json.Unmarshal(data, (*[]frameFile)(l))
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	if token, _ := decoder.Token(); token != json.Delim('{') {
		return errors.Wrap(ErrNotAtlas).WithField("reason", "frames neither an object nor an array")
	}
	for decoder.More() {
		name, _ := decoder.Token()

		var frame frameFile
		if err := decoder.Decode(&frame); err != nil {
			return err
		}
		frame.Filename = name.(string)
		*l = append(*l, frame)
	}

	return nil
}

// frameFile is a frame of the JSON, and of a trimmed one where its region lies in the picture it
// was trimmed from and the size of that picture.
type frameFile struct {
	Filename         string   `json:"filename"`
	Frame            rectFile `json:"frame"`
	Rotated          bool     `json:"rotated"`
	Trimmed          bool     `json:"trimmed"`
	SpriteSourceSize rectFile `json:"spriteSourceSize"`
	SourceSize       sizeFile `json:"sourceSize"`
	Duration         int      `json:"duration"`
}

// tagFile is a tag of the JSON, the frames from From to To, both included.
type tagFile struct {
	Name      string      `json:"name"`
	From      int         `json:"from"`
	To        int         `json:"to"`
	Direction string      `json:"direction"`
	Repeat    json.Number `json:"repeat"`
}

// order returns the indices of the frames the tag plays, in order, and whether it loops, or the
// error of a tag past the count of the frames, of an unknown direction or of a repeat of no count or
// of more than maxOrder frames.
func (t tagFile) order(count int) ([]int, bool, error) {
	if t.From < 0 || t.To >= count || t.From > t.To {
		return nil, false, errors.Wrap(ErrInvalidAtlas).WithField("reason", "tag past the frames").WithField("name", t.Name).WithField("from", t.From).WithField("to", t.To)
	}
	repeat, err := t.repeat()
	if err != nil {
		return nil, false, err
	}

	if repeat > maxOrder/(t.To-t.From+1) {
		return nil, false, errors.Wrap(ErrInvalidAtlas).WithField("reason", "repeat of too many frames").WithField("name", t.Name).WithField("repeat", t.Repeat.String())
	}

	pass := make([]int, 0, t.To-t.From+1)
	for index := t.From; index <= t.To; index++ {
		pass = append(pass, index)
	}

	var bounce bool
	switch t.Direction {
	case "", "forward":
	case "reverse":
		slices.Reverse(pass)
	case "pingpong":
		bounce = true
	case "pingpong_reverse":
		bounce = true
		slices.Reverse(pass)
	default:
		return nil, false, errors.Wrap(ErrInvalidAtlas).WithField("reason", "unknown direction").WithField("name", t.Name).WithField("direction", t.Direction)
	}

	if repeat == 0 {
		if bounce && len(pass) > 2 {
			back := slices.Clone(pass[1 : len(pass)-1])
			slices.Reverse(back)
			pass = append(pass, back...)
		}

		return pass, true, nil
	}

	order := slices.Clone(pass)
	for range repeat - 1 {
		if bounce {
			slices.Reverse(pass)
			order = append(order, pass[1:]...)
			continue
		}
		order = append(order, pass...)
	}

	return order, false, nil
}

// repeat returns the times the tag plays, zero for a tag that loops, or the error of a repeat that
// is no whole number or is negative.
func (t tagFile) repeat() (int, error) {
	if t.Repeat == "" {
		return 0, nil
	}

	repeat, err := t.Repeat.Int64()
	if err != nil || repeat < 0 {
		return 0, errors.Wrap(ErrInvalidAtlas).WithField("reason", "repeat of no count").WithField("name", t.Name).WithField("repeat", t.Repeat.String())
	}

	return int(repeat), nil
}

// sliceFile is a slice of the JSON, a region of the frames from each key on.
type sliceFile struct {
	Name string `json:"name"`
	Keys []struct {
		Frame  int      `json:"frame"`
		Bounds rectFile `json:"bounds"`
	} `json:"keys"`
}

// region returns the region of the first key of the slice in the image, given the frames, its
// bounds in the picture a trimmed frame was trimmed from, and the error of a slice of no key, past
// the frames, of no area or past its frame.
func (s sliceFile) region(frames []frameFile) (geom.Box[int], error) {
	if len(s.Keys) == 0 {
		return geom.Box[int]{}, errors.Wrap(ErrInvalidAtlas).WithField("reason", "slice of no key").WithField("name", s.Name)
	}

	key := s.Keys[0]
	if key.Frame < 0 || key.Frame >= len(frames) {
		return geom.Box[int]{}, errors.Wrap(ErrInvalidAtlas).WithField("reason", "slice past the frames").WithField("name", s.Name).WithField("frame", key.Frame)
	}

	bounds := key.Bounds.box()
	if bounds.Width() < 1 || bounds.Height() < 1 {
		return geom.Box[int]{}, errors.Wrap(ErrInvalidAtlas).WithField("reason", "slice of no area").WithField("name", s.Name)
	}
	frame := frames[key.Frame]
	if frame.Trimmed {
		bounds = bounds.Translate(frame.SpriteSourceSize.box().Min.Vector().Negate())
	}
	region := frame.Frame.box()
	if bounds.Min.X < 0 || bounds.Min.Y < 0 || !geom.BoxFromSize(region.Size()).ContainsBox(bounds) {
		return geom.Box[int]{}, errors.Wrap(ErrInvalidAtlas).WithField("reason", "slice past its frame").WithField("name", s.Name)
	}

	return bounds.Translate(region.Min.Vector()), nil
}

// rectFile is a rectangle of the JSON, its top-left corner and its size.
type rectFile struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

// box returns the box of the rectangle, empty for a negative size.
func (r rectFile) box() geom.Box[int] {
	return geom.BoxFromMin(geom.Pt(r.X, r.Y), geom.Sz(max(r.W, 0), max(r.H, 0)))
}

// sizeFile is the size of the image in the JSON, zero where it gives none.
type sizeFile struct {
	W int `json:"w"`
	H int `json:"h"`
}

// box returns the box of the size at the origin.
func (s sizeFile) box() geom.Box[int] {
	return geom.BoxFromSize(geom.Sz(s.W, s.H))
}

// contains reports whether the region lies in the image, which a size of zero does not bound.
func (s sizeFile) contains(region geom.Box[int]) bool {
	if s.W == 0 && s.H == 0 {
		return true
	}

	return s.box().ContainsBox(region)
}
