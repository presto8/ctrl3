# ctrl3

Run a command when Ctrl is tapped three times in a row on X11 (e.g. under XFCE).

Uses the X `RECORD` extension through cgo (`libXtst`, `libX11`): Ctrl keeps working
normally, and only three isolated Ctrl taps within a short window trigger the command.
Chords like Ctrl+C or Ctrl+Shift+T reset the counter.

## Build

```bash
sudo apt install libxtst-dev libx11-dev
go build -o ctrl3 .
```

## Run

```bash
./ctrl3
```

Needs `DISPLAY` set, so run it from inside your X session. To autostart, add it under
**Settings → Session and Startup → Application Autostart**.

## Configure

Edit the constants at the top of `ctrl3.go`:

- `command` — what to run on three taps (default: `notify-send "Ctrl×3" "Three Ctrl taps detected!"`)
- `tapsNeeded` — number of taps (default `3`)
- `window` — max gap between taps (default `600ms`)
