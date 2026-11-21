package engine

import "github.com/gravitton/engine/input"

// Scenes is the stack of scenes of a game. Its changes are queued and applied after the tick
// that queues them, in the order queued, so a scene never leaves in the middle of its own Tick; a
// change queued outside a tick is applied after the next one. The top scene ticks, after the
// scenes it keeps ticking below it, and popping the last scene ends the game. The zero value is an
// empty stack with nothing queued.
type Scenes struct {
	entries  []sceneEntry
	commands []sceneCommand
	contexts []*input.Bindings
}

// Push queues the scene to go on top of the stack. It panics with ErrNoScene for a nil scene.
func (s *Scenes) Push(scene Scene, flags SceneFlags) {
	if scene == nil {
		panic(ErrNoScene)
	}

	s.commands = append(s.commands, sceneCommand{operation: scenePush, scene: scene, flags: flags})
}

// Pop queues the removal of the top scene, whichever scene queues it: a scene ticking below the
// top pops the top, not itself. Popping an empty stack does nothing.
func (s *Scenes) Pop() {
	s.commands = append(s.commands, sceneCommand{operation: scenePop})
}

// Replace queues the removal of the top scene and the scene in its place; on an empty stack it is
// a Push. It panics with ErrNoScene for a nil scene.
func (s *Scenes) Replace(scene Scene, flags SceneFlags) {
	if scene == nil {
		panic(ErrNoScene)
	}

	s.commands = append(s.commands, sceneCommand{operation: sceneReplace, scene: scene, flags: flags})
}

// actions returns the actions of the tick after previous, read from the state through the bindings
// of the scenes that tick, the top scene's first.
func (s *Scenes) actions(previous input.Actions, state input.State) input.Actions {
	s.contexts = s.contexts[:0]
	lowest := s.lowest(KeepBelowTicking)
	for i := len(s.entries) - 1; i >= lowest; i-- {
		s.contexts = append(s.contexts, s.entries[i].bindings)
	}

	return previous.Next(state, s.contexts...)
}

// tick ticks the top scene and the scenes it keeps ticking below it, bottom first.
func (s *Scenes) tick(context *Context) {
	for i := s.lowest(KeepBelowTicking); i < len(s.entries); i++ {
		s.entries[i].scene.Tick(context)
		s.entries[i].frozen = false
	}
}

// apply runs the queued commands in order and empties the queue, keeping its capacity.
func (s *Scenes) apply() {
	for i, c := range s.commands {
		s.commands[i] = sceneCommand{}

		switch c.operation {
		case scenePush:
			s.pushEntry(c.scene, c.flags)
		case scenePop:
			s.popEntry()
		case sceneReplace:
			s.popEntry()
			s.pushEntry(c.scene, c.flags)
		}
	}
	s.commands = s.commands[:0]
}

func (s *Scenes) pushEntry(scene Scene, flags SceneFlags) {
	entry := sceneEntry{scene: scene, flags: flags}
	if binder, ok := scene.(Binder); ok {
		entry.bindings = binder.Bindings()
	}
	if snapshotter, ok := scene.(Snapshotter); ok {
		entry.snapshotter = snapshotter
	}
	s.entries = append(s.entries, entry)
}

func (s *Scenes) popEntry() {
	if len(s.entries) == 0 {
		return
	}

	last := len(s.entries) - 1
	s.entries[last] = sceneEntry{}
	s.entries = s.entries[:last]
}

// draw draws the top scene and the scenes it keeps drawn below it, bottom first, each on a layer
// of its own: a scene that ticks alpha past its last tick, one that does not at its last tick. A
// scene drawn at its last tick stays there until it ticks again, since the alpha of a frame lies
// behind the state it was just drawn at.
func (s *Scenes) draw(screen *Screen, alpha float64) {
	ticking := s.lowest(KeepBelowTicking)
	for i := s.lowest(KeepBelowDrawn); i < len(s.entries); i++ {
		e := &s.entries[i]
		e.frozen = e.frozen || i < ticking
		at := alpha
		if e.frozen {
			at = 1
		}
		e.scene.Draw(screen, at)
		screen.raise()
	}
}

// lowest returns the index of the lowest scene the scenes above it keep by the flag, the top
// scene's where it keeps nothing by it.
func (s *Scenes) lowest(flag SceneFlags) int {
	i := len(s.entries) - 1
	for i > 0 && s.entries[i].flags&flag != 0 {
		i--
	}

	return i
}

func (s *Scenes) isEmpty() bool {
	return len(s.entries) == 0
}

// SceneFlags are what a scene keeps of the scenes below it, chosen where it is pushed or replaces
// the top, and combined with |.
type SceneFlags uint8

const (
	// KeepNone keeps nothing of the scenes below: only the scene is drawn, and only it ticks.
	KeepNone SceneFlags = 0
	// KeepBelowDrawn keeps the scene below drawn, beneath this one whatever orders either uses.
	KeepBelowDrawn SceneFlags = 1 << (iota - 1)
	// KeepBelowTicking keeps the scene below ticking, before this one in every tick.
	KeepBelowTicking
)

// sceneEntry is a scene on the stack, with the flags it was pushed with, its bindings if it is a
// Binder, itself as a Snapshotter if it is one, and whether it was drawn at its last tick and has
// not ticked since.
type sceneEntry struct {
	scene       Scene
	flags       SceneFlags
	bindings    *input.Bindings
	snapshotter Snapshotter
	frozen      bool
}

// sceneOperation is what a command does to the stack.
type sceneOperation uint8

const (
	scenePush sceneOperation = iota
	scenePop
	sceneReplace
)

// sceneCommand is a change of the stack, queued until the tick that asks for it ends.
type sceneCommand struct {
	operation sceneOperation
	scene     Scene
	flags     SceneFlags
}
