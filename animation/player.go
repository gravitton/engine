//engine:simulation

package animation

// Player is where a sprite is in an animation, plain data. The zero value plays no animation.
type Player struct {
	// Animation is the animation played.
	Animation Animation
	// Ticks is the number of ticks since the animation started.
	Ticks int
}

// Play returns the player at the start of the animation, or the player itself where it plays the
// animation already, done or not, so asking for the animation of a state every tick does not
// restart it. Player{Animation: animation} starts it over.
func (p Player) Play(animation Animation) Player {
	if p.Animation == animation {
		return p
	}

	return Player{Animation: animation}
}

// Tick returns the player a tick further into its animation.
func (p Player) Tick() Player {
	p.Ticks++

	return p
}
