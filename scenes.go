//engine:simulation

package engine

import (
	"slices"

	"github.com/gravitton/engine/input"
)

// Scenes is the stack of scenes of a game. Its changes are queued and applied after the tick that
// queues them, in the order queued, so a scene never leaves in the middle of its own Tick; a change
// queued outside a tick is applied after the next one. A change queued by a scene told of another,
// as it enters or exits, is applied after the changes queued before it. The top scene ticks, after
// the scenes it keeps ticking below it, and popping the last scene ends the game. The zero value is
// an empty stack with nothing queued.
type Scenes struct {
	entries  []sceneEntry
	commands []sceneCommand
	before   []sceneEntry
}

// Push queues the scene to go on top of the stack, pausing the top scene before it enters. It
// panics with ErrNoScene for a nil scene.
func (s *Scenes) Push(scene Scene, flags SceneFlags) {
	if scene == nil {
		panic(ErrNoScene)
	}

	s.commands = append(s.commands, sceneCommand{operation: scenePush, scene: scene, flags: flags})
}

// Pop queues the removal of the top scene, whichever scene queues it: a scene ticking below the
// top pops the top, not itself. The scene below resumes once the top exits. Popping an empty
// stack does nothing.
func (s *Scenes) Pop() {
	s.commands = append(s.commands, sceneCommand{operation: scenePop})
}

// Replace queues the removal of the top scene and the scene in its place, the scene below neither
// paused nor resumed; on an empty stack it is a Push. It panics with ErrNoScene for a nil scene.
func (s *Scenes) Replace(scene Scene, flags SceneFlags) {
	if scene == nil {
		panic(ErrNoScene)
	}

	s.commands = append(s.commands, sceneCommand{operation: sceneReplace, scene: scene, flags: flags})
}

// ReplaceBelow queues the removal of the scene below the top and the scene in its place, the top
// staying where it is: the scene below exits, paused already, and the scene enters and is paused,
// since it enters covered, to be resumed as the top leaves. With the top alone on the stack the
// scene goes beneath it, and on an empty stack it is a Push. It panics with ErrNoScene for a nil
// scene.
func (s *Scenes) ReplaceBelow(scene Scene, flags SceneFlags) {
	if scene == nil {
		panic(ErrNoScene)
	}

	s.commands = append(s.commands, sceneCommand{operation: sceneReplaceBelow, scene: scene, flags: flags})
}

// Reset queues the removal of every scene, top first, none of them resumed, and the scene alone on
// the stack, keeping nothing below. It panics with ErrNoScene for a nil scene.
func (s *Scenes) Reset(scene Scene) {
	if scene == nil {
		panic(ErrNoScene)
	}

	s.commands = append(s.commands, sceneCommand{operation: sceneReset, scene: scene})
}

// read gives every scene that ticks, the top scene's first, the state of the tick without the
// devices the scenes above it claim, and the actions of the tick after its own, read through its
// own bindings from the state the scenes above it leave, without every source they bind or claim.
// A scene that does not tick reads none.
func (s *Scenes) read(state input.State) {
	lowest := s.lowest(KeepBelowTicking)
	for i := range lowest {
		s.entries[i].actions = input.Actions{}
	}

	left, unbound := state, state
	for i := len(s.entries) - 1; i >= lowest; i-- {
		entry := &s.entries[i]
		entry.input = left
		entry.actions = entry.actions.Next(unbound, entry.bindings)
		unbound = unbound.Below(entry.bindings)
		if entry.claimer != nil {
			entry.claim.Devices = entry.claimer.Claim(left)
			left, unbound = left.Without(entry.claim.Devices), unbound.Without(entry.claim.Devices)
		}
	}
}

// tick ticks the top scene and the scenes it keeps ticking below it, bottom first, each given the
// state of input the claims of the scenes above it leave and its own actions.
func (s *Scenes) tick(context *Context) {
	state, actions := context.Input, context.Actions
	for i := s.lowest(KeepBelowTicking); i < len(s.entries); i++ {
		context.Input, context.Actions = s.entries[i].input, s.entries[i].actions
		s.entries[i].scene.Tick(context)
		s.entries[i].frozen = false
	}
	context.Input, context.Actions = state, actions
}

