# ctrl3

Run a command when Ctrl is tapped three times in a row on X11 (e.g. under XFCE).

Pure Go, no cgo: it speaks the X11 protocol directly (including Xauthority auth) and
uses the X `RECORD` extension to watch key events, so it builds as a fully static
binary. Ctrl keeps working normally; only three isolated Ctrl taps within a short
window trigger the command. Chords like Ctrl+C or Ctrl+Shift+T reset the counter.

## Build

```bash
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ctrl3 .
```

No libraries or headers needed at build or run time.

## Run

```bash
./ctrl3                                   # default: notify-send
./ctrl3 <command> [args...]               # custom command
```

Needs `DISPLAY` set, so run it from inside your X session. To autostart, add it under
**Settings → Session and Startup → Application Autostart**.

## Configure

Edit the constants at the top of `ctrl3.go`:

- `command` — default action (overridable on the command line)
- `tapsNeeded` — number of taps (default `3`)
- `window` — max gap between taps (default `600ms`)
