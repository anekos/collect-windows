# collect-windows

A Windows command-line tool that gathers every visible top-level window onto the monitor where the mouse cursor currently is.

Useful when windows are scattered across multiple monitors and you want them all on the one you are looking at.

## Behavior

1. Pick the target monitor from the cursor position.
2. Enumerate top-level windows with `EnumWindows`.
3. Move each window to the target monitor with `SetWindowPos`, preserving its position relative to the source work area.
4. If a window would not fit, clamp its size and position to the target work area.

The following windows are skipped:

- Invisible windows (`IsWindowVisible` returns false)
- Minimized windows (`IsIconic`)
- Windows that have an owner
- Windows with an empty title
- Tool windows (`WS_EX_TOOLWINDOW` set and `WS_EX_APPWINDOW` not set)
- DWM-cloaked windows (e.g. inactive UWP windows)

## Build

A `Makefile` is provided for cross-compilation.

```
make build   # build with a console
make gui     # build without a console (-H=windowsgui)
make icon    # regenerate .ico and .syso from icon.png
make tidy
make clean
```

`make gui` produces `collect-windows.exe`. Icon embedding requires [`rsrc`](https://github.com/akavel/rsrc) and ImageMagick (`magick`).

## Usage

Run `collect-windows.exe` when you want windows pulled to the cursor's monitor. It does not stay resident — invoke it from a hotkey launcher such as AutoHotkey or PowerToys Run.

## Requirements

- Go 1.26
- Target: `GOOS=windows GOARCH=amd64`