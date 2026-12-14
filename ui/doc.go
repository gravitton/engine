// Package ui is the interface of a game laid out as a tree of widgets: menus, panels and HUDs.
//
// A game builds its tree of plain structs it keeps, and gives its top widget to a [Root]. The root
// lays the tree out and hands the events of the pointer to its widgets in the tick, so a replay
// presses what the game pressed, and draws the last layout in the draw. It keeps everything it
// derives, the bounds of every widget, which one holds it, and which is hovered or pressed, so a
// widget holds only what the game sets, and a tree changed between two ticks is laid out anew at
// the next.
//
// A widget is any type implementing [Widget] through a pointer receiver, so the root tells widgets
// apart by their pointers: an [Arranger] places children of its own, and a [Handler] is a widget
// the pointer hits. An [Event] is handed to the handler under the pointer and then to each handler
// holding it, until one stops it, but for an enter or a leave, which goes to its target alone. A
// game handles the presses, releases and clicks of a widget with a [Listener] around it, those the
// widget leaves to it, or any event with a type of its own embedding the widget; [Root.Observe]
// sees every event, and
// [Root.Hovered] tells whether the pointer is over the interface rather than what lies under it.
//
// What a widget shows and where it sits are its own fields; how its kind looks is a style of the
// [Theme] of the root, which a widget may replace with a style of its own.
//
// Positions and sizes are in points of the screen, and the bounds of every widget are in the
// coordinates of the screen, never of the widget holding it.
package ui