// apply runs the queued commands in order, those the scenes queue as they are told of them
// included, and empties the queue, keeping its capacity. It stops at the first scene that fails
// to enter and returns its error.
func (s *Scenes) apply(context *Context) error {
	for i := 0; i < len(s.commands); i++ {
		c := s.commands[i]
		s.commands[i] = sceneCommand{}

		var err error
		switch c.operation {
		case scenePush:
			s.pauseTop(context)
			err = s.enter(c.scene, c.flags, context)
		case scenePop:
			s.exitTop(context)
			s.resumeTop(context)
		case sceneReplace:
			s.exitTop(context)
			err = s.enter(c.scene, c.flags, context)
		case sceneReplaceBelow:
			err = s.replaceBelow(c.scene, c.flags, context)
		case sceneReset:
			s.exitAll(context)
			err = s.enter(c.scene, KeepNone, context)
		}
		if err != nil {
			return err
		}
	}
	s.commands = s.commands[:0]

	return nil
}

// enter tells the scene it enters and puts it on the stack, with what it is asked once, unless it
// fails to enter.
func (s *Scenes) enter(scene Scene, flags SceneFlags, context *Context) error {
	if enterer, ok := scene.(Enterer); ok {
		if err := enterer.Enter(context); err != nil {
			return err
		}
	}

	entry := sceneEntry{scene: scene, flags: flags}
	if binder, ok := scene.(Binder); ok {
		entry.bindings = binder.Bindings()
	}
	entry.claimer, _ = scene.(Claimer)
	entry.exiter, _ = scene.(Exiter)
	entry.pauser, _ = scene.(Pauser)
	entry.resumer, _ = scene.(Resumer)
	entry.snapshotter, _ = scene.(Snapshotter)
	s.entries = append(s.entries, entry)

	return nil
}

// replaceBelow exits the scene below the top, if any, and enters the scene in its place, paused,
// the top taken off the stack meanwhile and put back, whether the scene entered or not.
func (s *Scenes) replaceBelow(scene Scene, flags SceneFlags, context *Context) error {
	if s.isEmpty() {
		return s.enter(scene, flags, context)
	}

	last := len(s.entries) - 1
	top := s.entries[last]
	s.entries[last] = sceneEntry{}
	s.entries = s.entries[:last]
	s.exitTop(context)
	err := s.enter(scene, flags, context)
	if err == nil {
		s.pauseTop(context)
	}
	s.entries = append(s.entries, top)

	return err
}

// exitTop takes the top scene off the stack and tells it it exited; on an empty stack it does
// nothing.
func (s *Scenes) exitTop(context *Context) {
	if len(s.entries) == 0 {
		return
	}

	last := len(s.entries) - 1
	exiter := s.entries[last].exiter
	s.entries[last] = sceneEntry{}
	s.entries = s.entries[:last]
	if exiter != nil {
		exiter.Exit(context)
	}
}

// exitAll takes every scene off the stack, top first, each told it exited.
func (s *Scenes) exitAll(context *Context) {
	for len(s.entries) > 0 {
		s.exitTop(context)
	}
}

// pauseTop tells the top scene, if any, it is paused.
func (s *Scenes) pauseTop(context *Context) {
	if top := s.top(); top != nil && top.pauser != nil {
		top.pauser.Pause(context)
	}
}

// resumeTop tells the top scene, if any, it is resumed.
func (s *Scenes) resumeTop(context *Context) {
	if top := s.top(); top != nil && top.resumer != nil {
		top.resumer.Resume(context)
	}
}

// top returns the top scene, nil on an empty stack.
func (s *Scenes) top() *sceneEntry {
	if len(s.entries) == 0 {
		return nil
	}

	return &s.entries[len(s.entries)-1]
}

// end ends the game: every scene exits, top first, and what is queued, by them or before, is
// dropped.
func (s *Scenes) end(context *Context) {
	s.exitAll(context)
	s.drop()
}

