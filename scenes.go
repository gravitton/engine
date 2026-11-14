package engine

import "github.com/gravitton/engine/render"

// Scenes is the stack of scenes of a game. Its changes are queued and applied after the tick
// that queues them, in the order queued, so a scene never leaves in the middle of its own Tick; a
// change queued outside a tick is applied after the next one. Only the top scene ticks, and
// popping the last scene ends the game. The zero value is an empty stack with nothing queued.
type Scenes struct {
	entries  []sceneEntry
	commands []sceneCommand
}

// Push queues the scene to go on top of the stack. It panics with ErrNoScene for a nil scene.
func (s *Scenes) Push(scene Scene, flags SceneFlags) {
	if scene == nil {
		panic(ErrNoScene)
	}

	s.commands = append(s.commands, sceneCommand{operation: scenePush, scene: scene, flags: flags})
}

// Pop queues the removal of the top scene. Popping an empty stack does nothing.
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

func (s *Scenes) tick(context *Context) {
	s.entries[len(s.entries)-1].scene.Tick(context)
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
	s.entries = append(s.entries, sceneEntry{scene: scene, flags: flags})
}

func (s *Scenes) popEntry() {
	if len(s.entries) == 0 {
		return
	}

	last := len(s.entries) - 1
	s.entries[last] = sceneEntry{}
	s.entries = s.entries[:last]
}

// draw draws the top scene alpha past its last tick and the scenes it keeps drawn below it at
// their last tick, bottom first, each on a layer of its own.
func (s *Scenes) draw(list *render.List, alpha float64) {
	top := len(s.entries) - 1
	first := top
	for first > 0 && s.entries[first].flags&KeepBelowDrawn != 0 {
		first--
	}

	for i := first; i < top; i++ {
		s.entries[i].scene.Draw(list, 1)
		list.Raise()
	}
	s.entries[top].scene.Draw(list, alpha)
	list.Raise()
}

func (s *Scenes) isEmpty() bool {
	return len(s.entries) == 0
}

// SceneFlags are what a scene keeps of the scenes below it, chosen where it is pushed or replaces
// the top, and combined with |.
type SceneFlags uint8

const (
	// KeepBelowDrawn keeps the scene below drawn, beneath this one whatever orders either uses.
	KeepBelowDrawn SceneFlags = 1 << iota
	// KeepNone keeps nothing of the scenes below: only the scene is drawn.
	KeepNone SceneFlags = 0
)

// sceneEntry is a scene on the stack, with the flags it was pushed with.
type sceneEntry struct {
	scene Scene
	flags SceneFlags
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
