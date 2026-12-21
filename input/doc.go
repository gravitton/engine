// Package input holds the values of input: the keys and the mouse buttons, the sets of them a
// driver reports held at every display frame, the state of input a tick sees, device by device,
// and the actions of a game read from that state through its bindings.
//
// A game names what the player does as its own [Action]s and binds keys, mouse buttons, gamepad
// buttons and the sticks of a gamepad pushed toward a direction to them in [Bindings], one context
// of input each, alone or with [Modifiers] held, the binding with the most modifiers held winning
// its source. The [Actions] of a tick follow from those of the tick before and the state of input
// of the tick through a stack of contexts, the top one first, each hiding the sources it binds and
// the keys of their modifiers from the contexts below it, so a key a menu binds acts in the menu
// alone. The actions of the contexts one Next reads land in one set, so contexts read together give
// their actions numbers of their own; [State.Below] gives a context the state the contexts above it
// leave, so each reads its own actions, numbered as it likes.
//
// Every value is plain data of a fixed size, so the input of a frame and the actions of a tick are
// recorded as they are. A [Set] is a value: every method returns a new set and leaves the receiver
// as it was. The zero value of an enum, such as [KeyNone] or [ActionNone], is the absence of one,
// which a [Set] never holds.
//
// [Bindings.BindModifiedKeys] and [Bindings.BindModifiedMouse] panic with
// [ErrUnknownModifier] for modifiers other than those of the Modifier constants, and [PushOf] and
// [Bindings.BindStick] with [ErrUnknownStick] for a stick that is none of the sticks.
package input
