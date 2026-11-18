# ebitengine

The driver over [Ebitengine](https://ebitengine.org): it updates and draws once per display frame
and forwards a close of the window as a request.

It is pure Go on Windows and macOS, and needs cgo with the X11 and OpenGL headers on Linux.
