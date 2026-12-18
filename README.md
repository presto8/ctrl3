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

No X11 libraries or headers are needed at build or run time.

## Nix

Run without installing (the `--` separates Nix options from the command):

```bash
nix run github:presto8/ctrl3 -- notify-send "Ctrl×3" "Hello!"
```

Or build from a checkout with `nix build`, or install into your user profile
with `nix profile install github:presto8/ctrl3`. The flake provides statically
linked packages for `x86_64-linux` and `aarch64-linux`.

To install through a NixOS flake, add an input and include the package in a
NixOS module. For example, with `system = "x86_64-linux"` in the flake:

```nix
inputs.ctrl3 = {
  url = "github:presto8/ctrl3";
  inputs.nixpkgs.follows = "nixpkgs";
};

# In a module included in nixosConfigurations.<hostname>:
environment.systemPackages = [ inputs.ctrl3.packages.${system}.default ];
```

The module must have access to `inputs` and `system` (for example, by defining
it inline in the flake, or passing them using `specialArgs`). If your NixOS
flake names its package input something other than `nixpkgs`, use that name in
`follows`.

## Run

```bash
./ctrl3                                   # default: notify-send
./ctrl3 <command> [args...]               # custom command
```

Needs `DISPLAY` set, so run it from inside your X session. To autostart, add it under
**Settings → Session and Startup → Application Autostart**.

For declarative XFCE autostart with Home Manager, an installed `pkgs.ctrl3`, and
the default notification action:

```nix
xdg.configFile."autostart/ctrl3.desktop".text = ''
  [Desktop Entry]
  Type=Application
  Name=Ctrl3
  Exec=${pkgs.ctrl3}/bin/ctrl3 ${pkgs.libnotify}/bin/notify-send "Ctrl×3" "Hello!"
  Terminal=false
'';
```

The example assumes your NixOS configuration exposes the flake package as
`pkgs.ctrl3`, for example through an overlay. Replace `notify-send` and its
arguments with the command you want. Executables are run directly, not through
a shell; use an accessible executable or an absolute Nix store path. If no
command is supplied, the default action requires `notify-send` on `PATH`.

The session must provide `DISPLAY` and valid X authorization (`XAUTHORITY`, or
`~/.Xauthority`), and the X server must support the RECORD extension. This
does not provide global key detection on Wayland.

## Tests

Run `CGO_ENABLED=0 go test ./...` and `nix flake check`. For the X11 integration
test, install `Xvfb`, `xvfb-run`, `xauth`, and `xdotool`, then run:

```bash
nix build
bash tests/x11-integration.sh "$PWD/result/bin/ctrl3"
```

## Configure

Edit the constants at the top of `ctrl3.go`:

- `command` — default action (overridable on the command line)
- `tapsNeeded` — number of taps (default `3`)
- `window` — max gap between taps (default `600ms`)
