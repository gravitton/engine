// Package ui is the interface of a game laid out as a tree of widgets: menus, panels and HUDs.
//
// A game builds its tree of plain structs it keeps, and sets its top widget as the child of a
// [Root]. The root lays the tree out and hands the events of the pointer, the keys and the gamepads
// to its widgets in the tick, so a replay presses what the game pressed, and draws the last layout
// in the draw. It keeps what it derives of the tree, the bounds of every widget, which one holds
// it, and which is hovered, pressed or focused, so a tree changed between two ticks is laid out
// anew at the next; a widget holds what the game sets, and of its own only what it measures and
// edits, as the caret of a text field.
//
// A widget is any type implementing [Widget] through a pointer receiver, so the root tells widgets
// apart by their pointers: an [Arranger] places children of its own, and a [Handler] is handed
// events. An [Event] of the pointer goes to the handler under it, and one of the keys or of the
// text typed to the widget with the focus, each then to every handler holding it until one stops
// it, but for an enter, a leave, a focus or a blur, which goes to its target alone. A [Focusable]
// handler takes the focus from Tab, the arrows and the directional pad of a gamepad, and a
// [PressFocusable] one from a press too; the root claims the keyboard and the gamepads while one
// has it. A game handles the presses, releases and clicks of a widget with a [Listener] around it,
// those the widget leaves to it, or any event with a type of its own embedding the widget;
// [Root.Observe] sees every event, and [Root.Claim] tells whether the pointer is over the interface
// rather than what lies under it.
//
// A [Popup] stands above the rest of the interface, beside a box of the screen and outside of every
// scroll. An interface that only shows is laid out by [Root.Arrange] and drawn with no tick.
//
// What a widget shows and where it sits are its own fields; how its kind looks is a style of the
// [Theme] of the root, which a widget replaces with a style of its own where its Style is not nil.
// A disabled widget takes no focus and ignores the pointer and the keys, leaving their events to
// the handlers holding it, and is drawn in the disabled state of its style. A nil child leaves its
// place empty, and a nil callback calls nothing.
//
// A tick may run again from a history, so a scene that keeps one passes its stream to
// [Root.Snapshot], which keeps the widgets hovered, pressed and focused as where the last tick laid
// them out, the key it repeats, and the state of every widget laid out that passes its own: the
// value of a [Slider], whether a [Checkbox] is checked, the text of a [Label], the text and the
// caret of a [TextField] and a [TextArea], and how far a [Scroll] is scrolled. The root gives a
// restore back to the tree laid out as when captured, and leaves a tree of another shape, of
// other widgets or holding others, as it is. The text of a label is state too, restored with the
// rest.
//
// Positions and sizes are in points of the screen, and the bounds of every widget are in the
// coordinates of the screen, never of the widget holding it.
//
// A tick and a draw allocate nothing once the root has grown to the tree, but for the text a text
// field or a text area is edited into and what the callbacks of the game allocate.
//
// [FlatBox] and [FlatTheme] create textures, and panic with engine.ErrInTick asked from a tick.
package ui
