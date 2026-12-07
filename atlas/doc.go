// Package atlas reads the sprites packed into one picture, and the animations they make, from the
// JSON a packer or an editor of sprites writes beside it: an [Atlas] names the region of each
// sprite, and the frames of each animation with the time each is shown.
//
// [Parse] reads the JSON of TexturePacker, its frames given as an object of names or an array of
// them, which Aseprite and most packers write too, and the extensions Aseprite adds to it: the
// duration of each frame, the tags that make animations of its frames, played forward, in reverse
// or back and forth, looping or repeated a number of times, and the slices that name regions of a
// frame. A frame a packer trimmed of its empty border is drawn where the whole picture would be,
// the center of that picture at the origin of its sprite; a turned frame is refused. The picture is
// loaded on its own, by the name [Atlas.Image] returns, and the atlas gives its sprites and strips
// once given its texture.
//
// An error of Parse is one of [ErrNotAtlas], [ErrInvalidAtlas] and [ErrUnsupportedAtlas], wrapped
// with what was wrong, the name of the frame, slice or tag and what else broke as fields, and the
// error of the JSON as its cause; nothing here panics.
package atlas
