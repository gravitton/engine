// Package scene holds the transitions between scenes, each a scene itself, built on the stack of
// scenes every game has: a transition is pushed above the scene it leaves, takes it off the stack
// beneath itself and pops itself once it is done.
//
// A transition is a [engine.Snapshotter] of its progress, so a replay checks it like any scene.
package scene
