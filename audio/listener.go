//engine:simulation

package audio

import geom "github.com/gravitton/geometry"

// Listener is who hears the sounds a game places in its world: where it stands and how far it
// hears, plain data a scene keeps or makes each tick. It pans by the offset across alone, so a game
// that turns its camera places a sound at its offset turned. Its zero value hears everywhere,
// centered.
type Listener struct {
	// At is where the listener stands.
	At geom.Point[float64]
	// Spread is how far across a sound lies to be panned to its side all the way; zero or less pans
	// none.
	Spread float64
	// Hearing is how far a sound is heard, a sound at it heard and none past it; zero or less hears
	// every sound.
	Hearing float64
	// Fading is the decibels a sound loses at the edge of hearing, lost evenly with the distance.
	Fading float32
}

// Place returns the playback of a sound at the point: panned by how far across from the listener
// it lies, of the spread, and quieter by its distance, of the hearing, of the fading, and false
// where it lies past hearing.
func (l Listener) Place(at geom.Point[float64], playback Playback) (Playback, bool) {
	offset := at.Subtract(l.At)
	if l.Spread > 0 {
		playback.Pan = float32(geom.Clamp(offset.X/l.Spread, -1, 1))
	}
	if l.Hearing <= 0 {
		return playback, true
	}

	distance := offset.Length()
	if distance > l.Hearing {
		return playback, false
	}
	playback.Volume -= float32(float32(distance/l.Hearing) * l.Fading)

	return playback, true
}
