# raylib

The driver over [raylib](https://www.raylib.com) through raylib-go: it runs the loop itself, draws
each frame through one shader and one vertex buffer, and forwards a close of the window as a
request, Escape being an ordinary key.

raylib-go builds raylib from C with cgo, which needs a C toolchain and, on Linux, the X11 and
OpenGL headers; with `CGO_ENABLED=0` it loads raylib as a shared library instead.