// restore puts the entries on the stack in place of its scenes and drops what is queued, no scene
// told; each is drawn at its last tick until it ticks again, its state at the tick before being
// that of another history. Each reads on from the actions of its entry, unless holdActions before
// it and putActions after give it those it read last.
func (s *Scenes) restore(entries []sceneEntry) {
	clear(s.entries)
	s.entries = append(s.entries[:0], entries...)
	s.freeze()
	s.drop()
}

// holdActions keeps the entries of the stack, for putActions to give their actions back.
func (s *Scenes) holdActions() {
	s.before = append(s.before[:0], s.entries...)
}

// putActions gives each scene of the bindings of one the stack held the actions it read last, since
// the actions follow the input, which no restore takes back, and any other none.
func (s *Scenes) putActions() {
	for i := range s.entries {
		s.entries[i].actions = s.actionsBefore(i)
	}
	clear(s.before)
	s.before = s.before[:0]
}

// actionsBefore returns the actions the scene at the index of the stack read last before a restore:
// those of the scene of its bindings in its place then, or of the topmost of them, which reads the
// input first, and none where none of its bindings was on the stack.
func (s *Scenes) actionsBefore(index int) input.Actions {
	bindings := s.entries[index].bindings
	if index < len(s.before) && s.before[index].bindings == bindings {
		return s.before[index].actions
	}

	for _, entry := range slices.Backward(s.before) {
		if entry.bindings == bindings {
			return entry.actions
		}
	}

	return input.Actions{}
}

// freeze draws every scene on the stack at its state until it ticks again.
func (s *Scenes) freeze() {
	for i := range s.entries {
		s.entries[i].frozen = true
	}
}

// thaw draws every scene on the stack between its last two ticks again.
func (s *Scenes) thaw() {
	for i := range s.entries {
		s.entries[i].frozen = false
	}
}

// drop empties the queue, applying none of it and keeping its capacity.
func (s *Scenes) drop() {
	clear(s.commands)
	s.commands = s.commands[:0]
}

// visitActions passes visit the actions of every scene on the stack, bottom first.
func (s *Scenes) visitActions(visit func(pointer any)) {
	for i := range s.entries {
		visit(&s.entries[i].actions)
	}
}

// visit passes visit every scene on the stack that is a Snapshotter, bottom first.
func (s *Scenes) visit(visit func(pointer any)) {
	for _, entry := range s.entries {
		if entry.snapshotter != nil {
			entry.snapshotter.Snapshot(visit)
		}
	}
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
// scene's where it keeps nothing by it, and zero on an empty stack, which a frame draws before the
// first scene enters.
func (s *Scenes) lowest(flag SceneFlags) int {
	i := len(s.entries) - 1
	for i > 0 && s.entries[i].flags&flag != 0 {
		i--
	}

	return max(i, 0)
}

// isSettled reports whether every scene on the stack that is a Settler is settled.
func (s *Scenes) isSettled() bool {
	for _, entry := range s.entries {
		if settler, ok := entry.scene.(Settler); ok && !settler.IsSettled() {
			return false
		}
	}

	return true
}

// isEmpty reports whether the stack holds no scene.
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
// Binder, itself as each of the interfaces it is told or asked through and as a Snapshotter, nil
// where it is not one, what it claimed, the state of input left it at the tick and the actions it
// read, and whether it was drawn at its last tick and has not ticked since.
type sceneEntry struct {
	scene       Scene
	flags       SceneFlags
	bindings    *input.Bindings
	claimer     Claimer
	claim       input.Claim
	input       input.State
	actions     input.Actions
	exiter      Exiter
	pauser      Pauser
	resumer     Resumer
	snapshotter Snapshotter
	frozen      bool
}

// sceneOperation is what a command does to the stack.
type sceneOperation uint8

const (
	scenePush sceneOperation = iota
	scenePop
	sceneReplace
	sceneReplaceBelow
	sceneReset
)

// sceneCommand is a change of the stack, queued until the tick that asks for it ends.
type sceneCommand struct {
	operation sceneOperation
	scene     Scene
	flags     SceneFlags
}
