package main

import (
	"github.com/gravitton/engine/audio"
	geom "github.com/gravitton/geometry"
)

// sound plays the sound heard by the ship from the point: from the side of the screen the point
// lies on, the copy nearest the ship taken, and quieter the farther it is, out of hearing at the
// most. Sound is what the player hears of a tick, never what a tick reads.
func (p *play) sound(s sound, at geom.Point[float64]) {
	offset := world.nearest(at, p.ship.position).Subtract(p.ship.position).Rotate(-p.camera.Current().Angle)
	distance := offset.Length()
	if distance > hearing {
		return
	}

	pan := geom.Clamp(offset.X/panReach, -1, 1)
	p.game.audio.Play(s.clip, audio.Playback{Volume: s.volume - float32(distance/hearing*farFading), Pan: float32(pan)})
}

// thrum starts the rumble of the thrust, looping, as the ship starts thrusting, and stops it as
// the ship stops, the mixer fading it out.
func (p *play) thrum() {
	switch {
	case p.ship.thrusting && p.rumble == 0:
		loop := p.game.sounds.thrust
		p.rumble = p.game.audio.Play(loop.clip, audio.Playback{Volume: loop.volume, Loop: true})
	case !p.ship.thrusting && p.rumble != 0:
		p.game.audio.Stop(p.rumble)
		p.rumble = 0
	}
}
