// Package raylib is the driver over raylib. It runs the loop itself, draws each frame through one
// shader and one vertex buffer uploaded once per frame, and forwards a close of the window as a
// request, Escape being an ordinary key.
//
// raylib runs one window per process, so Driver.Run may be called once at a time. raylib-go
// builds raylib from C with cgo, which needs a C toolchain and, on Linux, the X11 and OpenGL
// headers; with CGO_ENABLED=0 it loads raylib as a shared library instead.
package raylib
